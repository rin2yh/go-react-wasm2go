package p146

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p145"
	"unsafe"
)

func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.M
	var bv, a, bw, bx, j, ac, by, bz, bA, bB, bC, bD, bE, bF, r, bG int32
	var bH, bI, bJ, bK, ad, k, ae, D, bL, bM, bN, af, bO, bP, bQ, bR int32
	var ag, bS, ah, bT, ai, bU, aj, bV, bW, ak, al, l, am, E, bX, bY int32
	var bZ, an, b0, b1, b2, b3, b4, b5, F, b6, b7, b8, b9, ca, cb, cc int32
	var cd, G, ce, H, cf, cg, ch, ci, cj, ck, cl, cm, cn, s, co, ao int32
	var cp int32
	var c, ap, cq, cr, cs, I, ct, cu, aq, ar, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, as int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var n, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, at, au, dm, av, dn, do, dp, t, dq, dr, u, aw, ax, ay, ds int64
	var J, K, v, az, aA, dt, L, w, x, aB, aC, du, N, O, y, aD int64
	var aE, dv, P, Q, z, aF, aG, dw, R, dx, dy, dz, dA, dB, dC, dD int64
	var dE, o, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, aH, aI, dX, aJ, dY, dZ, d0, d1, d2, A, aK, aL int64
	var aM, aN, d3, S, aO, aP, d4, T, aQ, aR, d5, U, aS, aT, d6, V int64
	var aU, aV, d7, W, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aW int64
	var aX, ej, ek, el, em, en, eo, aY, aZ, ep, eq, a0, er, es, a1, et int64
	var eu, ev, ew, ex, X, a2, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, Y, eM, a3, a4, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var a5, eV, a6, a7, eW, eX, eY, eZ, e0, e1, a8, a9, e2, e3, ba, bb int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, bc, fd, fe, Z, ff, fg, fh int64
	var fi, bd, be, fj, fk, fl, fm, bf, bg, fn, fo, fp, fq, fr, fs, ft int64
	var fu, bh, fv, fw, bi, fx, fy, fz, fA, bj, fB, aa, bk, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, B, C, bl, fP, fQ, fR int64
	var fS, fT, fU int64
	var fV, fW, ab, bm, bn, fX, fY, d, fZ, f0, f1, f2, f, g, e, h float64
	var i, f3, p, f4, f5, f6, f7, f8, f9, ga, gb, gc, bo, bp, gd, ge float64
	var gf, gg, bq, br, bs, gh, gi, gj, gk, bt, q, bu float64
	_, _, _, _, _ = bG, bS, bT, bU, bV
	bv = m.G0
	a = bv - 3808
	m.G0 = a
	if 33030144 <= uint32(a+1760) {
		goto A
	}
	bw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bw-(a+1760)) < 131073 {
		goto A
	}
	Fn8678(m, a+1760)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
A:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 37
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	ac = j + l1
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(ac)+16)))
	fV = *(*float64)(unsafe.Add(b, uint32(ac)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	cr = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cs
	Fn9870(m, a+1728, a+1200, a+1184, a+1168)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	I = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1736)))
	if I != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	fW = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	bz = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(fW))))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(bz)
aa:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if 1 < uint64(aq+-1) {
		goto ab
	}
	ab = float64(0)
	bm = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	if base.F64_gt(bm, ab)|base.F64_lt(bm, ab) == 1 {
		goto B
	}
	C = 195
	q = ab
b:
	s = -32
ac:
	co = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[2])))
	if co != base.I32_trunc_sat_f64_u(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[3]))) = 0
ad:
	ao = s + 4
	if ao != 0 {
		s = ao
		goto ac
	}
	bl = C
	bu = q
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bl
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = bu
	cp = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cp == 0 {
		goto af
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fS
	Fn10004(m, l0, a+16, a)
	b = m.M
ag:
	m.G0 = a + 3808
	return
a:
	return
Z:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cu
	Fn9872(m, a+1712, a+1152)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto aa
B:
	cx = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cy
	Fn10157(m, a+1696, a+1120, 585360, 4503120)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if cz&4294967167 != 67 {
		goto ah
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cD
	Fn10122(m, a+1680, a+1072, a+1056)
	b = m.M
ai:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cP
	Fn10157(m, a+1504, a+1040, 444304, 4503192)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = as
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if cR != 1 {
		goto C
	}
	if as != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 1
	fX = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	fY = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_add(fX, fY)
aj:
	r = base.I32_wrap_i64(I)
	bG = base.B2i32(r != 72)
	d = float64(0)
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = d
	if r != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 1
	fZ = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	bH = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(fZ))))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(bH)
am:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if c0 != 1 {
		goto D
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if c1 != 1 {
		goto D
	}
	f0 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	f1 = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	if base.F64_lt(f0, f1) != 0 {
		goto E
	}
an:
	ft = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fu
	Fn10157(m, a+1504, a+944, 585360, 4503408)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bh
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fv
	if bh != 1 {
		goto F
	}
	fw = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if fw != 1 {
		goto F
	}
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bi
	gh = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	gi = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_add(gh, gi)
	aa = bi
ao:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if bk&4294967167 != 67 {
		goto ap
	}
	if aa&4294967167 != 67 {
		goto c
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fF
	Fn10122(m, a+1504, a+864, a+848)
	b = m.M
	fG = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fH
G:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fO
	B = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = B
	bt = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	if B&-129 != 67 {
		bl = B
		bu = bt
		goto ae
	}
	C = B
	q = bt
	goto b
ab:
	ar = 195
	bn = float64(0)
	if aq == 0 {
		C = ar
		q = bn
		goto b
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cw
	bB = Fn10003(m, a+1136)
	b = m.M
	if bB == 0 {
		C = ar
		q = bn
		goto b
	}
	goto B
ah:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cH
	Fn9559(m, a+1504, a+1104, a+1088)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cJ
	goto ai
C:
	cS = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cV
	Fn9558(m, a+1664, a+1024, a+1008)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto aj
al:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cX
	Fn9872(m, a+1504, a+992)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cZ
	goto am
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = d
	if r != 72 {
		goto aq
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto H
	}
	k = base.I32_trunc_sat_f64_u(d)
ar:
	if 2147483646 < uint32(k) {
		goto I
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto I
	}
	f2 = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	ae = base.I32_trunc_sat_f64_u(f2)
	D = j + ae
	bL = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bL) <= uint32(k) {
		goto d
	}
	bM = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bM) <= uint32(k) {
		goto d
	}
	bN = *(*int32)(unsafe.Add(b, uint32(D)+4))
	n = *(*int64)(unsafe.Add(b, uint32(j+bN+k<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = n
e:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = au
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dm
	if base.I32_wrap_i64(au) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(ae)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = av
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dn
	Fn9424(m, a+1616, a+736, k)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
at:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dp
f:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = t
	dq = *(*int64)(unsafe.Add(b, uint32(l9)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dr
	f = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	u = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	aw = u + -1
	if 3 < uint64(aw) {
		goto g
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto au
	}
	ax = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ax) {
		goto av
	}
	ay = ax
aw:
	J = ay
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	v = K + -1
	ag = base.I32_wrap_i64(v)
	g = *(*float64)(unsafe.Add(b, uint32(l5)))
	bS = base.B2i32(3 < uint64(v))
	if 3 < uint64(v) {
		goto h
	}
	switch ag {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ax
	}
	az = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(az) {
		goto ay
	}
	aA = az
az:
	L = aA
K:
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = L
	w = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	x = w + -1
	ah = base.I32_wrap_i64(x)
	e = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	bT = base.B2i32(3 < uint64(x))
	if 3 < uint64(x) {
		goto i
	}
	switch ah {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aA
	}
	aB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aB) {
		goto aB
	}
	aC = aB
aC:
	N = aC
L:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	y = O + -1
	ai = base.I32_wrap_i64(y)
	h = *(*float64)(unsafe.Add(b, uint32(l7)))
	bU = base.B2i32(3 < uint64(y))
	if 3 < uint64(y) {
		goto j
	}
	switch ai {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aD
	}
	aD = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aD) {
		goto aE
	}
	aE = aD
aF:
	P = aE
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	z = Q + -1
	aj = base.I32_wrap_i64(z)
	i = *(*float64)(unsafe.Add(b, uint32(l8)))
	bV = base.B2i32(3 < uint64(z))
	if 3 < uint64(z) {
		goto k
	}
	switch aj {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aG
	}
	aF = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aF) {
		goto aH
	}
	aG = aF
aI:
	R = aG
N:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = R
	dx = *(*int64)(unsafe.Add(b, uint32(l9)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dC
	Fn9895(m, a+1600, a+720, a+704, a+688, 5, a+1416)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l9)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dE
	ak = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if ak != 72 {
		goto aJ
	}
	if u != 1 {
		goto l
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto O
	}
	l = base.I32_trunc_sat_f64_u(f)
aK:
	if 2147483646 < uint32(l) {
		goto P
	}
	if base.F64_ne(f, base.F64_convert_i32_u(l)) != 0 {
		goto P
	}
	f3 = *(*float64)(unsafe.Add(b, uint32(l4)))
	am = base.I32_trunc_sat_f64_u(f3)
	E = j + am
	bX = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(bX) <= uint32(l) {
		goto m
	}
	bY = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(bY) <= uint32(l) {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(E)+4))
	o = *(*int64)(unsafe.Add(b, uint32(j+bZ+l<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = o
n:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aI
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dX
	if base.I32_wrap_i64(aI) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1400)) = base.F64_convert_i32_u(am)
	aJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aJ
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dY
	Fn9424(m, a+1504, a+576, l)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = d0
aM:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d2
o:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = A
	p = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto p
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aN
	}
	aM = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aM) {
		goto aO
	}
	aN = aM
aP:
	S = aN
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = S
	if 3 < uint64(v) {
		goto q
	}
	switch ag {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aQ
	}
	aO = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aO) {
		goto aR
	}
	aP = aO
aS:
	T = aP
R:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = T
	if 3 < uint64(x) {
		goto r
	}
	switch ah {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aT
	}
	aQ = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aQ) {
		goto aU
	}
	aR = aQ
aV:
	U = aR
S:
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = U
	if 3 < uint64(y) {
		goto s
	}
	switch ai {
	default:
	case 1, 2:
		goto s
	case 3:
		goto aW
	}
	aS = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aS) {
		goto aX
	}
	aT = aS
aY:
	V = aT
T:
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = V
	if 3 < uint64(z) {
		goto t
	}
	switch aj {
	default:
	case 1, 2:
		goto t
	case 3:
		goto aZ
	}
	aU = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aU) {
		goto a0
	}
	aV = aU
a1:
	W = aV
U:
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = W
	d8 = *(*int64)(unsafe.Add(b, uint32(l9)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ed
	Fn9895(m, a+1584, a+560, a+544, a+528, 5, a+1328)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if w != 1 {
		goto V
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if ee != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	f4 = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_add(e, f4)
u:
	en = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eo
a2:
	aY = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aZ
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aZ
	Fn9233(m, a+1504, a+448, a+432)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = a0
	er = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = er
	if a0 != 1 {
		goto W
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if es != 1 {
		goto W
	}
	a1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a1
	f6 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	f7 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_add(f6, f7)
	X = a1
a3:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if a2&4294967167 != 67 {
		goto a4
	}
	if X&4294967167 != 67 {
		goto v
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eB
	Fn10122(m, a+1552, a+352, a+336)
	b = m.M
X:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = d
	if I != 72 {
		goto a5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 1
	ga = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	ca = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(ga))))
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(ca)
	G = a + 1632
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	gc = *(*float64)(unsafe.Add(b, uint32(G)))
	bo = base.F64_add(gc, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = bo
	bp = bo
a6:
	if base.F64_lt(d, bp) == 0 {
		goto a7
	}
	eT = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eU
	Fn10157(m, a+1504, a+160, 585376, 4503264)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a5
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eV
	H = base.I32_wrap_i64(a5)
	if H < 6 {
		goto w
	}
	gd = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gd) == 0) != 0 {
		goto w
	}
	if H|128 == 195 {
		goto w
	}
	a6 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a7
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a7
	Fn9293(m, a+1504, a+144, a+128)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eZ
a8:
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = a8
	a9 = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a8
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e3
	Fn9233(m, a+1536, a+112, a+96)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if bb&4294967167 != 67 {
		goto a9
	}
	if ba&4294967167 != 67 {
		goto x
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e7
	Fn10122(m, a+1504, a+48, a+32)
	b = m.M
ba:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	gg = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	bc = fc
	bq = gg
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bc
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = bq
y:
	d = base.F64_add(d, float64(1))
	goto ak
D:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c5
	bJ = Fn10149(m, a+976, a+960)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != -1 {
		goto an
	}
	goto E
d:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = at
	goto e
aq:
	if r&-129 != 67 {
		goto bc
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dd
	Fn9060(m, a+1504, a+800, a+784)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = df
	goto f
H:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bd
	}
	ad = 0
be:
	k = ad
	goto ar
bd:
	ad = -1
	goto be
I:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c9
	Fn9878(m, a+1632, a+768, a+752)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto f
as:
	if n&4398046511104 != 0 {
		af = a + 1504
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
bc:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dj
	Fn9878(m, a+1504, a+832, a+816)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dl
	goto f
g:
	J = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto J
au:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
bf:
	ds = Fn9997(m, f)
	b = m.M
	J = ds
	goto J
av:
	ay = 9221120237041090560
	goto aw
h:
	L = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto K
ax:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
bg:
	dt = Fn9997(m, g)
	b = m.M
	L = dt
	goto K
ay:
	aA = 9221120237041090560
	goto az
i:
	N = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto L
aA:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto i
	}
bh:
	du = Fn9997(m, e)
	b = m.M
	N = du
	goto L
aB:
	aC = 9221120237041090560
	goto aC
j:
	P = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto M
aD:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
bi:
	dv = Fn9997(m, h)
	b = m.M
	P = dv
	goto M
aE:
	aE = 9221120237041090560
	goto aF
k:
	R = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto N
aG:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
bj:
	dw = Fn9997(m, i)
	b = m.M
	R = dw
	goto N
aH:
	aG = 9221120237041090560
	goto aI
m:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aH
	goto n
l:
	dR = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dU
	Fn9878(m, a+1504, a+640, a+624)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dW
	goto o
aJ:
	if u != 1 {
		goto l
	}
	if ak&-129 != 67 {
		goto l
	}
	dL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dO
	Fn9060(m, a+1504, a+672, a+656)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dQ
	goto o
O:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bk
	}
	al = 0
bl:
	l = al
	goto aK
bk:
	al = -1
	goto bl
P:
	dF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dI
	Fn9878(m, a+1504, a+608, a+592)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dK
	goto o
aL:
	if o&4398046511104 != 0 {
		an = a + 1504
		*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
p:
	S = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto Q
aN:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto p
	}
bm:
	d3 = Fn9997(m, p)
	b = m.M
	S = d3
	goto Q
aO:
	aN = 9221120237041090560
	goto aP
q:
	T = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto R
aQ:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto q
	}
bn:
	d4 = Fn9997(m, g)
	b = m.M
	T = d4
	goto R
aR:
	aP = 9221120237041090560
	goto aS
r:
	U = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto S
aT:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto r
	}
bo:
	d5 = Fn9997(m, e)
	b = m.M
	U = d5
	goto S
aU:
	aR = 9221120237041090560
	goto aV
s:
	V = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto T
aW:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto s
	}
bp:
	d6 = Fn9997(m, h)
	b = m.M
	V = d6
	goto T
aX:
	aT = 9221120237041090560
	goto aY
t:
	W = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto U
aZ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto t
	}
bq:
	d7 = Fn9997(m, i)
	b = m.M
	W = d7
	goto U
a0:
	aV = 9221120237041090560
	goto a1
V:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ei
	Fn9558(m, a+1648, a+512, a+496)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+1656))
	if F < 6 {
		goto u
	}
	f5 = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(f5) == 0) != 0 {
		goto u
	}
	if F|128 == 195 {
		goto u
	}
	aW = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aX
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aX
	Fn9293(m, a+1504, a+480, a+464)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = em
	goto a2
W:
	et = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ew
	Fn9558(m, a+1568, a+416, a+400)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	X = ex
	goto a3
v:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eF
	Fn9559(m, a+1504, a+384, a+368)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eH
	goto X
a4:
	if a2 != 1 {
		goto v
	}
	if X != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	f8 = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	f9 = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_add(f8, f9)
	goto X
a5:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eL
	Fn9872(m, a+1504, a+320)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = Y
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eM
	if base.I32_wrap_i64(Y) != 4 {
		goto br
	}
	a3 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = a4
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a4
	Fn9070(m, a+1504, 1, a+288, a+272)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eQ
	gb = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	bp = gb
	goto a6
br:
	if Y == 1 {
		G = a + 1632
		goto Y
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eS
	Fn9067(m, a+1504, a+304)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	G = a + 1504
	goto Y
a7:
	fd = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fe
	Fn10157(m, a+1504, a+256, 56584, 4503336)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = Z
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ff
	if 1 < uint64(Z+-1) {
		goto bs
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto z
	}
	goto y
w:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e1
	goto a8
x:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fb
	Fn9559(m, a+1504, a+80, a+64)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ba
a9:
	if bb != 1 {
		goto x
	}
	if ba != 1 {
		goto x
	}
	ge = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	gf = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	bc = 1
	bq = base.F64_add(ge, gf)
	goto bb
z:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if fi&4294967167 != 67 {
		goto bt
	}
	bd = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = be
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = be
	Fn10122(m, a+1504, a+192, a+176)
	b = m.M
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fm
bu:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fs
	goto y
bs:
	if Z == 0 {
		goto z
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fh
	cj = Fn10003(m, a+240)
	b = m.M
	if cj != 0 {
		goto y
	}
	goto z
bt:
	bf = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bg
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bg
	Fn9559(m, a+1504, a+224, a+208)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fq
	goto bu
F:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fA
	Fn9558(m, a+1504, a+928, a+912)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bj
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fB
	aa = bj
	goto ao
c:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fL
	Fn9559(m, a+1504, a+896, a+880)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fN
	goto G
ap:
	if bk != 1 {
		goto c
	}
	if aa != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	gj = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	gk = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_add(gj, gk)
	goto G
af:
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fU
	goto ag
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bV, b, bW, bX, bY, bZ, ad, d, ae, D, E, af, f, ag, b0, b1 int32
	var ah, b2, F, b3, b4, b5, ai, b6, b7, b8, b9, ca, cb, cc, aj, G int32
	var g, ak, cd, ce, al, cf, H, cg, ch, ci, am, cj, ck, cl, I, q int32
	var cm, an, cn, co, ao, J, cp, cq, cr, ap, cs, ct, cu, aq, cv, cw int32
	var cx, ar, K, e, as, cy, cz, at, cA, L, cB, cC, cD, au, cE, cF int32
	var cG, cH, cI, cJ, cK, N, av, cL, cM, cN, cO, cP, t, O, cQ, aw int32
	var ax, ay, cR, cS, cT, cU, cV, cW, cX, cY, r, az, u, cZ, v, P int32
	var c0, aA, aB, aC, c1, c2, c3, c4, c5, c6, c7, c8, aD, w, c9, x int32
	var Q, da, aE, aF, aG, db, dc, dd, de, df, dg, y, dh, di, dj, R int32
	var dk, z, S, dl, aH, aI, aJ, dm, dn int32
	var c, do, dp, aK, aL, dq, aM, dr, ds, dt, du, dv, h, dw, dx, dy int64
	var dz, i, aN, aO, dA, dB, dC, dD, dE, dF, dG, aP, aQ, aR, aS, dH int64
	var aT, dI, dJ, dK, dL, j, dM, dN, dO, k, aU, aV, dP, dQ, dR, dS int64
	var dT, aW, aX, aY, dU, aZ, dV, dW, dX, dY, a0, a1, T, a2, dZ, d0 int64
	var a3, a4, U, a5, d1, d2, d3, d4, d5, d6, d7, d8, A, a6, l, a7 int64
	var V, d9, a8, ea, eb, a9, ba, bb, bc, ec, ed, bd, be, ee, ef, eg int64
	var bf, bg, bh, eh, ei, ej, ek, el, em, bi, bj, bk, en, eo, ep, eq int64
	var n, er, es, et, eu, o, bl, bm, ev, ew, ex, ey, ez, eA, eB, p int64
	var bn, bo, bp, bq, eC, W, eD, eE, eF, eG, eH, eI, br, bs, bt, bu int64
	var B, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, bv, bw, eZ, e0, bx, by, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, C, fb, fc, fd, fe, ff, bz, bA, fg, bB, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, X, Y, fq, fr, fs, ft, fu, fv, fw, fx, bC, bD int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bE, bF int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bG, bH int64
	var f0, bI, f1, Z, aa, bJ, bK, f2, f3, bL, bM, f4, f5, f6, f7, f8 int64
	var ab, ac, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, bN, bO, gi, gj, gk, gl, bP, bQ, gm, gn, gp, gq, gr float64
	var bR, bS, gs, bT, bU, gt, s, gu, gv, gw, gx, gy, gz, gA, gB float64
	bV = m.G0
	b = bV - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1872) {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bW-(b+1872)) < 131073 {
		goto x
	}
	Fn8678(m, b+1872)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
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
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	Fn10157(m, b+1856, b+1288, 135176, 5925048)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aL
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dq
	aM = aL & 4294967295
	if aM == 72 {
		goto G
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ds
	Fn9115(m, b+1824, b+1272)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = du
	Fn10116(m, b+1256)
	a = m.M
G:
	ad = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	ae = base.I32_trunc_sat_f64_u(gf)
	D = d + ae
	gg = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == 7 {
		goto H
	}
	E = ad
I:
	af = d + E
	f = ad
J:
	if aM != 72 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if ag <= f {
		goto b
	}
	if uint32(ag) <= uint32(f) {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(b0) <= uint32(f) {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+b1+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h
d:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bH
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f0
	if base.I32_wrap_i64(bH) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ae)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f1
	Fn9424(m, b+1776, b+136, f)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
M:
	y = f + 1
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+1520, b+120, 139696, 5925120)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	di = Fn10129(m, b+104, 102208, 10)
	a = m.M
	if di != 0 {
		R = b + 1792
		goto N
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f3
	Fn10157(m, b+1728, b+88, 594416, 5925192)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	R = b + 1728
N:
	bL = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bL
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f5
	if E != 0 {
		goto O
	}
	z = 0
P:
	if z == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+5925264+z<<2&28)))
	if int32(uint32(S)>>16) != z {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aH = d + dl
	aI = S & 65535
	aJ = aI << 3
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f6
	gB = *(*float64)(unsafe.Add(a, uint32(aH+aJ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gB
z:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f9
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	Fn9876(m, b+1520, b+56, b+40, b+24, b+8)
	a = m.M
	dn = m.ExcPending
	if dn == 0 {
		f = y
		goto J
	}
a:
	return
H:
	E = base.I32_trunc_sat_f64_u(gg)
	goto I
c:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bG
	goto d
b:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if dC != 0 {
		goto Q
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(gi) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dE
	Fn9116(m, b+1520, b+1208)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
R:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dG
	Fn10157(m, b+1520, b+1192, 127048, 5925336)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aP
	Fn10157(m, b+1840, b+1176, 622128, 5925408)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aS
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dH
	aT = aS & 4294967295
	if aT == 72 {
		goto S
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dJ
	Fn9115(m, b+1808, b+1160)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dL
	Fn10116(m, b+1144)
	a = m.M
S:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aj = base.I32_trunc_sat_f64_u(gj)
	G = d + aj
	g = cb
A:
	if aT != 72 {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if ak <= g {
		goto f
	}
	if uint32(ak) <= uint32(g) {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cd) <= uint32(g) {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+ce+g<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
h:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aY
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dU
	if base.I32_wrap_i64(aY) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aj)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aZ
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dV
	Fn9424(m, b+1744, b+1080, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
V:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dX
	I = g + 1
W:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dY
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a1
	q = base.I32_wrap_i64(a1)
	if 11 < uint32(q+-80) {
		goto X
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = T
	ba = T
Y:
	if q&-129 != 67 {
		goto Z
	}
	bb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bb
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bc
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bc
	Fn9060(m, b+1520, b+952, b+936)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
aa:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bf = ba
	bR = gr
	bg = eg
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bR
	bh = bf
	aq = 0
ac:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ei
	if bh != 0 {
		goto ad
	}
	if aq == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ek
	Fn9116(m, b+1520, b+920)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
ae:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = em
	Fn10157(m, b+1520, b+904, 622176, 5925480)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bj
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bS
	bk = bj & 4294967295
	if bk == 72 {
		goto af
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eo
	Fn9115(m, b+1680, b+888)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eq
	Fn10116(m, b+872)
	a = m.M
af:
	ar = base.I32_trunc_sat_f64_u(bS)
	K = d + ar
	e = 0
B:
	if bk != 72 {
		goto ag
	}
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if as <= e {
		goto i
	}
	if uint32(as) <= uint32(e) {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cy) <= uint32(e) {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cz+e<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
k:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bA
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fg
	if base.I32_wrap_i64(bA) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ar)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fh
	Fn9424(m, b+1648, b+456, e)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
ai:
	r = e + 1
l:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fl
	az = 0
	gx = *(*float64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm == 7 {
		goto aj
	}
	u = az
ak:
	if u == 0 {
		v = az
		goto al
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = cZ
al:
	if v == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+5925552+v<<2&28)))
	if int32(uint32(P)>>16) != v {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	aA = d + c0
	aB = P & 65535
	aC = aB << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fn
	gy = *(*float64)(unsafe.Add(a, uint32(aA+aC+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gy
am:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fq
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fv
	Fn9876(m, b+1520, b+424, b+408, b+392, b+376)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fx
	Fn10157(m, b+1520, b+360, 3152, 5925624)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	Fn10157(m, b+1632, b+344, 139696, 5925696)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fz
	c5 = Fn10129(m, b+328, 98552, 18)
	a = m.M
	if c5 != 0 {
		goto an
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fB
	Fn10157(m, b+1616, b+312, 3152, 5925768)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fD
	Fn10157(m, b+1600, b+296, 139696, 5925840)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fF
	c8 = Fn10129(m, b+280, 98512, 12)
	a = m.M
	if c8 == 0 {
		e = r
		goto B
	}
an:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fH
	aD = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fI == 7 {
		goto ao
	}
	w = aD
ap:
	if w == 0 {
		x = aD
		goto aq
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = c9
aq:
	if x == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+5925912+x<<2&28)))
	if int32(uint32(Q)>>16) != x {
		goto D
	}
	da = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aE = d + da
	aF = Q & 65535
	aG = aF << 3
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fJ
	gA = *(*float64)(unsafe.Add(a, uint32(aE+aG+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gA
ar:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bE
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fN
	Fn10157(m, b+1568, b+248, 3152, 5925984)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fP
	Fn10157(m, b+1552, b+232, 597000, 5926056)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fR
	Fn10157(m, b+1536, b+216, 596928, 5926128)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fU
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fZ
	Fn9876(m, b+1520, b+200, b+184, b+168, b+152)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	e = r
	goto B
K:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dx
	Fn9207(m, b+1520, b+1240)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dz
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	F = d + base.I32_trunc_sat_f64_u(gh)
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(b3) < 3 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(b4) <= 2 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+b5)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
n:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aO+-1) {
		goto at
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		y = f
		goto e
	}
	goto b
L:
	if h&4398046511104 != 0 {
		ah = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
m:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aN
	goto n
as:
	if i&4398046511104 != 0 {
		ai = b + 1488
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto n
at:
	if aO == 0 {
		y = f
		goto e
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dB
	b6 = Fn10003(m, b+1224)
	a = m.M
	if b6 == 0 {
		y = f
		goto e
	}
	goto b
g:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aX
	goto h
f:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if dR != 0 {
		goto au
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(gm) == 0 {
		goto av
	}
au:
	Fn10117(m)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dT
	Fn9116(m, b+1520, b+1096)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
av:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	m.G0 = b + 3920
	return
T:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dN
	Fn9207(m, b+1520, b+1128)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	H = d + base.I32_trunc_sat_f64_u(gl)
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cg) < 3 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ch) <= 2 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+ci)+16))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
p:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(aV+-1) {
		goto ax
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto q
	}
	goto f
U:
	if j&4398046511104 != 0 {
		al = b + 1520
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
o:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aU
	goto p
aw:
	if k&4398046511104 != 0 {
		am = b + 1456
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = gk
	I = g
	goto W
ax:
	if aV == 0 {
		goto q
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dQ
	cj = Fn10003(m, b+1112)
	a = m.M
	if cj != 0 {
		goto f
	}
	goto q
X:
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	a2 = 0
	if q == 72 {
		A = a2
		goto r
	}
	if q == 195 {
		A = a2
		goto r
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d0
	Fn9115(m, b+1520, b+1064)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a3
	Fn10116(m, b+1048)
	a = m.M
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	an = base.I32_trunc_sat_f64_u(gp)
	U = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	a5 = U & 4294967295
	if a5 != 0 {
		goto ay
	}
	if an == 0 {
		A = U
		goto r
	}
ay:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d2
	Fn8912(m, b+1520, b+1016)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d6
	Fn9207(m, b+1520, b+1000)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d8
	bh = U
	aq = base.B2i32(a5 == 0) | base.B2i32(an != 0)
	goto ac
r:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a6
	if q != 72 {
		ba = A
		goto Y
	}
	ao = base.I32_trunc_sat_f64_u(gn)
	J = d + ao
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cp) < 2 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cq) <= 1 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cr)+8))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = l
t:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = V
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d9
	if base.I32_wrap_i64(V) != 0 {
		a9 = V
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ao)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a8
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ea
	Fn9424(m, b+1696, b+1032, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	a9 = eb
aA:
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bf = A
	bR = gq
	bg = a9
	goto ab
s:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a7
	goto t
az:
	if l&4398046511104 != 0 {
		ap = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
Z:
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = be
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = be
	Fn9878(m, b+1520, b+984, b+968)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aa
j:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bz
	goto k
i:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if ex != 0 {
		goto aB
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(gt) == 0 {
		goto aC
	}
aB:
	Fn10117(m)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ez
	Fn9116(m, b+1520, b+824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
aC:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eB
	Fn10157(m, b+1520, b+808, 622144, 5926200)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	s = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto u
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto aD
	}
	bp = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bp) {
		goto aE
	}
	bq = bp
aF:
	W = bq
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eI
	Fn9927(m, b+1520, 2, cc+7374, b+792, l1, b+776, b+760, 1, b+1320)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = br
	Fn9115(m, b+1520, b+744)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	Fn10116(m, b+728)
	a = m.M
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = B
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eK
	cJ = Fn9956(m, b+712, b+696, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto aG
	}
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eL == 7 {
		goto aH
	}
	N = 0
aI:
	av = d + N
aJ:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eN
	Fn9957(m, b+1664, b+680)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eP
	cM = Fn9958(m, b+664)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto aK
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eR
	Fn9477(m, b+1520, b+648)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eT
aK:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eV
	if N != 0 {
		goto aL
	}
	t = 0
aM:
	if t == 0 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+5926272+t<<2&28)))
	if int32(uint32(O)>>16) != t {
		goto F
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = d + cQ
	ax = O & 65535
	ay = ax << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eW
	gv = *(*float64)(unsafe.Add(a, uint32(aw+ay+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gv
aN:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bv
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e0
	Fn10157(m, b+1520, b+616, 622144, 5926344)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	Fn10157(m, b+1584, b+600, 111736, 5926416)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e3
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fa
	Fn9933(m, b+1520, b+584, b+568, b+552, b+536, b+520)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fc
	cV = Fn9956(m, b+504, b+488, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto aJ
	}
aG:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if fd != 0 {
		goto aO
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(gw) == 0 {
		g = I
		goto A
	}
aO:
	Fn10117(m)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ff
	Fn9116(m, b+1520, b+472)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g = I
	goto A
ag:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = es
	Fn9207(m, b+1520, b+856)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eu
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	L = d + base.I32_trunc_sat_f64_u(gs)
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cB) < 3 {
		goto v
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(cC) <= 2 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cD)+16))
	if o == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(o) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
w:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(bm+-1) {
		goto aQ
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) != 1 {
		r = e
		goto l
	}
	goto i
ah:
	if n&4398046511104 != 0 {
		at = b + 1520
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto k
v:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bl
	goto w
aP:
	if o&4398046511104 != 0 {
		au = b + 1376
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto w
aQ:
	if bm == 0 {
		r = e
		goto l
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ew
	cE = Fn10003(m, b+840)
	a = m.M
	if cE == 0 {
		r = e
		goto l
	}
	goto i
u:
	W = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto E
aD:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto u
	}
aR:
	eC = Fn9997(m, s)
	a = m.M
	W = eC
	goto E
aE:
	bq = 9221120237041090560
	goto aF
aH:
	N = base.I32_trunc_sat_f64_u(gu)
	goto aI
aL:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	t = cP
	goto aM
F:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eY
	Fn9162(m, b+1520, b+632, 871976, 5926272)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aN
aj:
	u = base.I32_trunc_sat_f64_u(gx)
	goto ak
C:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fp
	Fn9162(m, b+1520, b+440, 872064, 5925552)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto am
ao:
	w = base.I32_trunc_sat_f64_u(gz)
	goto ap
D:
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fL
	Fn9162(m, b+1520, b+264, 872248, 5925912)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ar
O:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	z = dk
	goto P
y:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f8
	Fn9162(m, b+1520, b+72, 871944, 5925264)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bQ, b, bR, bS, P, e, d, bT, h, c, i, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, Q, j, R, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, w, cw, x, cx, S, T, U, V, cy, cz, cA, W int32
	var y, cB, cC, cD, X, z, Y, F, cE, cF, q, Z, aa, cG, cH, cI int32
	var ab, ac, ad, ae, af, cJ, ag, ah, cK, cL, cM, ai, A, cN, aj, B int32
	var ak, G, cO, cP, r, al, am, cQ, cR, cS, an, ao, ap, aq, ar, cT int32
	var as, at, cU, cV, s, cW, cX, cY, cZ, t, C, c0, k, au, c1, c2 int32
	var c3, c4, av, c5, c6, c7, c8, c9, D, da, db, aw, dc, dd, de, E int32
	var df, dg, ax, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, H, ay, dD, dE, dF, dG, dH int32
	var f, az, dI, aA, dJ, dK, p, aB, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, I, d4, d5, d6, d7 int64
	var d8, J, d9, aC, aD, l, aE, aF, aG, aH, aI, n, aJ, aK, aL, aM int64
	var K, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, aN, fn, fo, fp int64
	var aO, aP, fq, fr, fs, ft, aQ, fu, fv, fw, fx, fy, fz, aR, aS, fA int64
	var fB, aT, aU, fC, fD, fE, fF, fG, fH, aV, fI, aW, fJ, fK, fL, aX int64
	var fM, fN, fO, aY, aZ, a0, a1, a2, a3, fP, fQ, a4, a5, a6, a7, fR int64
	var fS, a8, a9, ba, fT, fU, fV, bb, bc, bd, fW, fX, fY, be, bf, bg int64
	var fZ, f0, bh, bi, bj, bk, f1, f2, bl, bm, bn, f3, f4, f5, bo, bp int64
	var bq, f6, f7, f8, br, bs, bt, f9, ga, gb, gc, gd, bu int64
	var ge, bv, bw, bx, by, bz, bA, gf, bB, gg, bC, gh, bD, bE, g, gi float64
	var gj, o, gk, bF, L, bG, u, v, gl, bH, N, bI, O, bJ, gm, bK float64
	var bL, bM, gn, bN, gp, gq, gr, bO, gs, bP float64
	bQ = m.G0
	b = bQ - 4032
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bR-(b+1984)) < 131073 {
		goto e
	}
	Fn8678(m, b+1984)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f
	P = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	d = Fn10114(m, P, 25)
	a = m.M
	bT = Fn10113(m, e+2761, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + h
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_convert_i32_u(bT)
	Fn10056(m, d)
	a = m.M
	bU = Fn10113(m, e+2763, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = base.F64_convert_i32_u(bU)
	Fn10056(m, d)
	a = m.M
	bV = Fn10113(m, e+2762, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(bV)
	Fn10056(m, d)
	a = m.M
	bW = Fn10113(m, e+2764, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(bW)
	Fn10056(m, d)
	a = m.M
	bX = Fn10113(m, e+2766, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_convert_i32_u(bX)
	Fn10056(m, d)
	a = m.M
	bY = Fn10113(m, e+2765, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(bY)
	Fn10056(m, d)
	a = m.M
	bZ = Fn10113(m, e+2768, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(bZ)
	Fn10056(m, d)
	a = m.M
	b0 = Fn10113(m, e+2769, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = base.F64_convert_i32_u(b0)
	Fn10056(m, d)
	a = m.M
	b1 = Fn10113(m, e+2772, P)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = base.F64_convert_i32_u(b1)
	Fn10056(m, d)
	a = m.M
	b2 = Fn10113(m, e+2770, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(b2)
	Fn10056(m, d)
	a = m.M
	b3 = Fn10113(m, e+2773, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(b3)
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4680878285163331584
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4680880484186587136
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4680881583698214912
	Fn10056(m, d)
	a = m.M
	b4 = Fn9364(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(b4)
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = az
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dI
	Fn10157(m, b+1744, b+1304, 96544, 2256576)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ge
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	b7 = Fn10113(m, e+2736, d)
	a = m.M
	b8 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(b7)
	Fn10056(m, d)
	a = m.M
	Fn9120(m, b+1968, 2)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dK
	b9 = Fn10113(m, e+2739, d)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = p
	bv = base.F64_convert_i32_u(b9)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bv
	ca = Fn10113(m, e+2740, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p
	bw = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bw
	cb = Fn10113(m, e+2741, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = p
	bx = base.F64_convert_i32_u(cb)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bx
	cc = Fn10113(m, e+2742, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = p
	by = base.F64_convert_i32_u(cc)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = by
	cd = Fn10113(m, e+2743, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = p
	bz = base.F64_convert_i32_u(cd)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bz
	ce = Fn10113(m, e+2744, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = p
	bA = base.F64_convert_i32_u(ce)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bA
	cf = Fn10113(m, e+2745, d)
	a = m.M
	cg = Fn10113(m, e+2746, d)
	a = m.M
	Q = 8
	Fn9120(m, b+1856, Q)
	a = m.M
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	j = h + base.I32_trunc_sat_f64_u(gf)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bw
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bv
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bx
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = by
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = bz
	*(*float64)(unsafe.Add(a, uint32(j)+64)) = bA
	*(*float64)(unsafe.Add(a, uint32(j)+72)) = base.F64_convert_i32_u(cf)
	*(*float64)(unsafe.Add(a, uint32(j)+80)) = base.F64_convert_i32_u(cg)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if R != 0 {
		goto t
	}
	ch = Fn10115(m, 436304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(ch)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dN
	Fn9394(m, b+1744, b+1288, 2256792, b+1272)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
u:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dR
	Fn2129(m, b+1744, d, b+1256, b+1240)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dV
	Fn2130(m, b+1936, d, b+1224)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cl == 0 {
		goto v
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dZ
	Fn9166(m, b+1920, b+1208, 96504, b+1192, 3748632, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if cn < 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))))
	bB = base.F64_convert_i32_u(co)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bB
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = bB
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4687712299685773312
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	if cr < 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	bC = base.F64_convert_i32_u(cs)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bC
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(ct)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = bC
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = 4691241044816166912
	aC = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aC
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aD
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = l
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aE
	aF = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	Fn9513(m, b+1824, b+1112, b+1096, b+1080, b+1064, b+1048)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = bD
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aH)
	w = base.I32_wrap_i64(aH)
	if uint32(w) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = n
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aJ
	aK = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	aM = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	Fn9513(m, b+1808, b+1032, b+1016, b+1000, b+984, b+968)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = bE
	K = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(K)
	x = base.I32_wrap_i64(K)
	if uint32(x) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if 1 <= cx {
		goto A
	}
	bJ = float64(0)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bJ
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4670232813583204352
	fl = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fl
	fm = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fm
	Fn10157(m, b+1744, b+600, 436480, 3748704)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aN
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fn
	if base.I32_wrap_i64(aN) == 0 {
		goto C
	}
	fo = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fo
	fp = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fp
	Fn10157(m, b+1744, b+584, 436480, 3748776)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	t = b + 1552
	C = b + 568
	c0 = m.G0
	k = c0 - 48
	m.G0 = k
	au = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if au == 6 {
		goto D
	}
	if au != 33 {
		goto E
	}
	fq = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fr
	Fn8721(m, k+32, k+16)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = ft
	Fn8779(m, t, k)
	a = m.M
h:
	m.G0 = k + 48
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(aQ+-1) {
		goto F
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(R)
	goto u
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = g
	Fn10017(m, 42, 96824)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d3
	Fn8876(m, b+1744, b+1176, b+1160)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = I
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d4
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = gg
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
	goto f
x:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d8
	Fn8876(m, b+1744, b+1144, b+1128)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = J
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d9
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = gh
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
	goto g
A:
	S = base.I32_trunc_sat_f64_u(bE)
	T = h + S
	U = base.I32_trunc_sat_f64_u(bD)
	V = h + U
	g = float64(0)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = g
	if base.F64_ge(g, float64(0)) == 0 {
		goto I
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h+436408+base.I32_trunc_sat_f64_u(g))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(cy)
J:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = g
	if w == 72 {
		goto K
	}
	if w == 81 {
		goto L
	}
	if w != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10017(m, 42, 96824)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bJ = O
	goto B
I:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ed
	Fn9869(m, b+1744, b+952, b+936)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ef
	goto J
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = g
	cL = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if cL != 1 {
		goto O
	}
	if x == 72 {
		goto P
	}
	if x == 81 {
		goto Q
	}
	if x != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = g
	Fn10017(m, 42, 96824)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eI
	Fn9292(m, b+1744, b+824, b+808, b+792)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eK
	goto b
L:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if eu != 1 {
		goto S
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	o = gi
T:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto k
	}
	z = base.I32_trunc_sat_f64_u(g)
U:
	if base.F64_ne(g, base.F64_convert_i32_u(z)) != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	if Y != -1 {
		af = Y
		goto V
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eA
	F = b + 904
	cE = 0
	cF = m.G0
	q = cF - 16
	m.G0 = q
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	gk = *(*float64)(unsafe.Add(a, uint32(F)))
	aa = Z + base.I32_trunc_sat_f64_u(gk)
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(cG-cH+Z)))
	if cI&2147483647 == 2147483646 {
		ae = cE
		goto W
	}
	eB = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eC
	ab = Fn9061(m, q)
	a = m.M
	ac = 0
	if ac < ab {
		goto X
	}
	ad = ac
Y:
	ae = ad
W:
	m.G0 = q + 16
	af = ae
V:
	if uint32(af) <= uint32(z) {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aa:
	*(*uint8)(unsafe.Add(a, uint32(h+cJ+z)+4)) = uint8(ah)
	goto b
K:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto l
	}
	y = base.I32_trunc_sat_f64_u(g)
ab:
	if 2147483646 < uint32(y) {
		goto m
	}
	if base.F64_ne(g, base.F64_convert_i32_u(y)) != 0 {
		goto m
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ej
	Fn10112(m, U, y, b+840)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = el
ac:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = et
	goto b
l:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ad
	}
	W = 0
ae:
	y = W
	goto ab
ad:
	W = -1
	goto ae
m:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = er
	Fn9292(m, b+1904, b+888, b+872, b+856)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ac
S:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if cC != 1 {
		goto af
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ew
ag:
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	o = gj
	goto T
af:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ey
	Fn9062(m, b+1744, b+920)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ag
k:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ah
	}
	X = 0
ai:
	z = X
	goto U
ah:
	X = -1
	goto ai
X:
	ad = ab
	goto Y
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ag = 0
		goto aj
	}
	bF = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bF)), o)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ak
	}
	bG = L
al:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
aj:
	ah = ag
	goto aa
ak:
	bG = base.F64_add(L, bF)
	goto al
c:
	fj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fk
	O = base.F64_add(g, float64(1))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if base.F64_lt(O, base.F64_convert_i32_s(cW)) != 0 {
		g = O
		goto H
	}
	goto N
O:
	if K&4294967295 == 0 {
		goto G
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fg
	Fn9292(m, b+1744, b+776, b+760, b+744)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fi
	s = b + 1888
	goto c
R:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e8
	Fn9292(m, b+1744, b+648, b+632, b+616)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fa
	s = b + 1904
	goto c
Q:
	v = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto n
	}
	B = base.I32_trunc_sat_f64_u(v)
am:
	if base.F64_ne(v, base.F64_convert_i32_u(B)) != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if ak != -1 {
		ar = ak
		goto an
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eY
	G = b + 728
	cO = 0
	cP = m.G0
	r = cP - 16
	m.G0 = r
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	gl = *(*float64)(unsafe.Add(a, uint32(G)))
	am = al + base.I32_trunc_sat_f64_u(gl)
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ-cR+al)))
	if cS&2147483647 == 2147483646 {
		aq = cO
		goto ao
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(r))) = e0
	an = Fn9061(m, r)
	a = m.M
	ao = 0
	if ao < an {
		goto ap
	}
	ap = ao
aq:
	aq = ap
ao:
	m.G0 = r + 16
	ar = aq
an:
	if uint32(ar) <= uint32(B) {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
as:
	*(*uint8)(unsafe.Add(a, uint32(h+cT+B)+4)) = uint8(at)
o:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e2
	s = b + 1904
	goto c
P:
	u = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto p
	}
	A = base.I32_trunc_sat_f64_u(u)
at:
	if 2147483646 < uint32(A) {
		goto q
	}
	if base.F64_ne(u, base.F64_convert_i32_u(A)) != 0 {
		goto q
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eM
	Fn10112(m, S, A, b+664)
	a = m.M
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eO
au:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eW
	s = b + 1904
	goto c
p:
	if base.F64_gt(u, float64(0)) != 0 {
		goto av
	}
	ai = 0
aw:
	A = ai
	goto at
av:
	ai = -1
	goto aw
q:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
	Fn9292(m, b+1888, b+712, b+696, b+680)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto au
n:
	if base.F64_gt(v, float64(0)) != 0 {
		goto ax
	}
	aj = 0
ay:
	B = aj
	goto am
ax:
	aj = -1
	goto ay
ap:
	ap = an
	goto aq
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		as = 0
		goto az
	}
	bH = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bH)), g)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aA
	}
	bI = N
aB:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
az:
	at = as
	goto as
aA:
	bI = base.F64_add(N, bH)
	goto aB
r:
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = gq
	if uint32(base.I32_wrap_i64(a0)) < 3 {
		goto aC
	}
	Fn10056(m, d)
	a = m.M
aC:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1784)))
	if a1 == 6 {
		a3 = a1
		goto aD
	}
	dj = Fn10113(m, e+2754, d)
	a = m.M
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(dj)
	a3 = a2
aD:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fQ
	Fn10157(m, b+1744, b+360, 376, 3749568)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a5
	a6 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	Fn9136(m, b+1744, b+344, b+328, b+312, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn10113(m, e+2755, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1464)) = base.F64_convert_i32_u(dm)
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a8
	a9 = 4691233760551632896
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a9
	ba = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fV
	Fn9430(m, b+1744, b+296, b+280, b+264)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn10113(m, e+2756, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = base.F64_convert_i32_u(do)
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bb
	bc = 4691234035429539840
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bc
	bd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fY
	Fn9430(m, b+1744, b+248, b+232, b+216)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if base.I32_wrap_i64(a3) != 6 {
		goto aE
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bO = gr
aF:
	dr = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(dr)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = bO
	Fn10056(m, d)
	a = m.M
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1768)))
	if be == 6 {
		bg = be
		goto aG
	}
	ds = Fn10113(m, e+2757, 0)
	a = m.M
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(ds)
	bg = bf
aG:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f0
	Fn10157(m, b+1744, b+200, 376, 3750576)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bi
	bj = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn9136(m, b+1744, b+184, b+168, b+152, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = Fn10113(m, e+2758, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = base.F64_convert_i32_u(dv)
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bl
	bm = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bm
	bn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f5
	Fn9430(m, b+1744, b+136, b+120, b+104)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn10113(m, e+2759, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = base.F64_convert_i32_u(dx)
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bo
	bp = 4691233073356865536
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bp
	bq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f8
	Fn9430(m, b+1744, b+88, b+72, b+56)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = Fn10113(m, e+2760, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1320)) = base.F64_convert_i32_u(dz)
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = br
	bs = 4691245442862678016
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bs
	bt = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gb
	Fn9430(m, b+1744, b+40, b+24, b+8)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if base.I32_wrap_i64(bg) != 6 {
		goto aH
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bP = gs
aI:
	dC = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(dC)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = bP
	Fn10056(m, d)
	a = m.M
	H = 0
	ay = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+ay))) = H
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = base.F64_convert_i32_u(ay)
	dD = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(dD)
	Fn10056(m, d)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dE == H {
		goto aJ
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
aK:
	m.G0 = b + 4032
	return
C:
	fG = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fG
	fH = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fH
	Fn10157(m, b+1744, b+440, 436496, 3748920)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aV
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fI
	if base.I32_wrap_i64(aV) == 0 {
		goto aL
	}
	c9 = Fn10113(m, e+2752, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 6
	bM = base.F64_convert_i32_u(c9)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bM
	Fn9120(m, b+1872, 2)
	a = m.M
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	D = h + base.I32_trunc_sat_f64_u(gn)
	da = 6
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(da)
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = bM
	db = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(db)
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if aw != 0 {
		goto aM
	}
	dc = Fn10115(m, 436560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = base.F64_convert_i32_u(dc)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fL
	Fn9394(m, b+1744, b+424, 2256936, b+408)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
d:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aY
	goto r
D:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	gm = *(*float64)(unsafe.Add(a, uint32(C)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+base.I32_trunc_sat_f64_u(gm))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(int32(uint32(c3)>>4) & 1)
	goto h
E:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto h
i:
	av = b + 1744
	Fn9120(m, av, 4)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fz
	Fn10157(m, av, b+536, 376, 3748848)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aS
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	Fn9306(m, b+1744, b+520, b+504)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = -2251799813685248
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	Fn9895(m, b+1744, b+488, b+472, b+456, 0, b+1544)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fF
	goto r
F:
	if aQ == 0 {
		goto j
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fv
	c4 = Fn10003(m, b+552)
	a = m.M
	if c4 == 0 {
		goto j
	}
	goto i
aL:
	de = Fn10113(m, e+2753, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 6
	bN = base.F64_convert_i32_u(de)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bN
	Fn9120(m, b+1872, 2)
	a = m.M
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	E = h + base.I32_trunc_sat_f64_u(gp)
	df = 6
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(df)
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = bN
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(dg)
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if ax != 0 {
		goto aN
	}
	dh = Fn10115(m, 436584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = base.F64_convert_i32_u(dh)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fO
	Fn9394(m, b+1744, b+392, 2257008, b+376)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto d
aM:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(aw)
	goto d
aN:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(ax)
	goto d
aE:
	dq = Fn10113(m, e+2754, d)
	a = m.M
	bO = base.F64_convert_i32_u(dq)
	goto aF
aH:
	dB = Fn10113(m, e+2757, 0)
	a = m.M
	bP = base.F64_convert_i32_u(dB)
	goto aI
aJ:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto aK
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bY, b, bZ, b0, J, c, f, b1, g, t, b2, K, L, N, b3, b4 int32
	var b5, b6, b7, b8, O, h, b9, i, u, ca, P, Q, R, cb, cc, cd int32
	var ce, S, j, cf, k, v, cg, T, U, V, ch, ci, cj, ck, cl, cm int32
	var cn, W, l, co, n, w, cp, X, Y, Z, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, aa, o, cz, p, x, cA, ab, ac, ad, cB, cC, cD, ae int32
	var e, cE, af, cF, cG, cH, ag, q, cI, r, y, cJ, ah, ai, aj, cK int32
	var cL, cM, s, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, z, dm, dn int32
	var d, do, dp, dq, dr, ak, al, ds, dt, am, an, du, dv, ao, dw, dx int64
	var ap, aq, dy, dz, ar, dA, dB, dC, dD, dE, dF, dG, dH, A, B, as int64
	var at, dI, dJ, dK, dL, au, av, dM, dN, aw, dO, dP, dQ, dR, dS, dT int64
	var ax, ay, dU, dV, dW, dX, az, aA, dY, dZ, aB, d0, d1, aC, aD, d2 int64
	var d3, aE, d4, d5, d6, d7, d8, d9, ea, eb, C, D, aF, aG, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, aH, aI, aJ, aK, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, aL, aM, aN, aO, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, aP, aQ, aR, aS, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, E, F, eZ, e0, e1 int64
	var e2, aT, e3, e4, e5, e6, aU, e7, e8, e9, aV, aW, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, aX, fm, fn, fo, fp, fq, fr, aY int64
	var aZ, fs, ft, a0, a1, a2, a3, fu, fv, a4, a5, fw, fx, fy, fz, a6 int64
	var a7, fA, fB, a8, fC, fD, a9, ba, bb, bc, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, bd, fM, be, bf, bg, bh, fN, fO, fP, fQ, bi, bj, fR, fS int64
	var fT, fU, bk, bl, fV, fW, bm, fX, fY, bn, bo, fZ, f0, bp, f1, f2 int64
	var f3, f4, f5, f6, G, H, bq, br, bs, bt, f7, f8, f9, ga, gb, gc int64
	var bu, bv, bw, bx, I, gd, ge, gf, by, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, bz, bA, bB, bC, gq, gr, bD, bE, gs, gt, bF, bG, bH, bI float64
	var gu, gv, gw, gx, bJ, bK, gy, gz, gA, bL, bM, bN, gB, bO, bP, bQ float64
	var bR, gC, bS, bT, bU, bV, bW, bX float64
	bY = m.G0
	b = bY - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2320) {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bZ-(b+2320)) < 131073 {
		goto m
	}
	Fn8678(m, b+2320)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	gn = *(*float64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if do == 7 {
		goto z
	}
	f = J
A:
	if f == 0 {
		g = J
		goto B
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = b1
B:
	if g == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[16])))
	if int32(uint32(t)>>16) != g {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + b2
	L = t & 65535
	N = L << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dp
	gp = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gp
C:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ak
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dt
	Fn9881(m, b+2304, b+1712, b+1696)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = am
	an = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = an
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = am
	Fn9906(m, b+2144, b+1680, b+1664)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(ao+-1) {
		goto D
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto d
	}
e:
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dD
	O = 0
	gq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto E
	}
	h = O
F:
	if h == 0 {
		i = O
		goto G
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = b9
G:
	if i == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(u)>>16) != i {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + ca
	Q = u & 65535
	R = Q << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dF
	gr = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gr
H:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = A
	as = 4682170761081782272
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = A
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dI
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dL
	Fn9876(m, l0, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
c:
	m.G0 = b + 4368
	return
a:
	return
z:
	f = base.I32_trunc_sat_f64_u(gn)
	goto A
n:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dr
	Fn9162(m, b+2160, b+1728, 244960, 3504768)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto C
I:
	Fn10017(m, 42, 96824)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = au
	av = 4635118810238550016
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = av
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = au
	Fn9906(m, b+2064, b+1504, b+1488)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(aw+-1) {
		goto J
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto p
	}
q:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eD
	aa = 0
	gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eE == 7 {
		goto K
	}
	o = aa
L:
	if o == 0 {
		p = aa
		goto M
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cz
M:
	if p == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[18])))
	if int32(uint32(x)>>16) != p {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + cA
	ac = x & 65535
	ad = ac << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eF
	gx = *(*float64)(unsafe.Add(a, uint32(ab+ad+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gx
N:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aP
	cC = Fn10115(m, 306368)
	a = m.M
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aR
	bJ = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bJ
	cD = Fn10115(m, 306392)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aR
	bK = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bK
	ae = 2
	Fn9120(m, b+2192, ae)
	a = m.M
	gy = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	e = c + base.I32_trunc_sat_f64_u(gy)
	cE = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cE)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bK
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bJ
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if af != 0 {
		goto O
	}
	cF = Fn10115(m, 306464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(cF)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eK
	Fn9394(m, b+2160, b+1008, 2223816, b+992)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
P:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eN
	Fn9876(m, b+2160, b+976, b+960, b+944, b+928)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eU
	ag = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto Q
	}
	q = ag
R:
	if q == 0 {
		r = ag
		goto S
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cI
S:
	if r == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(y)>>16) != r {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ah = c + cJ
	ai = y & 65535
	aj = ai << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eW
	gA = *(*float64)(unsafe.Add(a, uint32(ah+aj+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gA
T:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e2
	Fn9870(m, b+2176, b+896, b+880, b+864)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(aT+-1) {
		goto U
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	bN = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = bN
	s = c + l1
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	gB = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e7
	Fn10157(m, b+2256, b+832, 376, 3505416)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e9
	Fn8763(m, b+1904, b+816)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aV
	aW = 4688381077633368064
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fd
	Fn9218(m, b+2224, b+800, b+784, b+768)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	Fn9870(m, b+2160, b+752, b+736, b+720)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fl
	Fn10157(m, b+2288, b+704, 130528, 3505488)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(aX+-1) {
		goto V
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto g
	}
b:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	Fn10155(m, b+2160, b+96, 306304, 3506424, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bu
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn10157(m, b+2160, b+80, 153848, 3506496)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = I
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gd
	if 1 < uint64(I+-1) {
		goto W
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	bX = float64(0)
	z = base.F64_gt(bW, bX) | base.F64_lt(bW, bX)
v:
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = by
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_s(z)
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gi
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto c
d:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ap
	aq = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aq
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	Fn9906(m, b+2112, b+1632, b+1616)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(ar+-1) {
		goto X
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto e
	}
	goto f
D:
	if ao == 0 {
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dx
	b6 = Fn10003(m, b+1648)
	a = m.M
	if b6 != 0 {
		goto e
	}
	goto d
X:
	if ar == 0 {
		goto f
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dB
	b8 = Fn10003(m, b+1600)
	a = m.M
	if b8 == 0 {
		goto f
	}
	goto e
E:
	h = base.I32_trunc_sat_f64_u(gq)
	goto F
o:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dH
	Fn9162(m, b+2160, b+1584, 306152, 3504840)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto H
p:
	S = 0
	gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto Y
	}
	j = S
Z:
	if j == 0 {
		k = S
		goto aa
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cf
aa:
	if k == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(v)>>16) != k {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + cg
	U = v & 65535
	V = U << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dR
	gt = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gt
ab:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ax
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dV
	Fn9881(m, b+2240, b+1440, b+1424)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dX
	Fn9907(m, b+2160, b+1408)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = az
	aA = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aA
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aA
	Fn9906(m, b+2032, b+1392, b+1376)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(aB+-1) {
		goto ac
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto h
	}
i:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d7
	W = 0
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto ad
	}
	l = W
ae:
	if l == 0 {
		n = W
		goto af
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = co
af:
	if n == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(w)>>16) != n {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + cp
	Y = w & 65535
	Z = Y << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d9
	gv = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gv
ag:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = C
	aF = 4682179007418990592
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ef
	Fn9876(m, l0, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto c
J:
	if aw == 0 {
		goto q
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dP
	ce = Fn10003(m, b+1472)
	a = m.M
	if ce == 0 {
		goto q
	}
	goto p
Y:
	j = base.I32_trunc_sat_f64_u(gs)
	goto Z
w:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dT
	Fn9162(m, b+2160, b+1456, 244960, 3504912)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ab
j:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = el
	Fn10155(m, b+2256, b+1216, 278256, 3505056, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aH = 4683245533697933312
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aK
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = em
	Fn9876(m, b+2208, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if cu == 0 {
		goto ah
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = et
	Fn9166(m, b+2192, b+1136, 130592, b+1120, 3505128, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ex
	Fn10155(m, b+2272, b+1104, 306304, 3505200, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aL
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aO
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ey
	Fn9876(m, l0, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto c
h:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	aD = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aD
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aC
	Fn9906(m, b+2000, b+1344, b+1328)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(aE+-1) {
		goto ai
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto i
	}
	goto j
ac:
	if aB == 0 {
		goto h
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d1
	cl = Fn10003(m, b+1360)
	a = m.M
	if cl != 0 {
		goto i
	}
	goto h
ai:
	if aE == 0 {
		goto j
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d5
	cn = Fn10003(m, b+1312)
	a = m.M
	if cn == 0 {
		goto j
	}
	goto i
ad:
	l = base.I32_trunc_sat_f64_u(gu)
	goto ae
x:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eb
	Fn9162(m, b+2160, b+1296, 306152, 3504984)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ag
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	o = base.I32_trunc_sat_f64_u(gw)
	goto L
r:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eH
	Fn9162(m, b+2160, b+1024, 303880, 3505272)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(af)
	goto P
Q:
	q = base.I32_trunc_sat_f64_u(gz)
	goto R
s:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eY
	Fn9162(m, b+2160, b+912, 306224, 3505344)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto T
t:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e6
	goto c
U:
	if aT == 0 {
		goto u
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e4
	cM = Fn10003(m, b+848)
	a = m.M
	if cM == 0 {
		goto u
	}
	goto t
g:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fp
	Fn10157(m, b+2272, b+672, 130592, 3505560)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fr
	Fn10157(m, b+2160, b+656, 97528, 3505632)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	cV = Fn10129(m, b+640, 102208, 10)
	a = m.M
	if cV == 0 {
		goto b
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ft
	Fn10157(m, b+2160, b+624, 130592, 3505704)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	Fn10157(m, b+2160, b+608, 368, 3505776)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	cY = Fn10129(m, b+592, 3120, 3)
	a = m.M
	if cY != 0 {
		goto aj
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fv
	Fn10157(m, b+2160, b+576, 130592, 3505848)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	Fn10157(m, b+2208, b+560, 368, 3505920)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fx
	c1 = Fn10129(m, b+544, 3128, 3)
	a = m.M
	if c1 == 0 {
		goto b
	}
aj:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fz
	Fn10155(m, b+2160, b+528, 304880, 3505992, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fB
	Fn9881(m, b+1872, b+512, b+496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(a8+-1) {
		goto ak
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto y
	}
	goto b
V:
	if aX == 0 {
		goto g
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fn
	cS = Fn10003(m, b+688)
	a = m.M
	if cS != 0 {
		goto b
	}
	goto g
y:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	Fn10157(m, b+2160, b+464, 130592, 3506064)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	Fn10157(m, b+2160, b+448, 368, 3506136)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fF
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if c7 == 0 {
		goto I
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fJ
	Fn9166(m, b+2160, b+432, 139696, b+416, 3506208, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = bN
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	gC = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fM
	Fn10157(m, b+2160, b+400, 376, 3506280)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	Fn8763(m, b+1856, b+384)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bg
	bh = 4688381077633368064
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fQ
	Fn9218(m, b+2160, b+368, b+352, b+336)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fR
	Fn9870(m, b+2160, b+320, b+304, b+288)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bk
	bl = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bl
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	Fn9906(m, b+1824, b+272, b+256)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bm+-1) {
		goto al
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto k
	}
	goto b
ak:
	if a8 == 0 {
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fD
	c4 = Fn10003(m, b+480)
	a = m.M
	if c4 == 0 {
		goto b
	}
	goto y
k:
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bn
	bo = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bo
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn9906(m, b+1792, b+224, b+208)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bp+-1) {
		goto am
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto l
	}
	goto b
al:
	if bm == 0 {
		goto k
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	de = Fn10003(m, b+240)
	a = m.M
	if de != 0 {
		goto b
	}
	goto k
l:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f6
	Fn10155(m, b+2160, b+176, 227976, 3506352, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = H
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bq
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = br
	bs = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = G
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn9876(m, b+2160, b+160, b+144, b+128, b+112)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
am:
	if bp == 0 {
		goto l
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f2
	dg = Fn10003(m, b+192)
	a = m.M
	if dg != 0 {
		goto b
	}
	goto l
W:
	if base.B2i32(I == 0) != 0 {
		z = 0
		goto v
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gf
	dl = Fn10003(m, b+64)
	a = m.M
	z = dl
	goto v
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b5, b, b6, b7, g, e, c, ac, ad, b8, b9, ca, ae, af, ag, ah int32
	var ai, K, L, cb, cc, cd, aj, ak, al, am, N, O, ce, cf, o, an int32
	var cg, ao, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, p, ap int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var aq, cJ, ar, as, cK, cL, at, cM, au, av, k, cN, aw, cO, cP, q int32
	var A, cQ, h, ax, cR, cS, cT, cU, cV, cW, cX, cY, ay, az, l, cZ int32
	var aA, c0, c1, r, B, c2, i, aB, c3, c4, c5, c6, aC, c7, c8, c9 int32
	var aD, da, db, dc, aE, aF, f, dd, de, aG, df, dg, s, C, dh, j int32
	var aH, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var d, aI, dt, du, dv, aJ, dw, dx, t, dy, dz, n, dA, dB, dC, aK int64
	var aL, aM, aN, aO, dD, dE, dF, dG, dH, D, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, aP, dS, dT, aQ, aR, aS, dU, dV, dW, dX, dY, dZ int64
	var d0, aT, aU, aV, aW, d1, d2, d3, d4, E, d5, d6, d7, d8, d9, ea int64
	var eb, ec, aX, aY, aZ, a0, ed, ee, ef, eg, eh, ei, ej, F, ek, el int64
	var em, en, eo, ep, eq, er, es, et, a1, eu, ev, a2, a3, a4, ew, ex int64
	var ey, ez, eA, eB, eC, a5, a6, P, Q, eD, eE, eF, eG, eH, eI, G int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, a7, a8, a9, ba, bb, bc, eR, bd int64
	var be, bf, bg, bh, bi, eS, bj, eT, eU, u, eV, eW, H, eX, eY, eZ int64
	var v, e0, e1, I, e2, e3, e4, w, e5, e6, J, e7, e8, e9, fa, fb int64
	var fc, fd, fe, bk, ff, fg, fh, fi, fj, fk, fl, fm, fn, bl, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, bm, bn, bo, bp, fy, R, bq, br int64
	var fz, fA, fB, fC, fD, fE, bs, bt, fF, fG, fH, bu, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, bv, fR, fS, fT, fU, fV, fW, bw, bx, fX, fY int64
	var by, bz, bA, bB, fZ, S, bC, bD, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var bE, f8, f9, bF, ga, gb, gc, bG, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, bH, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, bI, bJ, bK, bL int64
	var gx, T, bM, bN, gy, gz, bO, gA, gB, gC, gD, gE, gF int64
	var gG, gH, U, bP, V, bQ, bR, gI, bS, bT, gJ, gK, bU, gL, bV, bW float64
	var gM, gN, gO, gP, gQ, gR, W, gS, X, Y, gT, Z, aa, gU, ab, x float64
	var gV, gW, bX, bY, y, gX, gY, bZ, b0, b1, b2, gZ, z, g0, g1, g2 float64
	var b3, b4, g3 float64
	b5 = m.G0
	b = b5 - 4064
	m.G0 = b
	if 33030144 <= uint32(b+2016) {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b6-(b+2016)) < 131073 {
		goto g
	}
	Fn8678(m, b+2016)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	g = Fn10114(m, l1, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + e
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(ac)
	ad = e + ac
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[23]))))
	gG = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dv
	Fn9870(m, b+2000, b+1448, b+1432, b+1416)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = gH
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto H
	}
	Fn10056(m, g)
	a = m.M
H:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dx
	Fn10157(m, b+1984, b+1400, 732808, 5506728)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if t == 0 {
		goto I
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if t != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto h
	}
I:
	ca = Fn10115(m, 732840)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 72
	bP = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bP
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bP
	ah = c + 80
	ai = c + ae
J:
	Fn10056(m, g)
	a = m.M
	K = ah
	L = ai
K:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dz
	Fn10157(m, b+1744, b+1384, 732904, 5506800)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = n
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dA
	if n == 0 {
		goto L
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if n != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto i
	}
L:
	cc = Fn10115(m, 732952)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 72
	bQ = base.F64_convert_i32_u(cc)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bQ
	cd = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(cd)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bQ
	al = c + 96
	am = c + 88
M:
	Fn10056(m, g)
	a = m.M
	N = al
	O = am
N:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dC
	Fn10157(m, b+1744, b+1368, 123632, 5506872)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aK
	cf = Fn10129(m, b+1352, 733016, 9)
	a = m.M
	if cf != 0 {
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bR = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(o)
	if o == 0 {
		goto k
	}
	an = base.I32_trunc_sat_f64_u(bR)
	if o != 7 {
		goto O
	}
	if an == 0 {
		goto k
	}
O:
	cg = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ch = Fn10113(m, ao+6823, cg)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ch)
	if o == 81 {
		goto P
	}
	if o != 72 {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+an)+12))
	if ci == 0 {
		goto R
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aM
	Fn10157(m, b+1744, b+1192, 97256, 5506944)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = gI
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aO
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dH
	Fn9870(m, b+1920, b+1176, b+1160, b+1144)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
S:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dP
l:
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(L))) = gK
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto T
	}
	Fn10056(m, g)
	a = m.M
T:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bU = *(*float64)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(p)
	if p == 0 {
		goto m
	}
	ap = base.I32_trunc_sat_f64_u(bU)
	if p != 7 {
		goto U
	}
	if ap == 0 {
		goto m
	}
U:
	ct = Fn10113(m, ao+6824, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ct)
	if p == 81 {
		goto V
	}
	if p != 72 {
		goto W
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e+ap)+12))
	if cu == 0 {
		goto X
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aY
	Fn10157(m, b+1744, b+872, 97256, 5507088)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = gL
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eh
	Fn9870(m, b+1744, b+856, b+840, b+824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ej
Y:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = er
n:
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(O))) = gN
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	gO = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a8
	a9 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a9
	ba = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bb
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eR
	Fn8869(m, b+1744, b+696, b+680, b+664)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = gP
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto Z
	}
	Fn10056(m, g)
	a = m.M
Z:
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = be
	bf = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bf
	bg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = be
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eS
	Fn8869(m, b+1744, b+648, b+632, b+616)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = gR
	if uint32(base.I32_wrap_i64(bj)) < 3 {
		goto aa
	}
	Fn10056(m, g)
	a = m.M
aa:
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eU
	Fn10157(m, b+1744, b+600, 733032, 5507232)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = u
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eV
	if u == 0 {
		goto ab
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if u != 7 {
		H = u
		X = W
		goto o
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		H = u
		X = W
		goto o
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = e + cI
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[25]))))
	gS = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[26])))
	H = eW
	X = gS
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = H
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eZ
	Fn10157(m, b+1744, b+584, 48184, 5507304)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e0
	if v == 0 {
		goto ac
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if v != 7 {
		I = v
		Z = Y
		goto p
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		I = v
		Z = Y
		goto p
	}
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ar)
	as = e + ar
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[27]))))
	gT = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[28])))
	I = e1
	Z = gT
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = I
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e4
	Fn10157(m, b+1744, b+568, 48216, 5507376)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = w
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e5
	if w == 0 {
		goto ad
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if w != 7 {
		J = w
		ab = aa
		goto q
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		J = w
		ab = aa
		goto q
	}
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	at = e + cL
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[29]))))
	gU = *(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	J = e6
	ab = gU
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = J
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e9
	Fn10157(m, b+1968, b+552, 268376, 5507448)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fb
	au = 2
	Fn9120(m, b+1744, au)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fd
	x = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	av = base.I32_trunc_sat_f64_u(x)
	k = e + av
	cN = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cN)
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(fe)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4658498825491578880
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = gV
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(au)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if aw != 0 {
		goto ae
	}
	cO = Fn10115(m, 733048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(cO)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fh
	Fn9394(m, b+1744, b+536, 2487912, b+520)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
af:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fj
	q = b + 1552
	A = b + 504
	cQ = m.G0
	h = cQ - 48
	m.G0 = h
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ax == 6 {
		goto ag
	}
	if ax != 33 {
		goto ah
	}
	fk = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fl
	Fn8721(m, h+32, h+16)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = fn
	Fn8779(m, q, h)
	a = m.M
r:
	m.G0 = h + 48
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bl+-1) {
		goto ai
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto s
	}
t:
	Fn10017(m, 42, 243456)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = U
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = U
	af = c + 80
	ag = c + 72
	if uint32(base.I32_wrap_i64(t)) < 3 {
		K = af
		L = ag
		goto K
	}
	ah = af
	ai = ag
	goto J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = V
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = V
	aj = c + 96
	ak = c + 88
	if uint32(base.I32_wrap_i64(n)) < 3 {
		N = aj
		O = ak
		goto N
	}
	al = aj
	am = ak
	goto M
u:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ec
	goto l
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = E
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = E
	Fn9106(m, b+1744, b+1240, b+1224, b+1208)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ea
	goto u
k:
	Fn10017(m, 42, 97192)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aT
	Fn10157(m, b+1792, b+1080, 97256, 6292320)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aV
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d4
	Fn9870(m, b+1936, b+1064, b+1048, b+1032)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto l
P:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dR
	Fn8778(m, b+1712, b+1336)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(aP+-1) {
		goto aj
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto v
	}
	goto b
R:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = D
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	Fn8733(m, b+1744, b+1128, b+1112, b+1096)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dN
	goto S
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aQ
	Fn10157(m, b+1744, b+1304, 97256, 5507016)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = gJ
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aS
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dY
	Fn9870(m, b+1744, b+1288, b+1272, b+1256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d0
	goto u
aj:
	if aP == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dT
	cm = Fn10003(m, b+1320)
	a = m.M
	if cm == 0 {
		goto b
	}
	goto v
w:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eQ
	goto n
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = G
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	Fn9106(m, b+1744, b+920, b+904, b+888)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eO
	goto w
m:
	Fn10017(m, 42, 97192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	Fn10157(m, b+1744, b+760, 97256, 6292392)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eG
	Fn9870(m, b+1744, b+744, b+728, b+712)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eI
	goto n
V:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = et
	Fn8778(m, b+1664, b+1016)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(a1+-1) {
		goto ak
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto x
	}
	goto c
X:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = F
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = F
	Fn8733(m, b+1744, b+808, b+792, b+776)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ep
	goto Y
x:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a2
	Fn10157(m, b+1744, b+984, 97256, 5507160)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = gM
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a4
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eA
	Fn9870(m, b+1744, b+968, b+952, b+936)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eC
	goto w
ak:
	if a1 == 0 {
		goto c
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ev
	cy = Fn10003(m, b+1000)
	a = m.M
	if cy == 0 {
		goto c
	}
	goto x
ae:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aw)
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	gW = *(*float64)(unsafe.Add(a, uint32(A)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(gW))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cT)>>4) & 1)
	goto r
ah:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto r
s:
	Fn9120(m, b+1744, 4)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ft
	Fn10157(m, b+1904, b+472, 376, 5507520)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fx
	Fn9306(m, b+1744, b+456, b+440)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto d
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto al
	}
	bo = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(bo) {
		goto am
	}
	bp = bo
an:
	R = bp
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = R
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	Fn9895(m, b+1840, b+424, b+408, b+392, 1, b+1544)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fE
	Fn10157(m, b+1744, b+376, 268376, 5507592)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bs
	ay = 2
	Fn9120(m, b+1744, ay)
	a = m.M
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fG
	y = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	az = base.I32_trunc_sat_f64_u(y)
	l = e + az
	cZ = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cZ)
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681373615151644672
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = gX
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ay)
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if aA != 0 {
		goto ao
	}
	c0 = Fn10115(m, 733080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = base.F64_convert_i32_u(c0)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fK
	Fn9394(m, b+1744, b+360, 2487984, b+344)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
ap:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fM
	r = b + 1512
	B = b + 328
	c2 = m.G0
	i = c2 - 48
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aB == 6 {
		goto aq
	}
	if aB != 33 {
		goto ar
	}
	fN = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fO
	Fn8721(m, i+32, i+16)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = fQ
	Fn8779(m, r, i)
	a = m.M
z:
	m.G0 = i + 48
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	if 1 < uint64(bv+-1) {
		goto as
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto A
	}
B:
	Fn10017(m, 42, 243456)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if bl == 0 {
		goto t
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fp
	cU = Fn10003(m, b+488)
	a = m.M
	if cU == 0 {
		goto t
	}
	goto s
d:
	R = bm<<43 | base.I64_extend_i32_u(av) | -2251799813685248
	goto y
al:
	if base.F64_ge(x, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	fy = Fn9997(m, x)
	a = m.M
	R = fy
	goto y
am:
	bp = 9221120237041090560
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aA)
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	gY = *(*float64)(unsafe.Add(a, uint32(B)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+base.I32_trunc_sat_f64_u(gY))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(c5)>>4) & 1)
	goto z
ar:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto z
A:
	aC = b + 1744
	Fn9120(m, aC, 4)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fW
	Fn10157(m, aC, b+296, 376, 5507664)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bx
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	Fn9306(m, b+1744, b+280, b+264)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	bz = by + -1
	if 3 < uint64(bz) {
		goto e
	}
	switch base.I32_wrap_i64(bz) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto au
	}
	bA = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bA) {
		goto av
	}
	bB = bA
aw:
	S = bB
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = S
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn9895(m, b+1824, b+248, b+232, b+216, 1, b+1504)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f7
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	da = Fn10113(m, aD+6825, g)
	a = m.M
	bE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bE
	b1 = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = b1
	db = Fn10113(m, aD+6826, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bE
	b2 = base.F64_convert_i32_u(db)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = b2
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f9
	Fn10157(m, b+1744, b+200, 268376, 5508168)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bF
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ga
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aE = 6
	Fn9120(m, b+1888, aE)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aF = base.I32_trunc_sat_f64_u(z)
	f = e + aF
	dd = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dd)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694449900782354432
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = g0
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	de = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+19)) = uint16(de)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(gb)
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(gc)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(bF)
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = g1
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = b1
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = b2
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = gZ
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aE)
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if aG != 0 {
		goto ax
	}
	df = Fn10115(m, 733264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(df)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gf
	Fn9394(m, b+1744, b+184, 2488200, b+168)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
ay:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gh
	s = b + 1472
	C = b + 152
	dh = m.G0
	j = dh - 48
	m.G0 = j
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aH == 6 {
		goto az
	}
	if aH != 33 {
		goto aA
	}
	gi = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gj
	Fn8721(m, j+32, j+16)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = gl
	Fn8779(m, s, j)
	a = m.M
D:
	m.G0 = j + 48
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(bH+-1) {
		goto aB
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto E
	}
F:
	Fn10017(m, 42, 243456)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if bv == 0 {
		goto B
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fS
	c6 = Fn10003(m, b+312)
	a = m.M
	if c6 == 0 {
		goto B
	}
	goto A
e:
	S = by<<43 | base.I64_extend_i32_u(az) | -2251799813685248
	goto C
au:
	if base.F64_ge(y, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto e
	}
aC:
	fZ = Fn9997(m, y)
	a = m.M
	S = fZ
	goto C
av:
	bB = 9221120237041090560
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aG)
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	g2 = *(*float64)(unsafe.Add(a, uint32(C)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+base.I32_trunc_sat_f64_u(g2))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(dk)>>4) & 1)
	goto D
aA:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto D
E:
	Fn9120(m, b+1744, 4)
	a = m.M
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gs
	Fn10157(m, b+1776, b+120, 376, 5508240)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gw
	Fn9306(m, b+1744, b+104, b+88)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bJ = bI + -1
	if 3 < uint64(bJ) {
		goto f
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aD
	}
	bK = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bK) {
		goto aE
	}
	bL = bK
aF:
	T = bL
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = T
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	Fn9895(m, b+1808, b+72, b+56, b+40, 1, b+1464)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = g3
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bO)
	if uint32(base.I32_wrap_i64(bO)) < 3 {
		goto aG
	}
	Fn10056(m, g)
	a = m.M
aG:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dp == 0 {
		goto aH
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
aI:
	m.G0 = b + 4064
	return
aB:
	if bH == 0 {
		goto F
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	dl = Fn10003(m, b+136)
	a = m.M
	if dl == 0 {
		goto F
	}
	goto E
f:
	T = bI<<43 | base.I64_extend_i32_u(aF) | -2251799813685248
	goto G
aD:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto f
	}
aJ:
	gx = Fn9997(m, z)
	a = m.M
	T = gx
	goto G
aE:
	bL = 9221120237041090560
	goto aF
aH:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gF
	goto aI
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bS, b, bT, bU, bV, bW, bX, d, j, c, bY, bZ, b0, k, l, b1 int32
	var b2, b3, b4, b5, b6, b7, n, o, b8, b9, ca, cb, p, i, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, q, r, cv, cw, cx, cy, s, t, cz, cA, cB, cC, cD, u int32
	var cE, cF, cG, cH, v, w, cI, cJ, cK, cL, cM, cN, x, cO, cP, cQ int32
	var cR, y, cS, cT, cU, z, A, cV, cW, cX, cY, B, C, cZ, c0, c1 int32
	var c2, D, c3, c4, c5, E, F, c6, c7, c8, c9, G, da, db, dc, H int32
	var dd, de, df, I, dg, dh, di, J, dj, dk, dl, K, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, L, dy, dz, dA int32
	var e, N, dB, dC, O, P, dD, dE, dF, dG, Q, dH, dI, R, S, dJ int64
	var dK, T, U, dL, dM, V, W, dN, dO, X, Y, dP, dQ, Z, aa, dR int64
	var dS, ab, ac, dT, dU, ad, ae, dV, dW, af, ag, dX, dY, ah, ai, dZ int64
	var d0, aj, ak, d1, d2, al, am, d3, d4, an, ao, d5, d6, ap, aq, d7 int64
	var d8, ar, as, d9, ea, at, au, eb, ec, av, aw, ed, ee, ax, ay, ef int64
	var eg, az, aA, eh, ei, aB, aC, ej, ek, aD, aE, el, em, aF, aG, en int64
	var eo, aH, aI, ep, eq, aJ, aK, er, es, aL, aM, et, eu, aN, aO, ev int64
	var ew, aP, aQ, ex, ey, aR, aS, ez, eA, aT, aU, eB, eC, aV, aW, eD int64
	var eE, aX, aY, eF, eG, aZ, a0, eH, eI, a1, a2, eJ, eK, a3, a4, eL int64
	var eM, a5, a6, eN, eO, a7, a8, eP, eQ, a9, ba, eR, eS, bb, bc, eT int64
	var eU, bd, be, eV, eW, bf, bg, eX, eY, bh, bi, eZ, e0, bj, bk, e1 int64
	var e2, bl, bm, e3, e4, bn, bo, e5, e6, bp, bq, e7, e8, br, bs, e9 int64
	var fa, bt, bu, fb, fc, bv, bw, fd, fe, bx, by, ff, fg, bz, fh, fi int64
	var bA, fj, fk, fl, fm, fn, bB, bC, fo, fp, bD, fq, fr, bE, bF, fs int64
	var ft, bG, bH, fu, fv, bI, bJ, fw, fx, bK, bL, bM, fy, fz, bN, bO int64
	var fA, g, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var bP, bQ, fP, fQ, fR, h, bR, fS float64
	bS = m.G0
	b = bS - 5040
	m.G0 = b
	if 33030144 <= uint32(b+2992) {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+2992)) < 131073 {
		goto f
	}
	Fn8678(m, b+2992)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(N+-1) {
		goto i
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l4)))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto e
	}
j:
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dG
	Fn10157(m, b+2976, b+1968, 97528, 2639688)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if d|128 != 195 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	fP = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	c = j + base.I32_trunc_sat_f64_u(fP)
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bY + -5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 24:
		goto C
	}
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dx == 0 {
		goto D
	}
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fz
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 5040
	return
d:
	return
e:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == 0 {
		goto E
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
i:
	if N == 0 {
		goto e
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dC
	bV = Fn10003(m, b+1984)
	a = m.M
	if bV != 0 {
		goto j
	}
	goto e
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(bN == 0) == 0 {
		goto F
	}
	h = float64(1)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = h
	bR = float64(0)
	if base.F64_gt(h, bR)|base.F64_lt(h, bR) != 0 {
		goto H
	}
	L = j + l1
	fS = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = fS
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fA
	Fn10157(m, b+2928, b+160, 6328, 2639832)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto d
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fG
	Fn9876(m, b+2048, b+144, b+128, b+112, b+96)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto d
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fI
H:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dA == 0 {
		goto I
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
J:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bJ
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fx
	bK = 4681471471686516736
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	dw = Fn10130(m, b+192, b+176)
	a = m.M
	if dw != 0 {
		goto b
	}
	goto a
K:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bH
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fv
	bI = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bH
	dv = Fn10130(m, b+1632, b+1616)
	a = m.M
	if dv == 0 {
		goto a
	}
	goto b
L:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bF
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ft
	bG = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	du = Fn10130(m, b+224, b+208)
	a = m.M
	if du == 0 {
		goto J
	}
	goto b
M:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bD
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fr
	bE = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	dt = Fn10130(m, b+256, b+240)
	a = m.M
	if dt != 0 {
		goto b
	}
	goto a
N:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = by
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fg
	bz = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = by
	dn = Fn10130(m, b+1504, b+1488)
	a = m.M
	if dn == 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fi
	Fn10157(m, b+2048, b+1472, 98312, 2639760)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto d
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = fQ
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bA
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fj
	dp = Fn10129(m, b+1456, 102648, 10)
	a = m.M
	if dp != 0 {
		goto b
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fl
	dq = Fn10129(m, b+1440, 102208, 10)
	a = m.M
	if dq != 0 {
		goto b
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fn
	dr = Fn10129(m, b+1424, 102240, 13)
	a = m.M
	if dr != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ds == 0 {
		goto O
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bB
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fp
	Fn10004(m, l0, b+1408, b+1392)
	a = m.M
	goto c
v:
	if d != 195 {
		goto P
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = dk
Q:
	if K != 84 {
		goto a
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bw
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fe
	bx = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bw
	dm = Fn10130(m, b+1952, b+1936)
	a = m.M
	if dm == 0 {
		goto a
	}
	goto b
B:
	if d != 195 {
		goto R
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	J = dh
S:
	if J != 84 {
		goto a
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bu
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fc
	bv = 4681786481767874560
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bu
	dj = Fn10130(m, b+1920, b+1904)
	a = m.M
	if dj == 0 {
		goto a
	}
	goto b
C:
	if d != 195 {
		goto T
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	I = de
U:
	if I != 80 {
		goto a
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bs
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fa
	bt = 4681783732988805120
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bs
	dg = Fn10130(m, b+1888, b+1872)
	a = m.M
	if dg == 0 {
		goto a
	}
	goto b
y:
	if d != 195 {
		goto V
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	H = db
W:
	if H != 79 {
		goto a
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bq
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e8
	br = 4681781533965549568
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bq
	dd = Fn10130(m, b+1856, b+1840)
	a = m.M
	if dd == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto X
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = c8
Y:
	if G != 73 {
		goto a
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bo
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e6
	bp = 4681780434453921792
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bo
	da = Fn10130(m, b+1824, b+1808)
	a = m.M
	if da == 0 {
		goto a
	}
	goto b
A:
	if d != 195 {
		goto Z
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = c4
aa:
	F = E & 65535
	if F == 79 {
		goto ab
	}
	if F != 84 {
		goto a
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bk
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e2
	bl = 4681776036407410688
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bk
	c6 = Fn10130(m, b+1760, b+1744)
	a = m.M
	if c6 == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto ac
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = c1
ad:
	if D != 83 {
		goto a
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e0
	bj = 4681774936895782912
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bi
	c3 = Fn10130(m, b+1728, b+1712)
	a = m.M
	if c3 == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto ae
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = cX
af:
	C = B & 65535
	if C == 68 {
		goto ag
	}
	if C != 77 {
		goto a
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = be
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eW
	bf = 4681773837384155136
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = be
	cZ = Fn10130(m, b+1664, b+1648)
	a = m.M
	if cZ == 0 {
		goto a
	}
	goto b
z:
	if d != 195 {
		goto ah
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = cT
ai:
	A = z & 65535
	if A == 65 {
		goto K
	}
	if A != 80 {
		goto a
	}
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ba
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eS
	bb = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ba
	cV = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cV != 0 {
		goto b
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bc
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eU
	bd = 4681771638360899584
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bc
	cW = Fn10130(m, b+1568, b+1552)
	a = m.M
	if cW == 0 {
		goto a
	}
	goto b
t:
	if d != 195 {
		goto aj
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = cQ
ak:
	if y != 76 {
		goto a
	}
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a8
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eQ
	a9 = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a8
	cS = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cS == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto al
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = cM
am:
	switch x&65535 + -74 {
	case 0:
		goto an
	default:
		goto a
	case 4:
		goto ao
	case 6:
		goto N
	}
p:
	if d != 195 {
		goto ap
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = cG
aq:
	w = v & 65535
	switch w + -78 {
	case 0:
		goto ar
	case 1, 2, 3:
		goto a
	case 4:
		goto as
	case 5:
		goto at
	default:
	}
	if w != 66 {
		goto a
	}
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a2
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eK
	a3 = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a2
	cL = Fn10130(m, b+1312, b+1296)
	a = m.M
	if cL == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto au
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = cC
av:
	switch u&65535 + -73 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		goto a
	}
u:
	if d != 195 {
		goto ay
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = cx
az:
	t = s & 65535
	switch t + -83 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	if t != 70 {
		goto a
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aM
	et = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eu
	aN = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aM
	cz = Fn10130(m, b+1056, b+1040)
	a = m.M
	if cz == 0 {
		goto a
	}
	goto b
x:
	if d != 195 {
		goto aC
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = ct
aD:
	r = q & 65535
	if r == 84 {
		goto aE
	}
	if r != 67 {
		goto a
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aI
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eq
	aJ = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	cv = Fn10130(m, b+992, b+976)
	a = m.M
	if cv == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto aF
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = cj
aG:
	switch f + -66 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto g
	default:
	}
	if f == 78 {
		goto aJ
	}
	if f != 84 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = as
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ea
	at = 4681749648128344064
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	cl = Fn10130(m, b+960, b+944)
	a = m.M
	if cl != 0 {
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = au
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ec
	av = 4681751297395785728
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
	cm = Fn10130(m, b+928, b+912)
	a = m.M
	if cm != 0 {
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aw
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ee
	ax = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	cn = Fn10130(m, b+896, b+880)
	a = m.M
	if cn == 0 {
		goto a
	}
	goto b
s:
	if d != 195 {
		goto aK
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = ca
aL:
	i = p & 65535
	switch i + -77 {
	case 0:
		goto aM
	case 1, 3, 4, 6, 7:
		goto a
	case 2:
		goto aN
	case 5:
		goto aO
	case 8:
		goto aP
	default:
	}
	if i == 73 {
		goto aQ
	}
	if i != 66 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ae
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dW
	af = 4681477519000469504
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	cc = Fn10130(m, b+512, b+496)
	a = m.M
	if cc == 0 {
		goto a
	}
	goto b
w:
	if d != 195 {
		goto aR
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = b6
aS:
	o = n & 65535
	if o == 80 {
		goto aT
	}
	if o != 65 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aa
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	ab = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	b8 = Fn10130(m, b+448, b+432)
	a = m.M
	if b8 == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto aU
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = bZ
aV:
	l = k & 65535
	switch l + -84 {
	case 0:
		goto aW
	case 1:
		goto M
	case 2, 3, 4:
		goto a
	case 5:
		goto aX
	default:
	}
	switch l + -65 {
	case 0:
		goto L
	default:
		goto a
	case 2:
		goto aY
	}
aU:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = b0
	goto aV
aW:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = U
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dM
	V = 4681729856919044096
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	b3 = Fn10130(m, b+384, b+368)
	a = m.M
	if b3 != 0 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = W
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	X = 4681733155453927424
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	b4 = Fn10130(m, b+352, b+336)
	a = m.M
	if b4 != 0 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Y
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dQ
	Z = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	b5 = Fn10130(m, b+320, b+304)
	a = m.M
	if b5 == 0 {
		goto a
	}
	goto b
aX:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = S
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	T = 4681731506186485760
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	b2 = Fn10130(m, b+416, b+400)
	a = m.M
	if b2 == 0 {
		goto a
	}
	goto b
aY:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Q
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	R = 4681537442384183296
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	b1 = Fn10130(m, b+288, b+272)
	a = m.M
	if b1 == 0 {
		goto a
	}
	goto b
aR:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = b7
	goto aS
aT:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ac
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dU
	ad = 4681736453988810752
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	b9 = Fn10130(m, b+480, b+464)
	a = m.M
	if b9 == 0 {
		goto a
	}
	goto b
aK:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = cb
	goto aL
aM:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ao
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d6
	ap = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	ch = Fn10130(m, b+576, b+560)
	a = m.M
	if ch != 0 {
		goto b
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aq
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
	ar = 4681746349593460736
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	ci = Fn10130(m, b+544, b+528)
	a = m.M
	if ci == 0 {
		goto a
	}
	goto b
aO:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = am
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d4
	an = 4681744700326019072
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	cg = Fn10130(m, b+704, b+688)
	a = m.M
	if cg == 0 {
		goto a
	}
	goto b
aQ:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ak
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d2
	al = 4681743051058577408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ak
	cf = Fn10130(m, b+672, b+656)
	a = m.M
	if cf == 0 {
		goto a
	}
	goto b
aP:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ai
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d0
	aj = 4681741401791135744
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = Fn10130(m, b+640, b+624)
	a = m.M
	if ce == 0 {
		goto a
	}
	goto b
aN:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ag
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dY
	ah = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	cd = Fn10130(m, b+608, b+592)
	a = m.M
	if cd == 0 {
		goto a
	}
	goto b
aF:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = ck
	goto aG
g:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aG
	en = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eo
	aH = 4681583072116736000
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aG
	cs = Fn10130(m, b+736, b+720)
	a = m.M
	if cs == 0 {
		goto a
	}
	goto b
h:
	if f != 68 {
		goto a
	}
	goto g
aI:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aE
	el = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = em
	aF = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	cr = Fn10130(m, b+768, b+752)
	a = m.M
	if cr != 0 {
		goto b
	}
	goto h
aH:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aA
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ei
	aB = 4681517101419069440
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	cp = Fn10130(m, b+864, b+848)
	a = m.M
	if cp != 0 {
		goto b
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aC
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ek
	aD = 4681484116070236160
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	cq = Fn10130(m, b+832, b+816)
	a = m.M
	if cq == 0 {
		goto a
	}
	goto b
aJ:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ay
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eg
	az = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	co = Fn10130(m, b+800, b+784)
	a = m.M
	if co == 0 {
		goto h
	}
	goto b
aC:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = cu
	goto aD
aE:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aK
	er = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = es
	aL = 4681754595930669056
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	cw = Fn10130(m, b+1024, b+1008)
	a = m.M
	if cw == 0 {
		goto a
	}
	goto b
ay:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = cy
	goto az
aB:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aQ
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ey
	aR = 4681758444221366272
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aQ
	cB = Fn10130(m, b+1120, b+1104)
	a = m.M
	if cB == 0 {
		goto a
	}
	goto b
aA:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aO
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ew
	aP = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	cA = Fn10130(m, b+1088, b+1072)
	a = m.M
	if cA == 0 {
		goto a
	}
	goto b
au:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = cD
	goto av
ax:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aU
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eC
	aV = 4681761193000435712
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aU
	cF = Fn10130(m, b+1184, b+1168)
	a = m.M
	if cF == 0 {
		goto a
	}
	goto b
aw:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aS
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eA
	aT = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aS
	cE = Fn10130(m, b+1152, b+1136)
	a = m.M
	if cE == 0 {
		goto a
	}
	goto b
ap:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = cH
	goto aq
ar:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eI
	a1 = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a0
	cK = Fn10130(m, b+1280, b+1264)
	a = m.M
	if cK == 0 {
		goto a
	}
	goto b
as:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aY
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eG
	aZ = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aY
	cJ = Fn10130(m, b+1248, b+1232)
	a = m.M
	if cJ == 0 {
		goto a
	}
	goto b
at:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aW
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eE
	aX = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aW
	cI = Fn10130(m, b+1216, b+1200)
	a = m.M
	if cI == 0 {
		goto a
	}
	goto b
al:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = cN
	goto am
an:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a6
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eO
	a7 = 4681768339826016256
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a6
	cP = Fn10130(m, b+1376, b+1360)
	a = m.M
	if cP == 0 {
		goto a
	}
	goto b
ao:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a4
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eM
	a5 = 4681767240314388480
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a4
	cO = Fn10130(m, b+1344, b+1328)
	a = m.M
	if cO == 0 {
		goto a
	}
	goto b
aj:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = cR
	goto ak
ah:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = cU
	goto ai
ae:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = cY
	goto af
ag:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bg
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eY
	bh = 4681662236953935872
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bg
	c0 = Fn10130(m, b+1696, b+1680)
	a = m.M
	if c0 == 0 {
		goto a
	}
	goto b
ac:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = c2
	goto ad
Z:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = c5
	goto aa
ab:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e4
	bn = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bm
	c7 = Fn10130(m, b+1792, b+1776)
	a = m.M
	if c7 == 0 {
		goto a
	}
	goto b
X:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = c9
	goto Y
V:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	H = dc
	goto W
T:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = df
	goto U
R:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	J = di
	goto S
P:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	K = dl
	goto Q
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
F:
	fR = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = base.F64_convert_i32_u(base.B2i32(bN == 7) & base.B2i32(base.I32_trunc_sat_f64_u(fR) == 0))
	goto G
I:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fO
	goto c
}
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var av, a, aw, ax, ay, az, aA, q, B, C, h, i, aB, aC, r, aD int32
	var aE, D, aF, E, F, aG, aH, G, d, aI, aJ, aK, H, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, I, s, aU, aV, J, e, aW, aX, aY, K int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, L, t, a8, a9, ba, bb, N int32
	var j int32
	var k, bc, bd, be, bf, bg, bh, bi, bj, l, O, P, bk, bl, u, bm int64
	var c, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, f, bA int64
	var v, Q, bB, bC, w, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, R, bV, bW, bX, bY, S, bZ, T, U int64
	var V, b0, b1, b2, b3, b4, b5, b6, b7, W, X, b8, b9, ca, cb, cc int64
	var cd, ce, cf, g, cg, x, Y, ch, ci, y, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, Z, cH, aa, ab, ac, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, ad, ae, cS, cT, af, ag, cU, cV, cW, cX, cY, cZ, c0, c1, ah int64
	var ai, c2, c3, aj, c4, ak, c5, c6, n int64
	var c7, c8, al, c9, da, am, db, o, dc, an, dd, z, ao, ap, de, aq float64
	var ar, p, df, as, dg, A, dh, di, at, au, dj, dk float64
	_, _ = aB, aC
	av = m.G0
	a = av - 3104
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto m
	}
	aw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aw-(a+1040)) < 131073 {
		goto m
	}
	Fn8678(m, a+1040)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = k
	bc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bf
	Fn9878(m, a+960, a+768, a+752)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bh
	az = Fn10129(m, a+736, 6352, 1)
	b = m.M
	if az != 0 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bj
n:
	m.G0 = a + 3104
	return
a:
	return
w:
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if l != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	c7 = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(c7, float64(1))
y:
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	B = q + l1
	c8 = *(*float64)(unsafe.Add(b, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(c8)
	h = q + C
	al = base.F64_convert_i32_u(C)
	i = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	aB = base.B2i32(i != 72)
	aC = base.B2i32(i&-129 != 67)
z:
	u = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = u
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bm
A:
	c = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	r = base.I32_wrap_i64(c)
	if r == 4 {
		goto B
	}
	if u&4294967295 != 4 {
		goto C
	}
B:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bq
	Fn9070(m, a+992, 1, a+656, a+640)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
D:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(B)+400)))
	am = *(*float64)(unsafe.Add(b, uint32(B)+392))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = base.I64_extend_i32_u(F) & 255
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if bv != 1 {
		goto o
	}
	if F&255 != 1 {
		goto o
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+992))
	if base.F64_lt(db, am) != 0 {
		goto p
	}
e:
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	W = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	ar = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	X = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if X != 1 {
		goto E
	}
	if W != 1 {
		goto c
	}
	if base.F64_eq(aq, ar) != 0 {
		goto f
	}
c:
	if i != 72 {
		goto F
	}
	if c != 1 {
		goto i
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(p)
G:
	if 2147483646 < uint32(e) {
		goto r
	}
	if base.F64_ne(p, base.F64_convert_i32_u(e)) != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(aW) <= uint32(e) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(aX) <= uint32(e) {
		goto g
	}
	aY = *(*int32)(unsafe.Add(b, uint32(h)+4))
	g = *(*int64)(unsafe.Add(b, uint32(q+aY+e<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto H
	}
	A = base.F64_reinterpret_i64(g)
	y = 1
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = A
j:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cC
	a3 = Fn10129(m, a+64, 111648, 1)
	b = m.M
	if a3 != 0 {
		goto I
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cE
	goto n
x:
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = P
	bk = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = O
	Fn9558(m, a+1024, a+720, a+704)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
J:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cR
	if l != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	di = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_add(di, float64(1))
L:
	at = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	af = *(*int64)(unsafe.Add(b, uint32(a)+872))
	au = *(*float64)(unsafe.Add(b, uint32(a)+864))
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if ag != 1 {
		goto M
	}
	if af != 1 {
		goto b
	}
	if base.F64_ne(at, au) != 0 {
		goto b
	}
	j = l3
	n = l
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	dk = *(*float64)(unsafe.Add(b, uint32(j)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = dk
	goto n
C:
	if c == 1 {
		D = a + 1024
		goto N
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bs
	Fn9067(m, a+3088, a+688)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = a + 3088
N:
	c9 = *(*float64)(unsafe.Add(b, uint32(D)))
	if u == 1 {
		E = a + 1008
		goto O
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bu
	Fn9067(m, a+928, a+672)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = a + 928
O:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	da = *(*float64)(unsafe.Add(b, uint32(E)))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_sub(c9, da)
	goto D
p:
	if i != 72 {
		goto P
	}
	if c != 1 {
		goto k
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto t
	}
	d = base.I32_trunc_sat_f64_u(o)
Q:
	if 2147483646 < uint32(d) {
		goto u
	}
	if base.F64_ne(o, base.F64_convert_i32_u(d)) != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(aI) <= uint32(d) {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(aJ) <= uint32(d) {
		goto h
	}
	aK = *(*int32)(unsafe.Add(b, uint32(h)+4))
	f = *(*int64)(unsafe.Add(b, uint32(q+aK+d<<3)))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto R
	}
	z = base.F64_reinterpret_i64(f)
	w = 1
v:
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = z
l:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bU
	Fn8032(m, a+3088, a, a+480)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if 1 < uint64(R+-1) {
		goto S
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto e
	}
T:
	if r == 1 {
		T = c
		goto U
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bY
	Fn9067(m, a+3088, a+448)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = S
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bZ
	T = S & 4294967295
U:
	if base.I32_wrap_i64(T) != 4 {
		goto V
	}
	U = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = V
	Fn9085(m, a+896, a+432)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b3
	Fn9070(m, a+3088, 0, a+416, a+400)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b5
W:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b7
	goto A
o:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bz
	aG = Fn10149(m, a+624, a+608)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto e
	}
	goto p
k:
	bN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bQ
	Fn9878(m, a+3088, a+560, a+544)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bS
	goto l
P:
	if c != 1 {
		goto k
	}
	if i&-129 != 67 {
		goto k
	}
	bH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bK
	Fn9060(m, a+3088, a+592, a+576)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bM
	goto l
t:
	if base.F64_gt(o, float64(0)) != 0 {
		goto X
	}
	G = 0
Y:
	d = G
	goto Q
X:
	G = -1
	goto Y
u:
	bD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bG
	Fn9878(m, a+976, a+528, a+512)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto l
h:
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = al
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Q
	bB = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bB
	Fn9424(m, a+3088, a+496, d)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	dd = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	z = dd
	w = bC
	goto v
R:
	if f&4398046511104 == 0 {
		goto Z
	}
	H = a + 3088
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	dc = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	an = dc
	v = bA
aa:
	if base.I32_wrap_i64(v) != 0 {
		z = an
		w = v
		goto v
	}
	goto h
Z:
	an = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	v = int64(uint64(f)>>43) & 255
	goto aa
S:
	if R == 0 {
		goto e
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bW
	aQ = Fn10003(m, a+464)
	b = m.M
	if aQ == 0 {
		goto e
	}
	goto T
V:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	de = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(de, float64(1))
	goto W
f:
	goto J
E:
	I = base.I32_wrap_i64(W)
	s = base.I32_wrap_i64(X)
	if s&-129 != 67 {
		goto ab
	}
	if I&-129 == 67 {
		goto ac
	}
ab:
	if s != I {
		goto c
	}
	if s != 4 {
		goto ad
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cb
	aU = Fn10146(m, a+384, a+368)
	b = m.M
	if aU == 0 {
		goto f
	}
	goto c
ad:
	if base.I32_trunc_sat_f64_u(aq) == base.I32_trunc_sat_f64_u(ar) {
		goto f
	}
	goto c
ac:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cf
	aV = Fn10130(m, a+352, a+336)
	b = m.M
	if aV == 0 {
		goto c
	}
	goto f
i:
	cv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cy
	Fn9878(m, a+3088, a+144, a+128)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cA
	goto j
F:
	if c != 1 {
		goto i
	}
	if i&-129 != 67 {
		goto i
	}
	cp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cs
	Fn9060(m, a+3088, a+176, a+160)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cu
	goto j
q:
	if base.F64_gt(p, float64(0)) != 0 {
		goto ae
	}
	J = 0
af:
	e = J
	goto G
ae:
	J = -1
	goto af
r:
	cj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cm
	Fn9878(m, a+3088, a+112, a+96)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = co
	goto j
g:
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = al
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	ch = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ch
	Fn9424(m, a+3088, a+80, e)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	dg = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	A = dg
	y = ci
	goto s
H:
	if g&4398046511104 == 0 {
		goto ag
	}
	K = a + 3088
	*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	df = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	as = df
	x = cg
ah:
	if base.I32_wrap_i64(x) != 0 {
		A = as
		y = x
		goto s
	}
	goto g
ag:
	as = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	x = int64(uint64(g)>>43) & 255
	goto ah
I:
	if r == 1 {
		aa = c
		goto ai
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cG
	Fn9067(m, a+3088, a+48)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Z
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cH
	aa = Z & 4294967295
ai:
	if base.I32_wrap_i64(aa) != 4 {
		goto aj
	}
	ab = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	Fn9085(m, a+800, a+32)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cL
	Fn9070(m, a+3088, 0, a+16, a)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cN
ak:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cP
	goto z
aj:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(dh, float64(1))
	goto ak
K:
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ad
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ae
	cS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	Fn9558(m, a+864, a+320, a+304)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto L
b:
	if r != 4 {
		goto al
	}
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ah
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ai
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ai
	Fn9070(m, a+3088, 1, a+208, a+192)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aj
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c4
	j = a + 976
	n = aj
	goto d
M:
	L = base.I32_wrap_i64(af)
	t = base.I32_wrap_i64(ag)
	if t&-129 != 67 {
		goto am
	}
	if L&-129 == 67 {
		goto an
	}
am:
	if t != L {
		goto b
	}
	if t != 4 {
		goto ao
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cX
	a8 = Fn10146(m, a+288, a+272)
	b = m.M
	if a8 != 0 {
		goto b
	}
	j = l3
	n = l
	goto d
an:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c1
	a9 = Fn10130(m, a+256, a+240)
	b = m.M
	if a9 != 0 {
		j = l3
		n = l
		goto d
	}
	goto b
ao:
	if base.I32_trunc_sat_f64_u(at) != base.I32_trunc_sat_f64_u(au) {
		goto b
	}
	j = l3
	n = l
	goto d
al:
	ak = 1
	if c == ak {
		N = a + 1024
		goto ap
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c6
	Fn9067(m, a+3088, a+224)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = a + 3088
ap:
	dj = *(*float64)(unsafe.Add(b, uint32(N)))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_add(dj, float64(-1))
	j = a + 976
	n = ak
	goto d
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bM, a, bN, bO, bP, A, bQ, d, B, bR, X, C, f, Y, bS, bT int32
	var Z, bU, bV, bW, bX, aa, bY, bZ, p, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ab, ce, cf, ac, cg, ad, ch, ci, cj int32
	var ae, ck, cl, af, cm, cn, co, cp, D, cq, cr, cs, ct, cu, cv, cw int32
	var ag, E, e, ah, cx, cy, ai, cz, F, cA, cB, cC, aj, ak, cD, cE int32
	var q, g, cF, cG, cH, cI, cJ, al, cK, am, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, an, cW, ao, ap, cX, aq, cY, ar, as, cZ, at int32
	var c0, c1, c2, G, h, c3 int32
	var c, au, c4, c5, c6, c7, av, i, c8, c9, da, db, j, aw, ax, dc int64
	var dd, ay, az, de, aA, df, aB, aC, aD, aE, dg, dh, aF, aG, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, H, I, aH, aI, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, aJ, dC, dD, aK, dE, aL, aM, J, K, aN int64
	var dF, dG, dH, dI, dJ, aO, r, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var aP, dT, dU, aQ, aR, L, N, aS, dV, dW, dX, dY, dZ, aT, aU, aV int64
	var aW, aX, d0, d1, d2, d3, d4, d5, d6, aY, aZ, d7, d8, d9, ea, a0 int64
	var a1, eb, ec, ed, ee, O, P, ef, eg, eh, ei, a2, a3, ej, ek, el int64
	var em, en, eo, ep, eq, a4, a5, er, a6, es, et, a7, a8, k, eu, ev int64
	var l, a9, ba, ew, ex, bb, bc, ey, bd, ez, eA, eB, Q, R, be, bf int64
	var eC, eD, bg, bh, bi, bj, s, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var t, eN, eO, eP, eQ, eR, eS, eT, eU, bk, eV, eW, eX, eY, bl, bm int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, u int64
	var fe, ff, fg, fh, fi, fj, fk, v, fl, fm, S, fn, fo, fp, bn, w int64
	var fq, fr, fs, ft, fu, fv, fw, bo, bp, fx, fy, bq, fz, fA, br, fB int64
	var fC, fD, bs, bt, x, fE, fF, bu, fG, fH, fI, bv, bw, n, fJ, fK int64
	var fL, bx int64
	var fM, fN, T, by, fO, fP, fQ, fR, bz, bA, fS, fT, fU, fV, bB, bC float64
	var fW, bD, bE, fX, fY, y, bF, fZ, f0, U, bG, V, W, f1, z, bH float64
	var f2, bI, bJ, f3, bK, o, bL float64
	bM = m.G0
	a = bM - 4032
	m.G0 = a
	if 33030144 <= uint32(a+1968) {
		goto t
	}
	bN = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bN-(a+1968)) < 131073 {
		goto t
	}
	Fn8678(m, a+1968)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	fM = *(*float64)(unsafe.Add(b, uint32(l3)))
	au = int64(*(*uint32)(unsafe.Add(b, uint32(l3)+8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	if au == 72 {
		A = 0
		goto D
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c5
	Fn9115(m, a+1952, a+1472)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c7
	Fn10116(m, a+1456)
	b = m.M
	fN = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	A = base.I32_trunc_sat_f64_u(fN)
D:
	bQ = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	B = d + A
	bR = *(*int32)(unsafe.Add(b, _consts[4]))
	X = base.I32_trunc_sat_f64_u(fM)
	C = d + X
	f = bQ
	av = 0
u:
	if au != 72 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(b, uint32(C)))
	if Y <= f {
		goto v
	}
	if uint32(Y) <= uint32(f) {
		goto e
	}
	bS = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bS) <= uint32(f) {
		goto e
	}
	bT = *(*int32)(unsafe.Add(b, uint32(C)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bT+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = i
f:
	az = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = az
	de = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = de
	if base.I32_wrap_i64(az) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(X)
	aA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aA
	df = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = df
	Fn9424(m, a+1920, a+1408, f)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
G:
	p = f + 1
g:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aB
	Fn10157(m, a+4016, a+1392, 139696, 4905816)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aD
	b1 = Fn10129(m, a+1376, 597280, 4)
	b = m.M
	if b1 != 0 {
		f = p
		goto u
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dh
	Fn10157(m, a+4016, a+1360, 139696, 4905888)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aF
	b3 = Fn10129(m, a+1344, 102208, 10)
	b = m.M
	if b3 == 0 {
		goto c
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dj
	Fn10157(m, a+1904, a+1328, 183536, 4905960)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dl
	Fn10157(m, a+1888, a+1312, 97528, 4906032)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dn
	Fn10157(m, a+1872, a+1296, 139696, 4906104)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dp
	b7 = Fn10129(m, a+1280, 135696, 8)
	b = m.M
	if b7 == 0 {
		goto c
	}
	dq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dr
	Fn10157(m, a+4016, a+1264, 316048, 4906176)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = H
	Fn10157(m, a+4016, a+1248, 633496, 4906248)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aH
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dt
	Fn10157(m, a+1824, a+1232, 183536, 4906320)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dv
	Fn10157(m, a+1808, a+1216, 97528, 4906392)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dB
	Fn9870(m, a+1856, a+1200, a+1184, a+1168)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	if aJ == 0 {
		goto c
	}
	if aJ != 7 {
		goto H
	}
	fO = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	if base.I32_trunc_sat_f64_u(fO) == 0 {
		goto c
	}
H:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dD
	Fn10157(m, a+4016, a+1152, 657688, 4906464)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aK
	dE = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dE
	ab = base.I32_wrap_i64(aK)
	if ab == 81 {
		goto I
	}
	if ab != 72 {
		goto J
	}
	fP = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	ce = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fP))+12))
	if ce == 0 {
		goto K
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aL
	Fn10157(m, a+4016, a+992, 266656, 4906536)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = K
	ac = d + l1
	aN = int64(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[34]))))
	fQ = *(*float64)(unsafe.Add(b, uint32(ac)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aN
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dH
	Fn9870(m, a+4016, a+976, a+960, a+944)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dJ
L:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dQ
w:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if 1 < uint64(bo+-1) {
		goto M
	}
	bp = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bp
	U = float64(0)
	bG = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	ar = base.F64_gt(bG, U) | base.F64_lt(bG, U)
	if ar != 0 {
		goto N
	}
	V = float64(1)
O:
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = V
	if ar == 0 {
		goto h
	}
	bw = bp
	bK = V
P:
	h = 1
	n = bw
	o = bK
b:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if fJ != 0 {
		goto Q
	}
	if A == 0 {
		goto R
	}
Q:
	Fn10117(m)
	b = m.M
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a))) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fL
	Fn9116(m, a+4016, a)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
R:
	if h != 0 {
		goto S
	}
	bx = 2
T:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bx
	if h != 0 {
		goto U
	}
	bL = float64(1)
V:
	*(*float64)(unsafe.Add(b, uint32(l0))) = bL
	m.G0 = a + 4032
	return
a:
	return
v:
	h = 0
	n = 0
	o = float64(0)
	goto b
x:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fw
	goto w
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(l1)
	aq = d + l1
	bn = int64(*(*uint8)(unsafe.Add(b, uint32(aq)+uint32(_consts[34]))))
	f0 = *(*float64)(unsafe.Add(b, uint32(aq)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bn
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = w
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = w
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fs
	Fn9629(m, a+4016, a+1040, a+1024, a+1008)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fu
	goto x
W:
	h = 1
	n = S
	o = float64(0)
	goto b
e:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ay
	goto f
E:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c9
	Fn9207(m, a+4016, a+1440)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = db
	bV = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bV) < 3 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bW) <= 2 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(b, uint32(B)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bX)+16))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j
k:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if 1 < uint64(ax+-1) {
		goto Y
	}
	T = float64(0)
	by = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.F64_gt(by, T)|base.F64_lt(by, T) != 1 {
		p = f
		goto g
	}
	h = 0
	n = 0
	o = T
	goto b
F:
	if i&4398046511104 != 0 {
		Z = a + 4016
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
j:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aw
	goto k
X:
	if j&4398046511104 != 0 {
		aa = a + 1648
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
Y:
	if ax == 0 {
		p = f
		goto g
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dd
	bY = Fn10003(m, a+1424)
	b = m.M
	if bY != 0 {
		goto v
	}
	p = f
	goto g
c:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d6
	Fn10157(m, a+4016, a+704, 139696, 4906896)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aY
	co = Fn10129(m, a+688, 102208, 10)
	b = m.M
	if co != 0 {
		D = a + 1936
		goto Z
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d8
	Fn10157(m, a+4016, a+672, 594416, 4906968)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ea
	D = a + 1888
Z:
	a0 = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = a0
	eb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ee
	Fn10157(m, a+4016, a+656, 139696, 4907040)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = O
	ef = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ei
	Fn9870(m, a+4016, a+640, a+624, a+608)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a2
	Fn10157(m, a+1840, a+592, 139696, 4907112)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ek
	ct = Fn10129(m, a+576, 647096, 9)
	b = m.M
	if ct != 0 {
		goto y
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = em
	cu = Fn10129(m, a+560, 645368, 6)
	b = m.M
	if cu != 0 {
		goto y
	}
	h = 1
	n = 2
	o = float64(0)
	goto b
J:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aT
	Fn10157(m, a+1776, a+880, 266656, 6275112)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aW
	af = d + l1
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[34]))))
	fT = *(*float64)(unsafe.Add(b, uint32(af)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aX
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aW
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d2
	Fn9870(m, a+4016, a+864, a+848, a+832)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = d4
	goto w
I:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dS
	Fn8778(m, a+1616, a+1136)
	b = m.M
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(aP+-1) {
		goto aa
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto z
	}
	goto i
K:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(l1)
	ad = d + l1
	aO = int64(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[34]))))
	fR = *(*float64)(unsafe.Add(b, uint32(ad)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aO
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = r
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dM
	Fn9195(m, a+4016, a+928, a+912, a+896)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dO
	goto L
z:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aQ
	Fn10157(m, a+4016, a+1104, 266656, 4906680)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = N
	ae = d + l1
	aS = int64(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[34]))))
	fS = *(*float64)(unsafe.Add(b, uint32(ae)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aS
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dX
	Fn9870(m, a+4016, a+1088, a+1072, a+1056)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dZ
	goto x
aa:
	if aP == 0 {
		goto i
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dU
	ci = Fn10003(m, a+1120)
	b = m.M
	if ci == 0 {
		goto i
	}
	goto z
y:
	en = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eq
	Fn9942(m, a+1744, a+544, a+528)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a5
	er = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = er
	a6 = a5 & 4294967295
	if a6 == 72 {
		goto ab
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = et
	Fn9115(m, a+4016, a+512)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a7
	Fn10116(m, a+496)
	b = m.M
ab:
	fU = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	ag = base.I32_trunc_sat_f64_u(fU)
	E = d + ag
	e = 0
d:
	if a6 != 72 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(b, uint32(E)))
	if ah <= e {
		goto l
	}
	if uint32(ah) <= uint32(e) {
		goto m
	}
	cx = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(cx) <= uint32(e) {
		goto m
	}
	cy = *(*int32)(unsafe.Add(b, uint32(E)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cy+e<<3)))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = k
n:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bc
	ey = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ey
	if base.I32_wrap_i64(bc) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(ag)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bd
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ez
	Fn9424(m, a+4016, a+448, e)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eB
ae:
	q = a + 1840
	g = e + 1
o:
	Q = *(*int64)(unsafe.Add(b, uint32(q)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(q)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Q
	Fn10157(m, a+4016, a+432, 139696, 4907184)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = be
	cG = Fn10129(m, a+416, 98552, 18)
	b = m.M
	if cG == 0 {
		e = g
		goto d
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eD
	Fn10157(m, a+4016, a+400, 597000, 4907256)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bg
	Fn10157(m, a+4016, a+384, 596928, 4907328)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bi
	Fn10157(m, a+1792, a+368, 135176, 4907400)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = s
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eE
	if s == 0 {
		goto A
	}
	fW = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	al = base.I32_trunc_sat_f64_u(fW)
	if s != 7 {
		goto af
	}
	if al == 0 {
		goto A
	}
af:
	cK = Fn10113(m, bR+8036, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(cK)
	am = base.I32_wrap_i64(s)
	if am == 81 {
		goto ag
	}
	if am != 72 {
		goto ah
	}
	cL = *(*int32)(unsafe.Add(b, uint32(d+al)+12))
	if cL == 0 {
		goto ai
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eG
	Fn10157(m, a+1696, a+208, 266656, 4907904)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eM
	Fn9870(m, a+1712, a+192, a+176, a+160)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
p:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	fY = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	y = fY
	v = fk
aj:
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = v
	if 1 < uint64(v+-1) {
		goto ak
	}
	an = 1
	bF = float64(0)
	if base.F64_gt(y, bF)|base.F64_lt(y, bF) != an {
		e = g
		goto d
	}
	ao = an
al:
	S = 2
	ap = ao
am:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if fn != 0 {
		goto an
	}
	fZ = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	if base.I32_trunc_sat_f64_u(fZ) == 0 {
		goto ao
	}
an:
	Fn10117(m)
	b = m.M
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fp
	Fn9116(m, a+4016, a+16)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
ao:
	if ap == 0 {
		f = p
		av = S
		goto u
	}
	goto W
l:
	S = av
	ap = 0
	goto am
ap:
	ao = 1
	goto al
m:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bb
	goto n
ac:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ev
	Fn9207(m, a+1728, a+480)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fV = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	F = d + base.I32_trunc_sat_f64_u(fV)
	cA = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(cA) < 3 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(cB) <= 2 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cC)+16))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = l
r:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if 1 < uint64(ba+-1) {
		goto ar
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto l
	}
	q = a + 1728
	g = e
	goto o
ad:
	if k&4398046511104 != 0 {
		ai = a + 4016
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
q:
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = a9
	goto r
aq:
	if l&4398046511104 != 0 {
		aj = a + 1536
		*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
ar:
	ak = a + 1728
	if ba == 0 {
		q = ak
		g = e
		goto o
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ex
	cD = Fn10003(m, a+464)
	b = m.M
	if cD != 0 {
		goto l
	}
	q = ak
	g = e
	goto o
s:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	Fn9629(m, a+4016, a+256, a+240, a+224)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fj
	goto p
A:
	Fn10017(m, 42, 97192)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e6
	Fn10157(m, a+1680, a+96, 266656, 6275184)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fc
	Fn9870(m, a+4016, a+80, a+64, a+48)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	fX = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	y = fX
	v = fd
	goto aj
ag:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eU
	Fn8778(m, a+1504, a+352)
	b = m.M
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if 1 < uint64(bk+-1) {
		goto as
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto B
	}
	goto s
ai:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = t
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	Fn9195(m, a+4016, a+144, a+128, a+112)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eS
	goto p
B:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eY
	Fn10157(m, a+4016, a+320, 266656, 4907976)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bl
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e2
	Fn9870(m, a+4016, a+304, a+288, a+272)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = e4
	goto p
as:
	if bk == 0 {
		goto s
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eW
	cP = Fn10003(m, a+336)
	b = m.M
	if cP == 0 {
		goto s
	}
	goto B
ak:
	if v == 0 {
		e = g
		goto d
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fm
	cW = Fn10003(m, a+32)
	b = m.M
	if cW == 0 {
		e = g
		goto d
	}
	goto ap
h:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fA
	Fn10157(m, a+1840, a+800, 657912, 4906752)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if base.B2i32(br == 0) == 0 {
		goto at
	}
	z = float64(1)
au:
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = z
	bH = float64(0)
	if base.F64_gt(z, bH)|base.F64_lt(z, bH) != 0 {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(l1)
	at = d + l1
	fB = int64(*(*uint8)(unsafe.Add(b, uint32(at)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fB
	f2 = *(*float64)(unsafe.Add(b, uint32(at)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = f2
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fD
	Fn10157(m, a+4016, a+784, 657912, 4906824)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bt
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = x
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bs
	Fn9870(m, a+1584, a+768, a+752, a+736)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if 1 < uint64(bu+-1) {
		goto aw
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	bJ = float64(0)
	G = base.F64_gt(bI, bJ) | base.F64_lt(bI, bJ) ^ 1
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(G)
av:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fI
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bv
	f3 = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	h = 1
	n = bv
	o = f3
	goto b
M:
	if bo != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = 4607182418800017408
	goto h
N:
	V = U
	goto O
ax:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fy
	bq = 2
	as = Fn10003(m, a+816)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bq
	if as != 0 {
		goto ay
	}
	W = float64(1)
az:
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = W
	if as != 0 {
		bw = bq
		bK = W
		goto P
	}
	goto h
ay:
	W = float64(0)
	goto az
at:
	f1 = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	z = base.F64_convert_i32_u(base.B2i32(br == 7) & base.B2i32(base.I32_trunc_sat_f64_u(f1) == 0))
	goto au
aw:
	if base.B2i32(bu == 0) != 0 {
		G = 1
		goto C
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fH
	c2 = Fn10003(m, a+720)
	b = m.M
	G = base.B2i32(c2 == 0)
	goto C
S:
	bx = n
	goto T
U:
	bL = o
	goto V
}
func Fn9183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b7, j, b8, ge, gf, gg, gh, b9, ca, gi, gj, cb, gk, gl, gm int64
	var gn, aR, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, cc, cd, gI, gJ, gK, gL, ce, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, aS, gY, gZ, g0, cf, e, cg, g1 int64
	var g2, g3, g4, ch, ci, g5, g6, cj, g7, g8, ck, g9, ha, hb, hc, hd int64
	var cl, he, hf, hg, cm, hh, hi, hj, hk, hl, hm, hn, aT, ho, hp, G int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, cn, co int64
	var cp, cq, hE, hF, hG, hH, cr, cs, hI, hJ, ct, hK, hL, cu, hM, hN int64
	var hO, hP, hQ, cv, hR, hS, aU, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, aV, h5, aW, h6, h7, cw, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, cx, ii, ij, ik, il, im, in, io, ip, cy, iq, ir, cz, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, aX, iC, iD, iE, iF int64
	var iG, b, h, n, d, k, af, iH, aY, H, cA, cB, cC, cD, ag, cE int32
	var iI, iJ, cF, cG, I, aZ, iK, cH, iL, cI, cJ, iM, cK, ah, iN, a0 int32
	var a1, ai, cL, cM, iO, aj, a2, ak, iP, cN, J, cO, cP, iQ, cQ, cR int32
	var iR, cS, a3, iS, iT, cT, a4, cU, cV, K, cW, iU, iV, a5, a6, a7 int32
	var iW, cX, iX, o, iY, cY, iZ, i0, i1, al, a8, i2, i3, cZ, c0, c1 int32
	var c2, c3, p, i4, a9, ba, i5, c4, q, bb, c5, c6, am, an, bc, i6 int32
	var c7, ao, bd, r, i7, i8, i9, ja, jb, L, c8, ap, be, jc, c9, da int32
	var db, dc, jd, bf, dd, de, df, dg, dh, di, dj, je, dk, dl, dm, bg int32
	var jf, aq, dn, jg, do, dp, jh, dq, dr, bh, ar, ji, ds, bi, dt, jj int32
	var N, du, jk, dv, jl, dw, dx, dy, jm, dz, dA, jn, dB, dC, jo, jp int32
	var jq, dD, jr, js, bj, jt, ju, jv, bk, jw, jx, dE, jy, jz, jA, jB int32
	var jC, dF, jD, jE, jF, dG, dH, dI, jG, jH, jI, jJ, dJ, c, s, as int32
	var jK, bl, O, dK, dL, dM, dN, at, dO, jL, jM, dP, dQ, P, bm, jN int32
	var dR, jO, dS, dT, jP, dU, au, jQ, bn, bo, av, dV, dW, jR, aw, bp int32
	var ax, jS, dX, Q, dY, dZ, jT, d0, d1, jU, d2, bq, jV, jW, d3, br int32
	var d4, d5, R, d6, jX, jY, bs, bt, bu, jZ, d7, j0, t, j1, d8, j2 int32
	var j3, j4, ay, bv, j5, j6, d9, ea, eb, ec, ed, u, j7, bw, bx, j8 int32
	var ee, v, by, ef, eg, az, aA, bz, j9, eh, aB, bA, w, ka, kb, kc int32
	var kd, ke, S, ei, aC, bB, kf, ej, ek, el, em, kg, bC, en, eo, ep int32
	var eq, er, es, et, kh, eu, ev, ew, bD, ki, aD, ex, kj, ey, ez, kk int32
	var eA, eB, bE, eC, kl, km, kn, eD, ko, eE, kp, kq, kr, eF, ks, kt int32
	var eG, ku, kv, x, eH, eI, bF, y, aE, kw, bG, T, eJ, aF, eK, kx int32
	var ky, eL, eM, U, bH, kz, eN, kA, eO, eP, kB, eQ, aG, kC, bI, bJ int32
	var aH, eR, eS, kD, aI, bK, aJ, kE, eT, V, eU, eV, kF, eW, eX, kG int32
	var eY, bL, kH, kI, eZ, bM, e0, e1, W, e2, kJ, kK, bN, bO, bP, kL int32
	var e3, kM, z, kN, e4, kO, kP, kQ, aK, bQ, kR, kS, e5, e6, e7, e8 int32
	var e9, A, kT, bR, bS, kU, fa, B, bT, fb, fc, aL, aM, bU, kV, fd int32
	var aN, bV, C, kW, kX, kY, kZ, k0, X, fe, aO, bW, k1, ff, fg, fh int32
	var fi, k2, bX, fj, fk, fl, fm, fn, fo, fp, k3, fq, fr, fs, bY, k4 int32
	var aP, ft, k5, fu, fv, k6, fw, fx, bZ, fy, k7, k8, k9, fz, la, fA int32
	var lb, lc, fB, fC, aQ, ld, fD, b0, fE, le, Y, fF, fG, fH, lf, lg int32
	var fI, fJ, lh, li, lj, lk, ll, lm, b1, Z, ln, fK, b2, fL, lo, fM int32
	var fN, fO, lp, lq, fP, fQ, lr, fR, ls, lt, b3, lu, lv, lw, lx, ly int32
	var aa, i, fS, fT, lz, fU, fV, fW, lA, fX, fY, lB, fZ, f0, lC, lD int32
	var lE, f1, lF, lG, b4, lH, lI, lJ, b5, lK, lL, f2, lM, lN, lO, lP int32
	var lQ, lR int32
	var f3, l, lS, ab, D, lT, f4, lU, f, lV, f5, g, lW, ac, E, lX float64
	var lY, lZ, f6, f7, l5, f8, b6, l6, ad, F, l7, f9, l8, l9, ma, mb float64
	var ga, gb, mc, gc, md, gd float64
	ae = 0
	iG = m.G0
	b = iG - 1072
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ae
	f3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(f3)
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = base.I32_wrap_i64(b7)
	if n != 7 {
		goto d
	}
	if h == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = d + h
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if af != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f3
	iH = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = iH * 20
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cA = aY + H
	if base.I32_wrap_i64(j) != 5 {
		goto aj
	}
	if aY < 1 {
		goto d
	}
	cB = base.I32_trunc_sat_f64_u(l)
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto ak
	}
	cD = cC
al:
	ag = H
am:
	cE = d + ag
	iI = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if iI != cD {
		goto an
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cE+18))))
	if iJ&255 == 5 {
		o = ag
		goto j
	}
an:
	cF = ag + 20
	if cF < cA {
		ag = cF
		goto am
	}
d:
	if n != 33 {
		goto ao
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gC
	Fn9298(m, b+1056, b+48, b+32, b+16, b)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	lU = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_eq(lU, float64(0)) != 0 {
		goto ap
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gE
f:
	m.G0 = b + 1072
	return
aq:
	Fn10017(m, 42, 4424)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 4384)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 4344)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iB
	md = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	i = base.I32_trunc_sat_f64_u(md)
	fS = c + i
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gd = *(*float64)(unsafe.Add(a, uint32(l3)))
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(fS)+6)))
	if lz != 0 {
		goto at
	}
	fU = c + fT + aa*20
	*(*uint8)(unsafe.Add(a, uint32(fU)+17)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(fU)+8)) = gd
au:
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto g
	}
	if i == 0 {
		goto g
	}
	lA = 0
	fX = *(*int32)(unsafe.Add(a, _consts[36]))
	if fX == lA {
		goto g
	}
	fY = int32(uint32(i) >> 4)
	if uint32(i) < uint32(fX) {
		goto av
	}
	lB = *(*int32)(unsafe.Add(a, _consts[37]))
	fZ = int32(uint32(i) >> 5)
	f0 = lB + fZ&134217472 + fZ&224
	iC = *(*int64)(unsafe.Add(a, uint32(f0)))
	iD = *(*int64)(unsafe.Add(a, uint32(f0)+16))
	if iC&(int64(1)<<(uint(base.I64_extend_i32_u(fY))%64))&(iD^-1) == 0 {
		goto aw
	}
av:
	lC = *(*int32)(unsafe.Add(a, _consts[38]))
	lD = 1
	*(*uint8)(unsafe.Add(a, uint32(lC+int32(uint32(i)>>9)))) = uint8(lD)
aw:
	lE = *(*int32)(unsafe.Add(a, _consts[39]))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(lE+fY))))
	if f1 == 7 {
		goto g
	}
	if f1 == 246 {
		goto g
	}
	lF = 7
	lG = *(*int32)(unsafe.Add(a, _consts[40]))
	b4 = int32(uint32(i) >> 13)
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG+b4))))
	switch lH + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
g:
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iF
	goto f
i:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ip
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cy
	fR = base.I32_wrap_i64(cy)
	if fR == 7 {
		goto u
	}
	if fR != 33 {
		goto az
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ir
	Fn8776(m, b+1056, b+128)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(cz+-1) {
		goto aA
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	gb = float64(0)
	b3 = base.F64_gt(ga, gb) | base.F64_lt(ga, gb) ^ 1
v:
	gc = base.F64_convert_i32_u(b3)
aB:
	if base.F64_ne(gc, float64(0)) != 0 {
		goto aq
	}
aC:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iz
	lx = Fn9137(m, b+80, b+64, l4, 14)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	aa = lx
	goto t
w:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ih
	ln = *(*int32)(unsafe.Add(a, _consts[41]))
	ma = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	fK = c + base.I32_trunc_sat_f64_u(ma)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(fK)+6)))
	if b2 != 0 {
		goto aD
	}
	fL = fK + 12
aE:
	lo = *(*int32)(unsafe.Add(a, uint32(fL)))
	if b2 != 0 {
		goto aF
	}
	fM = 20
aG:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c+lo+Z*fM+16))))
	if fN&1 == 0 {
		goto aH
	}
	mb = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	fO = c + base.I32_trunc_sat_f64_u(mb)
	lp = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+6)))
	if lq != 0 {
		goto aI
	}
	fP = Z*20 + 8
aJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(c+fP+lp)+4))
	if fQ == 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(fQ)
	cx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = im
	Fn9870(m, b+1056, b+288, b+272, b+256)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
	goto f
p:
	Z = b1 + -1
	goto w
aK:
	Fn10017(m, 42, 4264)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 4344)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn10017(m, 42, 4312)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 4264)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 72400)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if base.I32_wrap_i64(ce) == 7 {
		cf = ce
		goto y
	}
	if 11 < uint32(n+-80) {
		goto aN
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gR
	Fn9292(m, l0, b+752, b+736, b+720)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto f
m:
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gu
	goto e
n:
	gm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gn
	ji = *(*int32)(unsafe.Add(a, _consts[41]))
	lT = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ds = d + base.I32_trunc_sat_f64_u(lT)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ds)+6)))
	if bi != 0 {
		goto aO
	}
	dt = ds + 12
aP:
	jj = *(*int32)(unsafe.Add(a, uint32(dt)))
	N = ar + -1
	if bi != 0 {
		goto aQ
	}
	du = 20
aR:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d+jj+N*du+16))))
	if jk&9 != 8 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if jl != 0 {
		goto aS
	}
	dw = d + dv + N*20
	*(*uint8)(unsafe.Add(a, uint32(dw)+17)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(dw)+8)) = f4
aT:
	if uint32(base.I32_wrap_i64(aR)) < 3 {
		goto h
	}
	jm = 0
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
	if dz == jm {
		goto h
	}
	dA = int32(uint32(h) >> 4)
	if uint32(h) < uint32(dz) {
		goto aU
	}
	jn = *(*int32)(unsafe.Add(a, _consts[37]))
	dB = int32(uint32(h) >> 5)
	dC = jn + dB&134217472 + dB&224
	gp = *(*int64)(unsafe.Add(a, uint32(dC)))
	gq = *(*int64)(unsafe.Add(a, uint32(dC)+16))
	if gp&(int64(1)<<(uint(base.I64_extend_i32_u(dA))%64))&(gq^-1) == 0 {
		goto aV
	}
aU:
	jo = *(*int32)(unsafe.Add(a, _consts[38]))
	jp = 1
	*(*uint8)(unsafe.Add(a, uint32(jo+int32(uint32(h)>>9)))) = uint8(jp)
aV:
	jq = *(*int32)(unsafe.Add(a, _consts[39]))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(jq+dA))))
	if dD == 7 {
		goto h
	}
	if dD == 246 {
		goto h
	}
	jr = 7
	js = *(*int32)(unsafe.Add(a, _consts[40]))
	bj = int32(uint32(h) >> 13)
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+bj))))
	switch jt + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
h:
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gs
	goto f
aY:
	ar = a8 + 1
	goto n
z:
	if bh == 0 {
		goto d
	}
	ar = bh
	goto n
A:
	if base.F64_lt(D, float64(0)) != 0 {
		goto aZ
	}
	dq = 2147483647
a0:
	if base.F64_ne(D, D) != 0 {
		goto a1
	}
	dr = dq
a2:
	bh = dr
	goto z
ai:
	if base.I32_wrap_i64(j) != 5 {
		goto a3
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if cY == 0 {
		goto m
	}
	iZ = 0
	i0 = *(*int32)(unsafe.Add(a, _consts[41]))
	i1 = *(*int32)(unsafe.Add(a, uint32(d+i0+af*24)+8))
	al = i1 + d + 17
	a8 = iZ
a4:
	i2 = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	if i2 != base.I32_trunc_sat_f64_u(l) {
		goto a5
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if i3&255 == 5 {
		goto aY
	}
a5:
	cZ = a8 + 1
	if cY != cZ {
		al = al + 12
		a8 = cZ
		goto a4
	}
	goto d
j:
	if o == 0 {
		goto d
	}
	iY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-iY), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bh = base.I32_trunc_sat_f64_s(D)
	goto z
aj:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cG&8 != 0 {
		goto a6
	}
	if aY < 1 {
		goto d
	}
	I = H
a7:
	aZ = d + I
	iK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if iK != l4 {
		goto a8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if cH == base.I32_trunc_sat_f64_u(l) {
		o = I
		goto j
	}
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b8
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gf
	iL = Fn10130(m, b+864, b+848)
	a = m.M
	if iL != 0 {
		o = I
		goto j
	}
a8:
	cI = I + 20
	if cI < cA {
		I = cI
		goto a7
	}
	goto d
ak:
	cD = cB
	goto al
a6:
	if cG&32 == 0 {
		goto a9
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gh
	cJ = b + 1056
	iM = 0
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	lS = *(*float64)(unsafe.Add(a, uint32(b+912)))
	ah = cK + base.I32_trunc_sat_f64_u(lS)
	iN = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a0 = cK + iN
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+19)))
	ai = a1 & 31
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	cM = int32(1) << (uint(a1) % 32)
	if cM < 16 {
		aj = iM
		goto B
	}
	if 15 < uint32(ai) {
		goto ba
	}
	ab = base.F64_convert_i32_u(int32(5) << (uint(ai) % 32))
bb:
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aj = base.I32_trunc_sat_f64_s(ab)
B:
	a2 = int32(int64(a0) + int64(int32(20)<<(uint(a1)%32)))
	if aj == 0 {
		goto bc
	}
	base.MemoryFill(m, a2, int32(0), aj)
bc:
	if cL < 1 {
		goto bd
	}
	ak = 0
be:
	iP = *(*int32)(unsafe.Add(a, uint32(a0+ak*20)))
	cN = iP
bf:
	J = cN & int32(int64(int32(2)<<(uint(ai)%32))+int64(int32(-1)))
	if cM < 32769 {
		goto bg
	}
	cO = 2
	cP = a2 + int32(uint32(J)>>(uint(cO)%32))*20 + J<<(uint(cO)%32)&12
	iQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if iQ != 0 {
		goto D
	}
	cQ = ak + 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	a3 = cQ
bh:
	if a3 != cL {
		ak = a3
		goto be
	}
bd:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(cJ))) = b9
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = b9
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	iT = iS & 223
	*(*uint8)(unsafe.Add(a, uint32(ah)+4)) = uint8(iT)
a9:
	cT = d + H
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+19)))
	cU = int32(int64(cT) + int64(int32(20)<<(uint(a4)%32)))
	cV = l4
bi:
	K = cV & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a4)%32) < 32769 {
		goto bj
	}
	cW = 2
	iU = *(*int32)(unsafe.Add(a, uint32(cU+int32(uint32(K)>>(uint(cW)%32))*20+K<<(uint(cW)%32)&12)))
	a5 = iU
bk:
	if a5 == 0 {
		goto d
	}
	a6 = H + -20 + a5*20
	a7 = d + a6
	iW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if iW != l4 {
		goto bl
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cX == base.I32_trunc_sat_f64_u(l) {
		o = a6
		goto j
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ca
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gj
	iX = Fn10130(m, b+896, b+880)
	a = m.M
	if iX != 0 {
		o = a6
		goto j
	}
bl:
	cV = K + 1
	goto bi
C:
	iO = Fn10005(m, ab)
	a = m.M
	aj = iO
	goto B
ba:
	ab = base.F64_convert_i32_s(int32(10) << (uint(ai) % 32))
	goto bb
bm:
	cS = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(cR))) = uint16(cS)
	a3 = cS
	goto bh
D:
	cN = J + 1
	goto bf
bg:
	cR = a2 + J>>3*20 + J<<1&14
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if iR == 0 {
		goto bm
	}
	goto D
bj:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(cU+K>>3*20+K<<1&14))))
	a5 = iV
	goto bk
a3:
	if af == 1 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[41]))
	c1 = af * 24
	c2 = c0 + c1
	c3 = d + c2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+6)))
	if 11 < uint32(p) {
		goto bn
	}
	if p == 0 {
		goto m
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	a9 = d + i4 + 8
	ba = 0
bo:
	i5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if i5 == l4 {
		goto bp
	}
	c4 = ba + 1
	if p != c4 {
		a9 = a9 + 12
		ba = c4
		goto bo
	}
	goto d
E:
	jg = *(*int32)(unsafe.Add(a, uint32(d+dn+c1)+8))
	do = d + jg + aq*12
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp == base.I32_trunc_sat_f64_u(l) {
		ar = aq
		goto n
	}
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(do+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(dp)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cb
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gl
	jh = Fn10130(m, b+944, b+928)
	a = m.M
	if jh == 0 {
		goto d
	}
	ar = aq
	goto n
bp:
	aq = ba + 1
	dn = c0
	goto E
bn:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = q + c2
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	am = 32
bq:
	an = am << 1
	if am < p<<1 {
		am = an
		goto bq
	}
	bc = am + -1
	if c5 != 0 {
		dd = c5
		goto br
	}
	if uint32(an) < 8193 {
		goto bs
	}
	i6 = Fn10019(m, an, 0)
	a = m.M
	L = i6
q:
	c8 = 2147483647
	if uint32(L) < uint32(c8) {
		goto bt
	}
	ap = c8
bu:
	if p < 1 {
		goto bv
	}
	be = 0
bw:
	jc = *(*int32)(unsafe.Add(a, uint32(q+c6+8+be*12)))
	c9 = jc
bx:
	da = c9 & bc
	db = 1
	dc = q + ap + da<<(uint(db)%32)
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	if jd != 0 {
		c9 = da + db
		goto bx
	}
	bf = be + 1
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(bf)
	if bf < p {
		be = bf
		goto bw
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ap
	dd = ap
br:
	de = q + dd
	df = l4 & bc
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(de+df<<1))))
	if dg == 0 {
		goto F
	}
	dh = dg
	di = df
by:
	dj = dh & 65535
	je = *(*int32)(unsafe.Add(a, uint32(q+c6+-4+dj*12)))
	if je == l4 {
		goto bz
	}
	dk = 1
	dl = (di + dk) & bc
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(de+dl<<(uint(dk)%32)))))
	if dm == 0 {
		goto F
	}
	dh = dm
	di = dl
	goto by
G:
	if bg == 0 {
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, _consts[41]))
	aq = bg
	dn = jf
	goto E
bs:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>3))+uint32(_consts[42]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[43]))))
	bd = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[44])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[45])))
	if uint32(i7) <= uint32(r) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[44]))) = r + ao
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[39]))
	ja = 254
	*(*uint8)(unsafe.Add(a, uint32(i9+int32(uint32(r)>>4)))) = uint8(ja)
	if ao == i8 {
		L = r
		goto q
	}
	base.MemoryFill(m, q+r, int32(0), ao)
	L = r
	goto q
bA:
	jb = Fn10019(m, ao, 0)
	a = m.M
	L = jb
	goto q
bt:
	ap = L
	goto bu
F:
	bg = 0
	goto G
bz:
	bg = dj
	goto G
aZ:
	dq = -2147483648
	goto a0
a1:
	dr = 0
	goto a2
aO:
	dt = d + ji + bi*24 + 8
	goto aP
aQ:
	du = 12
	goto aR
aS:
	dx = d + dv
	dy = N << 3
	*(*float64)(unsafe.Add(a, uint32(dx+dy+N&-8+8))) = f4
	*(*uint8)(unsafe.Add(a, uint32(dx+N+dy&-64))) = uint8(aR)
	goto aT
H:
	jA = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(jA+int32(uint32(h)>>4)))) = uint8(jr)
	goto h
aX:
	if h&8191 != 0 {
		goto h
	}
	goto H
aW:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[46]))
	bk = jv + bj*12
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
	if jw&8 == ju {
		dE = bj
		goto bB
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	dE = jx
bB:
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	jz = base.I32_rem_u_s(h-dE<<13, jy)
	if jz == 0 {
		goto H
	}
	goto h
ao:
	gF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gG
	if n != 9 {
		goto e
	}
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
	dF = jC + h
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+20)))
	if jD != 0 {
		goto e
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gH&4294967167 != 67 {
		goto e
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cc
	cd = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cd
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	jE = Fn10130(m, b+832, b+816)
	a = m.M
	if jE == 0 {
		goto e
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jF != 1 {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(f, base.F64_trunc(f)) != 0 {
		goto e
	}
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto bC
	}
	if base.F64_lt(base.F64_div(float64(1), f), float64(0)) != 0 {
		goto e
	}
bC:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto I
	}
	dI = base.I32_trunc_sat_f64_s(f)
bD:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dI
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	goto f
a:
	return
I:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bE
	}
	dG = 2147483647
bF:
	if base.F64_ne(f, f) != 0 {
		goto bG
	}
	dH = dG
bH:
	dI = dH
	goto bD
bE:
	dG = -2147483648
	goto bF
bG:
	dH = 0
	goto bH
y:
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	dJ = base.I32_trunc_sat_f64_u(f5)
	if dJ == 0 {
		goto aM
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	s = c + dJ
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if as != 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f5
	jK = *(*int32)(unsafe.Add(a, uint32(s)))
	bl = jK * 20
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dK = bl + O
	if base.I32_wrap_i64(e) != 5 {
		goto bJ
	}
	if bl < 1 {
		goto c
	}
	dL = base.I32_trunc_sat_f64_u(g)
	dM = 2147483647
	if uint32(dL) < uint32(dM) {
		goto bK
	}
	dN = dM
bL:
	at = O
bM:
	dO = c + at
	jL = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	if jL != dN {
		goto bN
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(dO+18))))
	if jM&255 == 5 {
		t = at
		goto k
	}
bN:
	dP = at + 20
	if dP < dK {
		at = dP
		goto bM
	}
c:
	if n != 7 {
		goto bO
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ck
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g9
	eC = base.I32_wrap_i64(ck)
	if eC == 7 {
		goto J
	}
	if eC != 33 {
		goto bP
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hb
	Fn9297(m, b+1040, b+512)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
K:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hg
bQ:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hq
	if G == 0 {
		goto i
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if G != 7 {
		goto bR
	}
	if base.I32_trunc_sat_f64_u(f7) == 0 {
		goto i
	}
bR:
	eG = base.I32_wrap_i64(G)
	if eG == 7 {
		f8 = f7
		cn = G
		goto L
	}
	if eG != 33 {
		goto bS
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hy
	Fn9298(m, b+1056, b+480, b+464, b+448, b+432)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hA
	goto f
aN:
	if n != 36 {
		goto bT
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gV
	Fn9343(m, b+960, b+800, b+784)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if jI != 0 {
		goto x
	}
	lV = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(lV) != 0 {
		goto x
	}
bT:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gX
	Fn9295(m, b+1056, b+768)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gY
	if base.I32_wrap_i64(aS) == 7 {
		cf = aS
		goto y
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g0
	goto f
o:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h7
	ld = *(*int32)(unsafe.Add(a, _consts[41]))
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	fD = c + base.I32_trunc_sat_f64_u(l8)
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+6)))
	if b0 != 0 {
		goto bU
	}
	fE = fD + 12
bV:
	le = *(*int32)(unsafe.Add(a, uint32(fE)))
	Y = aQ + -1
	if b0 != 0 {
		goto bW
	}
	fF = 20
bX:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c+le+Y*fF+16))))
	if fG&1 == 0 {
		goto bY
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	fH = c + base.I32_trunc_sat_f64_u(l9)
	lf = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(fH)+6)))
	if lg != 0 {
		goto bZ
	}
	fI = Y*20 + 8
b0:
	fJ = *(*int32)(unsafe.Add(a, uint32(c+fI+lf)+4))
	if fJ == 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(fJ)
	cw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ic
	Fn9870(m, b+1056, b+592, b+576, b+560)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ie
	goto f
b1:
	aQ = bv + 1
	goto o
M:
	if bE != 0 {
		aQ = bE
		goto o
	}
	goto c
N:
	if base.F64_lt(E, float64(0)) != 0 {
		goto b2
	}
	eA = 2147483647
b3:
	if base.F64_ne(E, E) != 0 {
		goto b4
	}
	eB = eA
b5:
	bE = eB
	goto M
bI:
	if base.I32_wrap_i64(e) != 5 {
		goto b6
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if d8 == 0 {
		goto c
	}
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[41]))
	j4 = *(*int32)(unsafe.Add(a, uint32(c+j3+as*24)+8))
	ay = j4 + c + 17
	bv = j2
b7:
	j5 = *(*int32)(unsafe.Add(a, uint32(ay+-5)))
	if j5 != base.I32_trunc_sat_f64_u(g) {
		goto b8
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if j6&255 == 5 {
		goto b1
	}
b8:
	d9 = bv + 1
	if d8 != d9 {
		ay = ay + 12
		bv = d9
		goto b7
	}
	goto c
k:
	if t == 0 {
		goto c
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	E = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-j1), float64(20)), float64(1))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto N
	}
	bE = base.I32_trunc_sat_f64_s(E)
	goto M
bJ:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dQ&8 != 0 {
		goto b9
	}
	if bl < 1 {
		goto c
	}
	P = O
ca:
	bm = c + P
	jN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if jN != l4 {
		goto cb
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if dR == base.I32_trunc_sat_f64_u(g) {
		t = P
		goto k
	}
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(dR)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cg
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g2
	jO = Fn10130(m, b+624, b+608)
	a = m.M
	if jO != 0 {
		t = P
		goto k
	}
cb:
	dS = P + 20
	if dS < dK {
		P = dS
		goto ca
	}
	goto c
bK:
	dN = dL
	goto bL
b9:
	if dQ&32 == 0 {
		goto cc
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g4
	dT = b + 1056
	jP = 0
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	lW = *(*float64)(unsafe.Add(a, uint32(b+672)))
	au = dU + base.I32_trunc_sat_f64_u(lW)
	jQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bn = dU + jQ
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	av = bo & 31
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	dW = int32(1) << (uint(bo) % 32)
	if dW < 16 {
		aw = jP
		goto O
	}
	if 15 < uint32(av) {
		goto cd
	}
	ac = base.F64_convert_i32_u(int32(5) << (uint(av) % 32))
ce:
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aw = base.I32_trunc_sat_f64_s(ac)
O:
	bp = int32(int64(bn) + int64(int32(20)<<(uint(bo)%32)))
	if aw == 0 {
		goto cf
	}
	base.MemoryFill(m, bp, int32(0), aw)
cf:
	if dV < 1 {
		goto cg
	}
	ax = 0
ch:
	jS = *(*int32)(unsafe.Add(a, uint32(bn+ax*20)))
	dX = jS
ci:
	Q = dX & int32(int64(int32(2)<<(uint(av)%32))+int64(int32(-1)))
	if dW < 32769 {
		goto cj
	}
	dY = 2
	dZ = bp + int32(uint32(Q)>>(uint(dY)%32))*20 + Q<<(uint(dY)%32)&12
	jT = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if jT != 0 {
		goto Q
	}
	d0 = ax + 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	bq = d0
ck:
	if bq != dV {
		ax = bq
		goto ch
	}
cg:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(dT))) = ch
	*(*int64)(unsafe.Add(a, uint32(dT)+8)) = ch
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	jW = jV & 223
	*(*uint8)(unsafe.Add(a, uint32(au)+4)) = uint8(jW)
cc:
	d3 = c + O
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+19)))
	d4 = int32(int64(d3) + int64(int32(20)<<(uint(br)%32)))
	d5 = l4
cl:
	R = d5 & int32(int64(int32(2)<<(uint(br)%32))+int64(int32(-1)))
	if int32(1)<<(uint(br)%32) < 32769 {
		goto cm
	}
	d6 = 2
	jX = *(*int32)(unsafe.Add(a, uint32(d4+int32(uint32(R)>>(uint(d6)%32))*20+R<<(uint(d6)%32)&12)))
	bs = jX
cn:
	if bs == 0 {
		goto c
	}
	bt = O + -20 + bs*20
	bu = c + bt
	jZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if jZ != l4 {
		goto co
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if d7 == base.I32_trunc_sat_f64_u(g) {
		t = bt
		goto k
	}
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(d7)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ci
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g6
	j0 = Fn10130(m, b+656, b+640)
	a = m.M
	if j0 != 0 {
		t = bt
		goto k
	}
co:
	d5 = R + 1
	goto cl
P:
	jR = Fn10005(m, ac)
	a = m.M
	aw = jR
	goto O
cd:
	ac = base.F64_convert_i32_s(int32(10) << (uint(av) % 32))
	goto ce
cp:
	d2 = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(d1))) = uint16(d2)
	bq = d2
	goto ck
Q:
	dX = Q + 1
	goto ci
cj:
	d1 = bp + Q>>3*20 + Q<<1&14
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if jU == 0 {
		goto cp
	}
	goto Q
cm:
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(d4+R>>3*20+R<<1&14))))
	bs = jY
	goto cn
b6:
	if as == 1 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, _consts[41]))
	eb = as * 24
	ec = ea + eb
	ed = c + ec
	u = int32(*(*uint16)(unsafe.Add(a, uint32(ed)+6)))
	if 11 < uint32(u) {
		goto cq
	}
	if u == 0 {
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	bw = c + j7 + 8
	bx = 0
cr:
	j8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if j8 == l4 {
		goto cs
	}
	ee = bx + 1
	if u != ee {
		bw = bw + 12
		bx = ee
		goto cr
	}
	goto c
R:
	kj = *(*int32)(unsafe.Add(a, uint32(c+ex+eb)+8))
	ey = c + kj + aD*12
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ez == base.I32_trunc_sat_f64_u(g) {
		aQ = aD
		goto o
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ey+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(ez)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g8
	kk = Fn10130(m, b+704, b+688)
	a = m.M
	if kk == 0 {
		goto c
	}
	aQ = aD
	goto o
cs:
	aD = bx + 1
	ex = ea
	goto R
cq:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	by = v + ec
	ef = *(*int32)(unsafe.Add(a, uint32(by)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(by)+8))
	az = 32
ct:
	aA = az << 1
	if az < u<<1 {
		az = aA
		goto ct
	}
	bz = az + -1
	if ef != 0 {
		en = ef
		goto cu
	}
	if uint32(aA) < 8193 {
		goto cv
	}
	j9 = Fn10019(m, aA, 0)
	a = m.M
	S = j9
r:
	ei = 2147483647
	if uint32(S) < uint32(ei) {
		goto cw
	}
	aC = ei
cx:
	if u < 1 {
		goto cy
	}
	bB = 0
cz:
	kf = *(*int32)(unsafe.Add(a, uint32(v+eg+8+bB*12)))
	ej = kf
cA:
	ek = ej & bz
	el = 1
	em = v + aC + ek<<(uint(el)%32)
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	if kg != 0 {
		ej = ek + el
		goto cA
	}
	bC = bB + 1
	*(*uint16)(unsafe.Add(a, uint32(em))) = uint16(bC)
	if bC < u {
		bB = bC
		goto cz
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = aC
	en = aC
cu:
	eo = v + en
	ep = l4 & bz
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(eo+ep<<1))))
	if eq == 0 {
		goto S
	}
	er = eq
	es = ep
cB:
	et = er & 65535
	kh = *(*int32)(unsafe.Add(a, uint32(v+eg+-4+et*12)))
	if kh == l4 {
		goto cC
	}
	eu = 1
	ev = (es + eu) & bz
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(eo+ev<<(uint(eu)%32)))))
	if ew == 0 {
		goto S
	}
	er = ew
	es = ev
	goto cB
T:
	if bD == 0 {
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, _consts[41]))
	aD = bD
	ex = ki
	goto R
cv:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>3))+uint32(_consts[42]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1)+uint32(_consts[43]))))
	bA = eh * 12
	w = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44])))
	ka = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	if uint32(ka) <= uint32(w) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44]))) = w + aB
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[39]))
	kd = 254
	*(*uint8)(unsafe.Add(a, uint32(kc+int32(uint32(w)>>4)))) = uint8(kd)
	if aB == kb {
		S = w
		goto r
	}
	base.MemoryFill(m, v+w, int32(0), aB)
	S = w
	goto r
cD:
	ke = Fn10019(m, aB, 0)
	a = m.M
	S = ke
	goto r
cw:
	aC = S
	goto cx
S:
	bD = 0
	goto T
cC:
	bD = et
	goto T
b2:
	eA = -2147483648
	goto b3
b4:
	eB = 0
	goto b5
bO:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	hh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hh
	eE = base.I32_wrap_i64(cm)
	if eE == 7 {
		goto U
	}
	if eE != 33 {
		goto cE
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hj
	Fn9297(m, b+1040, b+544)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	lY = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	f6 = lY
	aT = hk
cF:
	if base.I32_wrap_i64(aT) == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = f6
cG:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hp
	goto bQ
J:
	lX = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	eD = c + base.I32_trunc_sat_f64_u(lX)
	he = int64(*(*uint8)(unsafe.Add(a, uint32(eD)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = he
	ko = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_s(ko)
	goto K
bP:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hd
	Fn9295(m, b+1056, b+496)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if kn == 7 {
		goto J
	}
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	goto K
V:
	Fn9435(m, b+1056, n)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto cG
U:
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	eF = c + base.I32_trunc_sat_f64_u(lZ)
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(eF)+5)))
	ks = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	f6 = base.F64_convert_i32_s(ks)
	aT = hn
	goto cF
cE:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hm
	Fn9295(m, b+1056, b+528)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if kr != 7 {
		goto V
	}
	goto U
L:
	x = base.I32_trunc_sat_f64_u(g)
	eH = 2147483647
	if uint32(x) < uint32(eH) {
		goto cH
	}
	eI = eH
cI:
	co = e & 4294967295
	b6 = f8
	cp = cn
cJ:
	bF = base.I32_trunc_sat_f64_u(b6)
	if bF == 0 {
		goto b
	}
	y = c + bF
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if aE != 0 {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = b6
	kw = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = kw * 20
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eJ = bG + T
	if co != 5 {
		goto cL
	}
	if bG < 1 {
		goto b
	}
	aF = T
cM:
	eK = c + aF
	kx = *(*int32)(unsafe.Add(a, uint32(eK+4)))
	if kx != eI {
		goto cN
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(eK+18))))
	if ky&255 == 5 {
		z = aF
		goto l
	}
cN:
	eL = aF + 20
	if eL < eJ {
		aF = eL
		goto cM
	}
b:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cu
	hM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hM
	fy = base.I32_wrap_i64(cu)
	if fy == 7 {
		goto W
	}
	if fy != 33 {
		goto cO
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hO
	Fn9297(m, b+1040, b+240)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
X:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hS
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	fA = base.I32_wrap_i64(aU)
	if fA == 7 {
		aW = aU
		goto Y
	}
	if fA != 33 {
		goto cP
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h0
	Fn9298(m, b+1056, b+208, b+192, b+176, b+160)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h2
	goto f
bS:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hC
	Fn9295(m, b+976, b+416)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	l5 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	f8 = l5
	cn = hD
	goto L
cH:
	eI = x
	goto cI
Z:
	if bZ != 0 {
		b1 = bZ
		goto p
	}
	goto b
aa:
	if base.F64_lt(F, float64(0)) != 0 {
		goto cQ
	}
	fw = 2147483647
cR:
	if base.F64_ne(F, F) != 0 {
		goto cS
	}
	fx = fw
cT:
	bZ = fx
	goto Z
cK:
	if co != 5 {
		goto cU
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if e4 == 0 {
		goto b
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[41]))
	kQ = *(*int32)(unsafe.Add(a, uint32(c+kP+aE*24)+8))
	aK = c + 17 + kQ
	bQ = kO
cV:
	kR = *(*int32)(unsafe.Add(a, uint32(aK+-5)))
	if kR != x {
		goto cW
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if kS&255 == 5 {
		Z = bQ
		goto w
	}
cW:
	e5 = bQ + 1
	if e4 != e5 {
		aK = aK + 12
		bQ = e5
		goto cV
	}
	goto b
l:
	if z == 0 {
		goto b
	}
	kN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	F = base.F64_add(base.F64_div(base.F64_convert_i32_s(z-kN), float64(20)), float64(1))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	bZ = base.I32_trunc_sat_f64_s(F)
	goto Z
cL:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if eM&8 != 0 {
		goto cX
	}
	if bG < 1 {
		goto b
	}
	U = T
cY:
	bH = c + U
	kz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if kz != l4 {
		goto cZ
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if eN == x {
		z = U
		goto l
	}
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(bH+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(eN)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cq
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hF
	kA = Fn10130(m, b+320, b+304)
	a = m.M
	if kA != 0 {
		z = U
		goto l
	}
cZ:
	eO = U + 20
	if eO < eJ {
		U = eO
		goto cY
	}
	goto b
cX:
	if eM&32 == 0 {
		goto c0
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hH
	eP = b + 1056
	kB = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	l6 = *(*float64)(unsafe.Add(a, uint32(b+368)))
	aG = eQ + base.I32_trunc_sat_f64_u(l6)
	kC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bI = eQ + kC
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+19)))
	aH = bJ & 31
	eR = *(*int32)(unsafe.Add(a, uint32(aG)))
	eS = int32(1) << (uint(bJ) % 32)
	if eS < 16 {
		aI = kB
		goto ab
	}
	if 15 < uint32(aH) {
		goto c1
	}
	ad = base.F64_convert_i32_u(int32(5) << (uint(aH) % 32))
c2:
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	aI = base.I32_trunc_sat_f64_s(ad)
ab:
	bK = int32(int64(bI) + int64(int32(20)<<(uint(bJ)%32)))
	if aI == 0 {
		goto c3
	}
	base.MemoryFill(m, bK, int32(0), aI)
c3:
	if eR < 1 {
		goto c4
	}
	aJ = 0
c5:
	kE = *(*int32)(unsafe.Add(a, uint32(bI+aJ*20)))
	eT = kE
c6:
	V = eT & int32(int64(int32(2)<<(uint(aH)%32))+int64(int32(-1)))
	if eS < 32769 {
		goto c7
	}
	eU = 2
	eV = bK + int32(uint32(V)>>(uint(eU)%32))*20 + V<<(uint(eU)%32)&12
	kF = *(*int32)(unsafe.Add(a, uint32(eV)))
	if kF != 0 {
		goto ad
	}
	eW = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	bL = eW
c8:
	if bL != eR {
		aJ = bL
		goto c5
	}
c4:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(eP))) = cr
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = cr
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	kI = kH & 223
	*(*uint8)(unsafe.Add(a, uint32(aG)+4)) = uint8(kI)
c0:
	eZ = c + T
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+19)))
	e0 = int32(int64(eZ) + int64(int32(20)<<(uint(bM)%32)))
	e1 = l4
c9:
	W = e1 & int32(int64(int32(2)<<(uint(bM)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bM)%32) < 32769 {
		goto da
	}
	e2 = 2
	kJ = *(*int32)(unsafe.Add(a, uint32(e0+int32(uint32(W)>>(uint(e2)%32))*20+W<<(uint(e2)%32)&12)))
	bN = kJ
db:
	if bN == 0 {
		goto b
	}
	bO = T + -20 + bN*20
	bP = c + bO
	kL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if kL != l4 {
		goto dc
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if e3 == x {
		z = bO
		goto l
	}
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(e3)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cs
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hJ
	kM = Fn10130(m, b+352, b+336)
	a = m.M
	if kM != 0 {
		z = bO
		goto l
	}
dc:
	e1 = W + 1
	goto c9
ac:
	kD = Fn10005(m, ad)
	a = m.M
	aI = kD
	goto ab
c1:
	ad = base.F64_convert_i32_s(int32(10) << (uint(aH) % 32))
	goto c2
dd:
	eY = aJ + 1
	*(*uint16)(unsafe.Add(a, uint32(eX))) = uint16(eY)
	bL = eY
	goto c8
ad:
	eT = V + 1
	goto c6
c7:
	eX = bK + V>>3*20 + V<<1&14
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	if kG == 0 {
		goto dd
	}
	goto ad
da:
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(e0+W>>3*20+W<<1&14))))
	bN = kK
	goto db
cU:
	if aE == 1 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[41]))
	e7 = aE * 24
	e8 = e6 + e7
	e9 = c + e8
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+6)))
	if 11 < uint32(A) {
		goto de
	}
	if A == 0 {
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	bR = c + kT + 8
	bS = 0
df:
	kU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if kU == l4 {
		goto dg
	}
	fa = bS + 1
	if A != fa {
		bR = bR + 12
		bS = fa
		goto df
	}
	goto b
ae:
	k5 = *(*int32)(unsafe.Add(a, uint32(c+ft+e7)+8))
	fu = c + k5 + aP*12
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if fv == x {
		b1 = aP
		goto p
	}
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(fu+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(fv)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ct
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hL
	k6 = Fn10130(m, b+400, b+384)
	a = m.M
	if k6 == 0 {
		goto b
	}
	b1 = aP
	goto p
dg:
	aP = bS + 1
	ft = e6
	goto ae
de:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = B + e8
	fb = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aL = 32
dh:
	aM = aL << 1
	if aL < A<<1 {
		aL = aM
		goto dh
	}
	bU = aL + -1
	if fb != 0 {
		fj = fb
		goto di
	}
	if uint32(aM) < 8193 {
		goto dj
	}
	kV = Fn10019(m, aM, 0)
	a = m.M
	X = kV
s:
	fe = 2147483647
	if uint32(X) < uint32(fe) {
		goto dk
	}
	aO = fe
dl:
	if A < 1 {
		goto dm
	}
	bW = 0
dn:
	k1 = *(*int32)(unsafe.Add(a, uint32(B+fc+8+bW*12)))
	ff = k1
do:
	fg = ff & bU
	fh = 1
	fi = B + aO + fg<<(uint(fh)%32)
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(fi))))
	if k2 != 0 {
		ff = fg + fh
		goto do
	}
	bX = bW + 1
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(bX)
	if bX < A {
		bW = bX
		goto dn
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = aO
	fj = aO
di:
	fk = B + fj
	fl = l4 & bU
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fk+fl<<1))))
	if fm == 0 {
		goto af
	}
	fn = fm
	fo = fl
dp:
	fp = fn & 65535
	k3 = *(*int32)(unsafe.Add(a, uint32(B+fc+-4+fp*12)))
	if k3 == l4 {
		goto dq
	}
	fq = 1
	fr = (fo + fq) & bU
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fk+fr<<(uint(fq)%32)))))
	if fs == 0 {
		goto af
	}
	fn = fs
	fo = fr
	goto dp
ag:
	if bY == 0 {
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[41]))
	aP = bY
	ft = k4
	goto ae
dj:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>3))+uint32(_consts[42]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(fd<<1)+uint32(_consts[43]))))
	bV = fd * 12
	C = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[44])))
	kW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[45])))
	if uint32(kW) <= uint32(C) {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[44]))) = C + aN
	kX = 0
	kY = *(*int32)(unsafe.Add(a, _consts[39]))
	kZ = 254
	*(*uint8)(unsafe.Add(a, uint32(kY+int32(uint32(C)>>4)))) = uint8(kZ)
	if aN == kX {
		X = C
		goto s
	}
	base.MemoryFill(m, B+C, int32(0), aN)
	X = C
	goto s
dr:
	k0 = Fn10019(m, aN, 0)
	a = m.M
	X = k0
	goto s
dk:
	aO = X
	goto dl
af:
	bY = 0
	goto ag
dq:
	bY = fp
	goto ag
cQ:
	fw = -2147483648
	goto cR
cS:
	fx = 0
	goto cT
W:
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	fz = c + base.I32_trunc_sat_f64_u(l7)
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(fz)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hR
	la = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_s(la)
	goto X
cO:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hQ
	Fn9295(m, b+1056, b+224)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if k9 == 7 {
		goto W
	}
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	goto X
Y:
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	fB = base.I32_trunc_sat_f64_u(f9)
	if fB == bF {
		goto i
	}
	fC = 0
	if base.B2i32(aW == 7)&base.B2i32(fB == fC) == fC {
		b6 = f9
		cp = aW
		goto cJ
	}
	goto i
cP:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h4
	Fn9295(m, b+1056, b+144)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h5
	if aV == 0 {
		goto i
	}
	aW = aV
	goto Y
bY:
	if fG&8 == 0 {
		goto aK
	}
	aa = Y
	goto t
bU:
	fE = c + ld + b0*24 + 8
	goto bV
bW:
	fF = 12
	goto bX
bZ:
	fI = Y<<3 + Y&-8 + 8
	goto b0
aH:
	if fN&8 == 0 {
		goto ar
	}
	goto i
aD:
	fL = c + ln + b2*24 + 8
	goto aE
aF:
	fM = 12
	goto aG
aI:
	fP = Z<<3 + Z&-8 + 8
	goto aJ
u:
	mc = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mc))+4)))
	gc = base.F64_convert_i32_u(lw & 1)
	goto aB
az:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iv
	Fn9295(m, b+1040, b+96)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if lv != 7 {
		goto aC
	}
	goto u
aA:
	if base.B2i32(cz == 0) != 0 {
		b3 = 1
		goto v
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = it
	lt = Fn10003(m, b+112)
	a = m.M
	b3 = base.B2i32(lt == 0)
	goto v
at:
	fV = c + fT
	fW = aa << 3
	*(*float64)(unsafe.Add(a, uint32(fV+fW+aa&-8+8))) = gd
	*(*uint8)(unsafe.Add(a, uint32(fV+aa+fW&-64))) = uint8(aX)
	goto au
ah:
	lO = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(lO+int32(uint32(i)>>4)))) = uint8(lF)
	goto g
ay:
	if i&8191 != 0 {
		goto g
	}
	goto ah
ax:
	lI = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[46]))
	b5 = lJ + b4*12
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+2)))
	if lK&8 == lI {
		f2 = b4
		goto ds
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	f2 = lL
ds:
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	lN = base.I32_rem_u_s(i-f2<<13, lM)
	if lN == 0 {
		goto ah
	}
	goto g
	goto g
}
