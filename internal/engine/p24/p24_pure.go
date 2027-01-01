package p24

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p23"
	"unsafe"
)

func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var cy, a, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ac, ad, ae, af int32
	var ag, cJ, cK, cL, ah, ai, aj, ak, al, cM, cN, cO, am, an, ao, ap int32
	var aq, cP, cQ, cR, cS, cT, cU, ar, as, at, au, av, aw, t, ax, C int32
	var cV, cW, ay, az, aA, aB, cX, aC, u, cY, cZ, aD, c0, aE, v, c1 int32
	var c2, w, aF, f, aG, D, c3, c4, c5, aH, c6, c7, c8, c9, E, da int32
	var aI, x, db, dc, y, z, dd, de, df, dg, dh, aJ, g, di, dj, dk int32
	var aK, dl, dm, dn, do, aL, dp, dq, aM, aN, aO, dr, ds, aP, aQ, dt int32
	var aR, du, dv, dw, dx, dy, aS, aT, aU, dz, aV, aW, dA, aX, aY, dB int32
	var aZ, a0, dC, dD int32
	var d, dE, dF, dG, dH, dI, dJ, dK, dL, a1, a2, dM, dN, dO, dP, a3 int64
	var a4, dQ, dR, dS, dT, a5, a6, dU, dV, dW, dX, a7, a8, dY, dZ, d0 int64
	var d1, d2, a9, d3, d4, d5, d6, d7, ba, bb, d8, d9, bc, ea, eb, ec int64
	var bd, ed, ee, ef, eg, eh, be, bf, ei, ej, bg, ek, el, em, bh, en int64
	var eo, ep, eq, er, bi, bj, es, et, eu, ev, ew, ex, bk, bl, ey, ez int64
	var bm, bn, eA, eB, bo, bp, eC, bq, eD, eE, br, A, bs, eF, eG, eH int64
	var eI, eJ, F, G, bt, bu, eK, eL, eM, eN, eO, eP, bv, bw, eQ, eR int64
	var eS, eT, bx, eU, H, I, by, bz, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var bA, bB, e3, e4, e5, e6, e7, e8, h, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bC, bD, fr, bE, fs int64
	var ft, fu, fv, fw, fx, bF, bG, J, K, bH, bI, fy, fz, fA, fB, fC int64
	var fD, fE, fF, bJ, bK, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, i, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd, bL, bM, ge, bN, gf, gg, gh, bO int64
	var bP, bQ, gi, gj, bR, gk, gl, gm, bS, gn, gp, gq, gr, gs, gt, bT int64
	var bU, gu, gv, gw, gx, gy, gz, L, gA, gB, gC, gD, gE, gF, bV, N int64
	var gG, gH, gI, bW, bX, gJ, gK, bY, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, bZ, gW, gX, gY, b0 int64
	var l, b1, O, b2, B, b3, P, b4, n, b5, Q, b6, b7, R, b8, o float64
	var b9, S, ca, cb, T, cc, p, cd, U, ce, cf, V, cg, gZ, g0, c float64
	var ch, W, ci, g1, g2, g3, g4, g5, e, g6, g7, g8, cj, q, ck, X float64
	var cl, g9, ha, hb, cm, cn, hc, co, cp, hd, he, r, cq, Y, cr, hf float64
	var j, cs, Z, ct, hg, k, cu, aa, cv, s, cw, ab, cx float64
	_ = dd
	cy = m.G0
	a = cy - 4176
	m.G0 = a
	if 33030144 <= uint32(a+2128) {
		goto l
	}
	cz = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cz-(a+2128)) < 131073 {
		goto l
	}
	Fn946(m, a+2128)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d
	dE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dF
	Fn2673(m, a+2096, a+1440, 87600, 1332728)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = l4
	cC = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cC == 0 {
		goto E
	}
	dI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dL
	Fn1576(m, a+2080, a+1424, 87600, a+1408, 1332800, 1)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a2
	dM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a2
	Fn1576(m, a+1952, a+1392, 90448, a+1376, 1332872, 1)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dP
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a4
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a4
	Fn1576(m, a+1952, a+1360, 90472, a+1344, 1332944, 1)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dT
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a6
	dU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = a6
	Fn1576(m, a+1952, a+1328, 90576, a+1312, 1333016, 1)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dX
	a7 = 4680963497314484224
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = a8
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = a8
	Fn1266(m, a+2016, a+1296, a+1280, 917785176)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if d0 == 1 {
		ac = a + 2016
		goto F
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d2
	Fn1125(m, a+1856, a+1264)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ac = a + 1856
F:
	l = *(*float64)(unsafe.Add(b, uint32(ac)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	B = base.F64_abs(l4)
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
J:
	a9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a9
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_s(ag & ae)
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a9
	Fn1576(m, a+1952, a+1248, 90616, a+1232, 1333088, 1)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = d7
	ba = 4680954701221462016
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bb
	d8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bb
	Fn1266(m, a+1952, a+1216, a+1200, -30831259)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bc
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ea
	if bc == 1 {
		ah = a + 2016
		goto K
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ec
	Fn1125(m, a+1856, a+1184)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ah = a + 1856
K:
	n = *(*float64)(unsafe.Add(b, uint32(ah)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
M:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
O:
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_s(al & aj)
	ed = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bd
	Fn1576(m, a+1952, a+1168, 90488, a+1152, 1333160, 1)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eh
	be = 4681193845000503296
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = be
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bf
	ei = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bf
	Fn1266(m, a+1952, a+1136, a+1120, 118560404)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bg
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ek
	if bg == 1 {
		am = a + 2016
		goto P
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = em
	Fn1125(m, a+1856, a+1104)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	am = a + 1856
P:
	o = *(*float64)(unsafe.Add(b, uint32(am)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
R:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
T:
	bh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bh
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_s(aq & ao)
	en = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bh
	Fn1576(m, a+1952, a+1088, 93968, a+1072, 1333232, 1)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = er
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bi
	bj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bj
	es = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bj
	Fn1576(m, a+1952, a+1056, 88320, a+1040, 1333304, 1)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ex
	Fn2673(m, a+1952, a+1024, 90512, 1333376)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bk
	ey = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ez
	Fn2673(m, a+1952, a+1008, 90592, 1333448)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bm
	eA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eB
	Fn2673(m, a+1952, a+992, 90552, 1333520)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bp
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eC
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bq
	if bq == 1 {
		ar = a + 2096
		goto U
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eE
	Fn1125(m, a+1952, a+976)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ar = a + 1952
U:
	p = *(*float64)(unsafe.Add(b, uint32(ar)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
W:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
Y:
	aw = at & (av ^ -1)
	if aw < 1 {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	ax = t + l1
	C = aw
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(l1)
	br = int64(*(*uint8)(unsafe.Add(b, uint32(ax)+640)))
	gZ = *(*float64)(unsafe.Add(b, uint32(ax)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = gZ
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(C)
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = br
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bs
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eG
	Fn1728(m, a+2000, a+960, a+944, a+928)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if eH == 1 {
		ay = a + 2000
		goto aa
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eJ
	Fn1125(m, a+1952, a+912)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ay = a + 1952
aa:
	g0 = *(*float64)(unsafe.Add(b, uint32(ay)))
	c = base.F64_sub(float64(31), g0)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	aB = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	if aB == 72 {
		goto ad
	}
	if aB != 0 {
		goto ae
	}
	Fn2562(m, 42, 67664)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	Fn2562(m, 42, 67664)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ad = 0
		goto af
	}
	b1 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b1)), l)
	if base.F64_lt(O, float64(0)) != 0 {
		goto ag
	}
	b2 = O
ah:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
af:
	ae = ad
	goto H
ag:
	b2 = base.F64_add(O, b1)
	goto ah
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		af = 0
		goto ai
	}
	b3 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), b3)), l4)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aj
	}
	b4 = P
ak:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
ai:
	ag = af
	goto J
aj:
	b4 = base.F64_add(P, b3)
	goto ak
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ai = 0
		goto al
	}
	b5 = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), b5)), n)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto am
	}
	b6 = Q
an:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
al:
	aj = ai
	goto M
am:
	b6 = base.F64_add(Q, b5)
	goto an
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		ak = 0
		goto ao
	}
	b7 = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), b7)), l4)
	if base.F64_lt(R, float64(0)) != 0 {
		goto ap
	}
	b8 = R
aq:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
ao:
	al = ak
	goto O
ap:
	b8 = base.F64_add(R, b7)
	goto aq
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		an = 0
		goto ar
	}
	b9 = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b9)), o)
	if base.F64_lt(S, float64(0)) != 0 {
		goto as
	}
	ca = S
at:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
ar:
	ao = an
	goto R
as:
	ca = base.F64_add(S, b9)
	goto at
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		ap = 0
		goto au
	}
	cb = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), cb)), l4)
	if base.F64_lt(T, float64(0)) != 0 {
		goto av
	}
	cc = T
aw:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
au:
	aq = ap
	goto T
av:
	cc = base.F64_add(T, cb)
	goto aw
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		as = 0
		goto ax
	}
	cd = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cd)), p)
	if base.F64_lt(U, float64(0)) != 0 {
		goto ay
	}
	ce = U
az:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
ax:
	at = as
	goto W
ay:
	ce = base.F64_add(U, cd)
	goto az
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		au = 0
		goto aA
	}
	cf = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), cf)), l4)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aB
	}
	cg = V
aC:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
aA:
	av = au
	goto Y
aB:
	cg = base.F64_add(V, cf)
	goto aC
m:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	gt = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	g9 = *(*float64)(unsafe.Add(b, uint32(l5)))
	aQ = base.B2i32(gt != 1) | base.F64_ne(g9, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(aQ)
	if aQ != 1 {
		goto aD
	}
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bT
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bU
	gu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bT
	Fn149(m, a+1952, l1, a+208, a+192, a+176)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aD:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	gy = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	ha = *(*float64)(unsafe.Add(b, uint32(l7)))
	aR = base.B2i32(gy != 1) | base.F64_ne(ha, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(aR)
	if aR != 1 {
		goto aE
	}
	gz = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	hb = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.B2i32(gz == 1) & base.F64_eq(hb, float64(0)))
aE:
	L = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = L
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gA
	if 1 < uint64(L+-1) {
		goto aF
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto n
	}
b:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = N
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gG
	if 1 < uint64(N+-1) {
		goto aG
	}
	co = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto o
	}
c:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b0
	*(*int64)(unsafe.Add(b, uint32(l0))) = b0
	m.G0 = a + 4176
	return
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		az = 0
		goto aH
	}
	ch = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ch)), c)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aI
	}
	ci = W
aJ:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aH:
	aA = az
	goto ac
aI:
	ci = base.F64_add(W, ch)
	goto aJ
d:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bx
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = c
	aD = base.I32_wrap_i64(bx)
	if aD == 72 {
		goto aK
	}
	if aD != 0 {
		goto aL
	}
	Fn2562(m, 42, 67664)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bv
	bw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bw
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bw
	Fn1253(m, a+1952, a+832, a+816, a+800)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
ad:
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	u = base.I32_trunc_sat_f64_u(c)
aM:
	if 2147483646 < uint32(u) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(u)) != 0 {
		goto q
	}
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = F
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = F
	Fn2639(m, base.I32_trunc_sat_f64_u(g1), u, a+848)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = G
	goto d
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aN
	}
	aC = 0
aO:
	u = aC
	goto aM
aN:
	aC = -1
	goto aO
q:
	bt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bt
	bu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bu
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bu
	Fn1253(m, a+1952, a+896, a+880, a+864)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = eP
	goto d
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	w = *(*int32)(unsafe.Add(b, uint32(a)+2040))
	if w != 72 {
		goto aP
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto s
	}
	f = base.I32_trunc_sat_f64_u(c)
aQ:
	if 2147483646 < uint32(f) {
		goto t
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto t
	}
	g3 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	aG = base.I32_trunc_sat_f64_u(g3)
	D = t + aG
	c3 = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(c3) <= uint32(f) {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(c4) <= uint32(f) {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(D)+4))
	h = *(*int64)(unsafe.Add(b, uint32(t+c5+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = h
f:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bD
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fr
	if base.I32_wrap_i64(bD) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(aG)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bE
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fs
	Fn1554(m, a+1952, a+576, f)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fu
aS:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fw
g:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fx
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bF
	g4 = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	E = base.I32_trunc_sat_f64_u(g4)
	bG = bF & 4294967295
	if bG != 7 {
		goto aT
	}
	if E == 0 {
		goto h
	}
aT:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	if w == 72 {
		goto aU
	}
	if w != 0 {
		goto aV
	}
	Fn2562(m, 42, 67664)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bA = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bA
	bB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bB
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bB
	Fn1253(m, a+1952, a+720, a+704, a+688)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e8
	goto r
aK:
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	v = base.I32_trunc_sat_f64_u(c)
aW:
	if 2147483646 < uint32(v) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(v)) != 0 {
		goto v
	}
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = H
	I = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = H
	Fn2639(m, base.I32_trunc_sat_f64_u(g2), v, a+736)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = I
aX:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e2
	goto r
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aY
	}
	aE = 0
aZ:
	v = aE
	goto aW
aY:
	aE = -1
	goto aZ
v:
	by = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = by
	bz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bz
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bz
	Fn1253(m, a+1952, a+784, a+768, a+752)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e0
	goto aX
e:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bC
	goto f
aP:
	if w&-129 != 67 {
		goto a0
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fi
	Fn1070(m, a+1952, a+640, a+624)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fk
	goto g
s:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a1
	}
	aF = 0
a2:
	f = aF
	goto aQ
a1:
	aF = -1
	goto a2
t:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fc
	Fn1729(m, a+1952, a+608, a+592)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fe
	goto g
aR:
	if h&4398046511104 != 0 {
		aH = a + 1952
		*(*int64)(unsafe.Add(b, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
a0:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fo
	Fn1729(m, a+1952, a+672, a+656)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fq
	goto g
h:
	aP = C & int32(int64(int32(1)<<(uint(aA)%32))^int64(int32(-1)))
	if 0 < aP {
		C = aP
		goto Z
	}
	goto m
w:
	y = t + E
	z = base.I32_wrap_i64(bG)
	e = float64(0)
a3:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = e
	dd = base.B2i32(z != 72)
	if z != 72 {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	de = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(de)
a5:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if fQ != 1 {
		goto x
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if fR != 1 {
		goto x
	}
	g6 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	g7 = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.F64_lt(g6, g7) != 0 {
		goto y
	}
	goto h
aV:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bJ
	bK = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bK
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bK
	Fn1253(m, a+1952, a+496, a+480, a+464)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fL
	goto w
aU:
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	x = base.I32_trunc_sat_f64_u(c)
a6:
	if 2147483646 < uint32(x) {
		goto A
	}
	if base.F64_ne(c, base.F64_convert_i32_u(x)) != 0 {
		goto A
	}
	J = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = J
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = J
	Fn2639(m, base.I32_trunc_sat_f64_u(g5), x, a+512)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = K
a7:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fF
	goto w
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a8
	}
	aI = 0
a9:
	x = aI
	goto a6
a8:
	aI = -1
	goto a9
A:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bH
	bI = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bI
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bI
	Fn1253(m, a+1952, a+560, a+544, a+528)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fD
	goto a7
ba:
	Fn2562(m, 42, 67664)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fN
	Fn1736(m, a+1952, a+448)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fP
	goto a5
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = e
	if z != 72 {
		goto bb
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto B
	}
	g = base.I32_trunc_sat_f64_u(e)
bc:
	if 2147483646 < uint32(g) {
		goto C
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(di) <= uint32(g) {
		goto i
	}
	dj = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(dj) <= uint32(g) {
		goto i
	}
	dk = *(*int32)(unsafe.Add(b, uint32(y)+4))
	i = *(*int64)(unsafe.Add(b, uint32(t+dk+g<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto bd
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = i
j:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bM
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ge
	if base.I32_wrap_i64(bM) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(E)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bN
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gf
	Fn1554(m, a+1968, a+304, g)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
be:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gh
k:
	bO = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2008)))
	if bO != 7 {
		goto bf
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 2
	g8 = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	aL = base.I32_trunc_sat_f64_u(g8)
	if aL != 0 {
		goto bg
	}
	cj = float64(0)
bh:
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = cj
	if aL != 0 {
		goto D
	}
bi:
	e = base.F64_add(e, float64(1))
	goto a3
x:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fV
	dg = Fn2667(m, a+432, a+416)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != -1 {
		goto h
	}
	goto y
i:
	bL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bL
	goto j
bb:
	if z&-129 != 67 {
		goto bj
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f5
	Fn1070(m, a+1952, a+368, a+352)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = f7
	goto k
B:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bk
	}
	aJ = 0
bl:
	g = aJ
	goto bc
bk:
	aJ = -1
	goto bl
C:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fZ
	Fn1729(m, a+1952, a+336, a+320)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = f1
	goto k
bd:
	if i&4398046511104 != 0 {
		aK = a + 1952
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
bj:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gb
	Fn1729(m, a+1952, a+400, a+384)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gd
	goto k
D:
	bP = 4680938208547045376
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bQ
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bQ
	Fn1266(m, a+1952, a+288, a+272, 203438902)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bR
	gk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gk
	if bR == 1 {
		aM = a + 1968
		goto bm
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gm
	Fn1125(m, a+1856, a+256)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aM = a + 1856
bm:
	q = *(*float64)(unsafe.Add(b, uint32(aM)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bo:
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_s(aO & -536870913)
	bS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bS
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bS
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gq
	Fn1576(m, a+1952, a+240, 90248, a+224, 1333592, 1)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gs
	goto bi
bf:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 4607182418800017408
	if bO == 0 {
		goto ba
	}
	goto D
bg:
	cj = float64(1)
	goto bh
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aN = 0
		goto bp
	}
	ck = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ck)), q)
	if base.F64_lt(X, float64(0)) != 0 {
		goto bq
	}
	cl = X
br:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bp:
	aO = aN
	goto bo
bq:
	cl = base.F64_add(X, ck)
	goto br
n:
	gD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gE
	Fn2673(m, a+1952, a+144, 87664, 1333664)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gF
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 2
	hc = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.B2i32(bV != 1) | base.F64_ne(hc, float64(0)))
	goto b
aF:
	if L == 0 {
		goto b
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gC
	du = Fn2548(m, a+160)
	b = m.M
	if du == 0 {
		goto b
	}
	goto n
o:
	bW = 4680951952442392576
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bW
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bX
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bX
	Fn1266(m, a+1952, a+112, a+96, -1053101416)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bY
	gL = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	hd = *(*float64)(unsafe.Add(b, uint32(l7)))
	he = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if bY == 1 {
		aS = a + 1968
		goto bs
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gP
	Fn1125(m, a+1856, a+80)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aS = a + 1856
bs:
	r = *(*float64)(unsafe.Add(b, uint32(aS)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bu:
	if gM == 1 {
		j = hd
		goto bv
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gR
	Fn1125(m, a+1488, a+64)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hf = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	j = hf
bv:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bx:
	if gN == 1 {
		k = he
		goto by
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gT
	Fn1125(m, a+1472, a+48)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hg = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	k = hg
by:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bA:
	gU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gV
	Fn1125(m, a+1456, a+32)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bB
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bC:
	bZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bZ
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_s((a0|(aY^-1))&aW | aU)
	gW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bZ
	Fn1576(m, a+1952, a+16, 90448, a, 1333736, 1)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
aG:
	if N == 0 {
		goto c
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gI
	dw = Fn2548(m, a+128)
	b = m.M
	if dw == 0 {
		goto c
	}
	goto o
bt:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aT = 0
		goto bD
	}
	cq = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cq)), r)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto bE
	}
	cr = Y
bF:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
bD:
	aU = aT
	goto bu
bE:
	cr = base.F64_add(Y, cq)
	goto bF
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aV = 0
		goto bG
	}
	cs = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cs)), j)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto bH
	}
	ct = Z
bI:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ct))
bG:
	aW = aV
	goto bx
bH:
	ct = base.F64_add(Z, cs)
	goto bI
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aX = 0
		goto bJ
	}
	cu = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cu)), k)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto bK
	}
	cv = aa
bL:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
bJ:
	aY = aX
	goto bA
bK:
	cv = base.F64_add(aa, cu)
	goto bL
bB:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aZ = 0
		goto bM
	}
	cw = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cw)), s)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bN
	}
	cx = ab
bO:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
bM:
	a0 = aZ
	goto bC
bN:
	cx = base.F64_add(ab, cw)
	goto bO
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bN, a, bO, bP, bQ, bR, bS, K, L, N, k, g, bT, bU, bV, bW int32
	var bX, bY, bZ, O, l, n, b0, b1, b2, b3, b4, P, d, b5, b6, b7 int32
	var Q, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, R, S, cu, o, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, T, U, V, s, p, cG, cH, cI, q, t int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, r, cV, cW, cX int32
	var cY, cZ, c0, W, X, Y, c1, c2, c3 int32
	var c, c4, c5, c6, c7, c8, c9, da, Z, db, dc, dd, aa, de, df, ab int64
	var dg, dh, ac, ad, ae, h, af, ag, ah, ai, di, dj, dk, dl, dm, dn int64
	var do, aj, ak, al, am, dp, dq, an, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, ao, ap, dR, aq, dS, dT, dU, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, dV, dW, dX, dY, dZ, d0, aB, aC, aD, aE, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, u, d9, ea, eb, ec, ed, aF, ee, ef, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, eg, eh, ei, ej, ek, el, aO, aP, em int64
	var en, eo, ep, eq, er, es, et, aQ, aR, v, w, aS, aT, eu, ev, ew int64
	var ex, ey, ez, x, eA, eB, eC, eD, eE, y, eF, aU, eG, eH, eI, eJ int64
	var aV, aW, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aX, eW int64
	var eX, eY, eZ, e0, e1, aY, e2, e3, e4, e5, e6, e7, aZ, e8, e9, a0 int64
	var fa, fb, a1, a2, a3, a4, fc, fd, fe, ff, fg, fh, a5, a6, fi, fj int64
	var fk, fl, fm, fn, fo, fp, a7, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, a8, a9, z, A, ba, bb, fB, fC, fD, fE, bc, bd, B, C int64
	var be, bf, fF, fG, fH, fI, bg, fJ, fK, fL, fM, D, E, bh, bi, fN int64
	var fO, bj, bk, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bl, fZ, f0 int64
	var f1, f2, f3, F, G, bm, bn, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, bo, gi, bp, bq, gj, gk, br, gl, gm, gn, bs int64
	var gp, gq, gr, gs, gt, bt int64
	var i, bu, H, bv, I, gu, bw, bx, gv, gw, f, gx, gy, by, bz, bA float64
	var bB, bC, bD, bE, bF, bG, gz, gA, bH, bI, bJ, bK, gB, j, bL, J float64
	var bM float64
	_ = b0
	bN = m.G0
	a = bN - 4512
	m.G0 = a
	if 33030144 <= uint32(a+2464) {
		goto g
	}
	bO = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bO-(a+2464)) < 131073 {
		goto g
	}
	Fn946(m, a+2464)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	c4 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c5
	Fn2673(m, a+2448, a+1856, 97136, 1323368)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c7
	Fn2673(m, a+2432, a+1840, 98144, 1323440)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if c8 == 1 {
		K = a + 2432
		goto x
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = da
	Fn1125(m, a+2208, a+1824)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	K = a + 2208
x:
	i = *(*float64)(unsafe.Add(b, uint32(K)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
z:
	if N&4 != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	I = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = I
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	g = k + l1
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[2]))))
	gu = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = Z
	db = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dd
	Fn1726(m, a+2416, a+1808, a+1792)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if 1 < uint64(aa+-1) {
		goto B
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto h
	}
i:
	ad = 4678156993884585984
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ae
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = h
	af = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = h
	Fn1110(m, a+2208, a+1728, a+1712, a+1696)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = I
	ai = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[2]))))
	gv = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ai
	di = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ag
	Fn1733(m, a+2208, a+1680, a+1664, a+1648)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = do
	Fn2673(m, a+2384, a+1632, 94048, 1323512)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aj = 4682113036721324032
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = am
	dp = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	dq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dp
	Fn1728(m, a+2352, a+1616, a+1600, a+1584)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 0
	gw = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	O = base.I32_trunc_sat_f64_u(gw)
	l = k + O
	n = *(*int32)(unsafe.Add(b, uint32(a)+2360))
	b0 = base.B2i32(n != 72)
	f = float64(0)
C:
	an = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = an
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = an
	if n != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	b1 = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(b1)
E:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if dw != 1 {
		goto F
	}
	gx = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.F64_lt(f, gx) != 0 {
		goto j
	}
G:
	u = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = u
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d9
	if 1 < uint64(u+-1) {
		goto H
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto k
	}
b:
	es = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = et
	Fn2673(m, a+2400, a+1328, 91880, 1323872)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aQ
	Fn2673(m, a+2208, a+1312, 95808, 1323944)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = w
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aS
	aT = 4681465974128377856
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = v
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ev
	Fn1728(m, a+2304, a+1296, a+1280, a+1264)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ez
	Fn1726(m, a+2208, a+1248, a+1232)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = x
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eA
	if 1 < uint64(x+-1) {
		goto I
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto c
	}
l:
	y = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = y
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = eF
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if y != 1 {
		goto J
	}
	o = base.B2i32(aU == 1) & base.F64_eq(bF, bG)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_s(o)
	if o == 0 {
		goto n
	}
	aV = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aV
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aW
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aV
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eN
	Fn1733(m, a+2208, a+1168, a+1152, a+1136)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
n:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eT
	Fn1733(m, a+2208, a+1120, a+1104, a+1088)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eV
	Fn2673(m, a+2208, a+1072, 69024, 1324016)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aX
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eW
	if base.I32_wrap_i64(aX) != 1 {
		goto K
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eY
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	gz = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_add(gz, float64(1))
	e1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e1
	aY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aY
	if base.I32_wrap_i64(aY) == 0 {
		goto M
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e5
	Fn1576(m, a+2208, a+1040, 69024, a+1024, 1324088, 1)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = I
	aZ = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aZ
	gA = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gA
	if aZ != 6 {
		goto N
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = e9
	Fn1552(m, a+1968, a+944)
	b = m.M
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if 1 < uint64(a0+-1) {
		goto O
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	U = 72
	V = int32(*(*uint16)(unsafe.Add(b, uint32(T<<1)+uint32(_consts[7]))))
	s = T * 12
	p = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[8])))
	cG = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[9])))
	if uint32(cG) <= uint32(p) {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[8]))) = p + V
	cH = *(*int32)(unsafe.Add(b, _consts[10]))
	*(*uint8)(unsafe.Add(b, uint32(cH+int32(uint32(p)>>4)))) = uint8(U)
	q = p
Q:
	t = k + q
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = q + 16
	*(*int32)(unsafe.Add(b, uint32(t))) = 0
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a7
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(q)
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ft = *(*int64)(unsafe.Add(b, uint32(l3)))
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fs
	Fn1265(m, a+2208, a+848, a+832, a+816)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fw
R:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fy
S:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fA
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = a9
	Fn2673(m, a+2208, a+800, 81992, 1324232)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = A
	ba = 4681439036093497344
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = z
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fE
	Fn1735(m, a+2208, a+784, a+768, a+752, a+736)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bd
	Fn2673(m, a+2208, a+720, 81992, 1324304)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = C
	be = 4679417034210017280
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = be
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = B
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fI
	Fn1735(m, a+2208, a+704, a+688, a+672, a+656)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if 1 < uint64(bg+-1) {
		goto T
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto q
	}
r:
	fX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fY
	Fn2673(m, a+2208, a+512, 71464, 1324592)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bl
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fZ
	if bl != 1 {
		r = l4
		goto s
	}
	gB = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.F64_ne(gB, float64(9)) != 0 {
		r = l4
		goto s
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f1
	Fn2673(m, a+2208, a+496, 88144, 1324664)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = f3
	r = a + 2288
s:
	F = *(*int64)(unsafe.Add(b, uint32(r)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = F
	G = *(*int64)(unsafe.Add(b, uint32(r)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	Fn2673(m, a+2208, a+480, 97152, 1324736)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bm
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f5
	Fn2673(m, a+2240, a+464, 93184, 1324808)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gd
	Fn1735(m, a+2208, a+448, a+432, a+416, a+400)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gf
U:
	gg = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gh
	Fn2673(m, a+2208, a+384, 97136, 1324880)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bo
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gi
	if base.I32_wrap_i64(bo) == 0 {
		goto V
	}
	bp = 4681480817535352832
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bq
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bq
	Fn1266(m, a+2208, a+368, a+352, 775144822)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = br
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = gl
	if br == 1 {
		W = a + 2224
		goto W
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gn
	Fn1125(m, a+1872, a+336)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	W = a + 1872
W:
	j = *(*float64)(unsafe.Add(b, uint32(W)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
Y:
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_s(Y | 4)
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bs
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bs
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gr
	Fn1576(m, a+2208, a+320, 98144, a+304, 1324952, 1)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
A:
	c2 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if c2 == 0 {
		goto Z
	}
	gs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gt
aa:
	m.G0 = a + 4512
	return
a:
	return
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		L = 0
		goto ab
	}
	bu = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bu)), i)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ac
	}
	bv = H
ad:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bv))
ab:
	N = L
	goto z
ac:
	bv = base.F64_add(H, bu)
	goto ad
V:
	Fn2562(m, 42, 67664)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ab
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dh
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ab
	Fn1726(m, a+2368, a+1760, a+1744)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
B:
	if aa == 0 {
		goto i
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = df
	bU = Fn2548(m, a+1776)
	b = m.M
	if bU == 0 {
		goto i
	}
	goto h
D:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dt
	Fn1736(m, a+2208, a+1568)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dv
	goto E
j:
	if n != 72 {
		goto ae
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	d = base.I32_trunc_sat_f64_u(f)
af:
	if 2147483646 < uint32(d) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(d)) != 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(b5) <= uint32(d) {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(b6) <= uint32(d) {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	e = *(*int64)(unsafe.Add(b, uint32(k+b7+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = e
e:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ap
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dR
	if base.I32_wrap_i64(ap) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(O)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aq
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dS
	Fn1554(m, a+2288, a+192, d)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ah:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dU
f:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ar
	Fn2673(m, a+2208, a+176, 94168, 1323584)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = at
	cd = Fn2654(m, a+160, 97104, 4)
	b = m.M
	if cd != 0 {
		goto ai
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = av
	Fn2673(m, a+2272, a+144, 95808, 1323656)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ax = 4679686964314636288
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = az
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dW
	Fn1728(m, a+2096, a+128, a+112, a+96)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dY
	cg = Fn2654(m, a+80, 107392, 7)
	b = m.M
	if cg != 0 {
		goto aj
	}
ai:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d0
	Fn2673(m, a+2208, a+64, 98072, 1323728)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aB
	Fn2673(m, a+2208, a+48, 71760, 1323800)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aE
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aD
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d4
	Fn1733(m, a+2208, a+32, a+16, a)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d6
aj:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d8
	gy = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	by = base.F64_add(gy, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = by
	f = by
	goto C
F:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dA
	b3 = Fn2667(m, a+1552, a+1536)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != -1 {
		goto G
	}
	goto j
d:
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ao
	goto e
ae:
	if n&-129 != 67 {
		goto ak
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dI
	Fn1070(m, a+2208, a+256, a+240)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dK
	goto f
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto al
	}
	P = 0
am:
	d = P
	goto af
al:
	P = -1
	goto am
u:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dE
	Fn1729(m, a+2336, a+224, a+208)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto f
ag:
	if e&4398046511104 != 0 {
		Q = a + 2208
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
ak:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dO
	Fn1729(m, a+2208, a+288, a+272)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dQ
	goto f
k:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ed
	Fn1552(m, a+2064, a+1504)
	b = m.M
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(aF+-1) {
		goto an
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto v
	}
w:
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aO
	aP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aP
	em = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aP
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ep
	Fn1438(m, a+2208, a+1376, a+1360, a+1344)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = er
	goto b
H:
	if u == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eb
	ck = Fn2548(m, a+1520)
	b = m.M
	if ck == 0 {
		goto b
	}
	goto k
v:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aH
	aI = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aJ
	Fn1266(m, a+2208, a+1472, a+1456, 1512546099)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aL
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aM
	aN = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aK
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ej
	Fn1735(m, a+2208, a+1440, a+1424, a+1408, a+1392)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = el
	goto b
an:
	if aF == 0 {
		goto w
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ef
	cl = Fn2548(m, a+1488)
	b = m.M
	if cl == 0 {
		goto w
	}
	goto v
c:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eE
	goto l
I:
	if x == 0 {
		goto c
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eC
	ct = Fn2548(m, a+1216)
	b = m.M
	if ct != 0 {
		goto l
	}
	goto c
J:
	R = base.I32_wrap_i64(aU)
	S = base.I32_wrap_i64(y)
	if S&-129 != 67 {
		goto ao
	}
	if R&-129 == 67 {
		eG = *(*int64)(unsafe.Add(b, uint32(a)+2408))
		*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eG
		eH = *(*int64)(unsafe.Add(b, uint32(a)+2400))
		*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eH
		eI = *(*int64)(unsafe.Add(b, uint32(a)+2368))
		*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eI
		eJ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
		*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eJ
		cu = Fn2655(m, a+1200, a+1184)
		b = m.M
		o = cu
		goto m
	}
ao:
	if S != R {
		*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
		goto n
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(bF) == base.I32_trunc_sat_f64_u(bG))
	goto m
K:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = e0
	Fn1113(m, a+2208, a+1056)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto L
M:
	Fn2562(m, 42, 67664)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a5
	Fn2673(m, a+2224, a+1008, 69440, 1479536)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fn
	Fn1728(m, a+2208, a+992, a+976, a+960)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fp
	goto S
o:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a1
	Fn2673(m, a+2256, a+912, 69440, 1324160)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a3
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ff
	Fn1728(m, a+2208, a+896, a+880, a+864)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fh
	goto R
O:
	if a0 == 0 {
		goto p
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fb
	cA = Fn2548(m, a+928)
	b = m.M
	if cA == 0 {
		goto p
	}
	goto o
P:
	cI = Fn2564(m, V, U)
	b = m.M
	q = cI
	goto Q
q:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fM
	Fn2673(m, a+2208, a+624, 91632, 1324376)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	Fn2673(m, a+2208, a+608, 97152, 1324448)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bh
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fO
	Fn2673(m, a+2208, a+592, 96888, 1324520)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bk
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bk
	Fn1735(m, a+2208, a+576, a+560, a+544, a+528)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fW
	goto U
T:
	if bg == 0 {
		goto r
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fK
	cO = Fn2548(m, a+640)
	b = m.M
	if cO == 0 {
		goto r
	}
	goto q
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		X = 0
		goto ap
	}
	bL = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bL)), j)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aq
	}
	bM = J
ar:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bM))
ap:
	Y = X
	goto Y
aq:
	bM = base.F64_add(J, bL)
	goto ar
Z:
	bt = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(b, uint32(l0))) = bt
	goto aa
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dg, b, dh, di, dj, ab, q, dk, dl, O, r, dm, d, aG, aH, dn int32
	var ac, P, s, do, e, aI, aJ, dp, ad, Q, t, dq, f, aK, aL, dr int32
	var ae, R, u, ds, g, aM, aN, dt, af, S, v, du, h, aO, aP, dv int32
	var ag, T, w, dw, i, aQ, aR, dx, ah, dy, aS, dz, dA, dB, dC, dD int32
	var dE, dF, j, dG, dH, dI, dJ, dK, dL, dM, aT, dN, aU, aV, dO, dP int32
	var dQ, dR, aW, dS, aX, aY, dT, dU, dV, dW, dX, dY, dZ, d0, d1, U int32
	var x, d2, k, aZ, a0, d3, ai, d4, d5, d6, a1, a2, a3, d7, d8, d9 int32
	var V, y, ea, l, a4, a5, eb, aj, ec, W, z, ed, n, a6, a7, ee int32
	var ak, ef, eg, eh, ei, a8, a9, ba, ej, ek, el, em, en, eo, bb, bc int32
	var bd, ep, be, bf, bg, eq, er, es, X, A, et, o, bh, bi, eu, al int32
	var ev, ew, ex, ey, ez, bj, bk, bl, eA, eB, eC, eD, eE, bm, bn, bo int32
	var bp, eF, eG, bq, br, bs, eH, bt, bu, bv, eI, eJ, eK, bw, bx, by int32
	var eL, bz, bA, bB, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, bC int32
	var bD, bE, eX, eY, Y, B, eZ, p, bF, bG, e0, Z, e1, e2, e3, e4 int32
	var e5, bH, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var c, ff, fg, bI, an, fh, fi, bJ, bK, fj, fk, fl, fm, fn, ao, fo int64
	var fp, bL, bM, fq, fr, fs, ft, fu, ap, fv, fw, bN, bO, fx, fy, fz int64
	var fA, fB, aq, fC, fD, bP, bQ, fE, fF, fG, fH, fI, ar, fJ, fK, bR int64
	var bS, fL, fM, fN, fO, fP, as, fQ, fR, bT, bU, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, bV, bW, gW, gX int64
	var bX, gY, gZ, g0, g1, g2, bY, bZ, g3, g4, g5, g6, g7, b0, g8, g9 int64
	var ha, hb, hc, hd, he, b1, b2, b3, b4, b5, hf, hg, hh, hi, hj, hk int64
	var hl, b6, b7, b8, b9, ca, hm, hn, ho, hp, hq, hr, hs, cb, cc, ht int64
	var hu, hv, hw, hx, cd, hy, hz, hA, ce, cf, hB, hC, hD, hE, hF, hG int64
	var hH, hI, cg, ch, hJ, hK, ci, hL, hM, hN, hO, hP, hQ, hR, hS, hT int64
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cj int64
	var ck, h9, ia, cl, ib, ic, id, ie, ig, ih, ii, cm, cn, ij, ik, il int64
	var im, co, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, cp, iZ, cq, cr, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, cs, jg, jh, ji int64
	var jj, jk, jl, jm, jn, ct, cu, jo, jp, jq, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, cv, cw, jI, jJ, jK int64
	var jL, jM, cx, jN, jO, jP, jQ, jR, jS, jT, at, au, cy, cz, cA, jU int64
	var jV, jW, jX, jY, cB, cC, jZ, j0, j1, j2, cD, cE, j3, j4, j5, j6 int64
	var cF, cG, j7, j8, j9, ka, cH, kb, cI, cJ, kc, kd, cK, ke, kf, kg int64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int64
	var aa, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK float64
	var kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, C float64
	var cL, av, cM, k0, k1, k2, k3, k4, k5, k6, k7, D, cN, aw, cO, cP float64
	var cQ, E, cR, ax, cS, F, cT, ay, cU, k8, k9, la, lb, G, cV, az float64
	var cW, H, cX, aA, cY, I, cZ, aB, c0, J, c1, aC, c2, am, c3, K float64
	var c4, aD, c5, L, c6, aE, c7, c8, c9, da, N, db, aF, dc, lc, ld float64
	var le, lf, dd, lg, de, df float64
	_, _ = dk, dl
	dg = m.G0
	b = dg - 6704
	m.G0 = b
	if 33030144 <= uint32(b+2608) {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dh-(b+2608)) < 131073 {
		goto t
	}
	Fn946(m, b+2608)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fg
	Fn2673(m, b+2592, b+2064, 87664, 1406672)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if bI != 1 {
		goto B
	}
	if base.F64_eq(aa, float64(3)) != 0 {
		goto u
	}
	if base.F64_eq(aa, float64(27)) != 0 {
		goto d
	}
	if base.F64_eq(aa, float64(5)) != 0 {
		goto d
	}
	if base.F64_ne(aa, float64(4)) != 0 {
		goto e
	}
C:
	kg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kj
	Fn2673(m, b+2560, b+256, 87736, 1407896)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kl
	Fn2673(m, b+2544, b+240, 71480, 1407968)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kp
	Fn113(m, b+4656, l1, b+224, b+208)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
b:
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kv
	Fn142(m, l0, l1, b+32, b+16, b)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
c:
	m.G0 = b + 6704
	return
a:
	return
D:
	Fn2562(m, 42, 67664)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2562(m, 42, 67664)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jT
	Fn2673(m, b+4656, b+720, 87816, 1422872)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = au
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cy
	cz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	Y = b + 704
	B = b + 688
	eZ = m.G0
	p = eZ - 32
	m.G0 = p
	cA = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if cA != 1 {
		goto F
	}
	jU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	lc = *(*float64)(unsafe.Add(a, uint32(Y)))
	ld = *(*float64)(unsafe.Add(a, uint32(B)))
	Z = base.B2i32(jU == 1) & base.F64_eq(lc, ld)
f:
	m.G0 = p + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if Z != 0 {
		goto G
	}
	dd = float64(1)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = dd
	if Z != 0 {
		goto I
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if e1 == 0 {
		goto D
	}
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cB
	cC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cC
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cC
	Fn1576(m, b+4656, b+672, 109616, b+656, 1422944, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = j2
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cD
	cE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cE
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j4
	Fn1576(m, b+4656, b+640, 109632, b+624, 1423016, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = j6
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cF
	cG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j8
	Fn1576(m, b+2528, b+608, 88856, b+592, 1423088, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ka
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(l1)
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = e5 + l1
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+2672)))
	lg = *(*float64)(unsafe.Add(a, uint32(bH)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cH
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kb
	Fn2673(m, b+4656, b+576, 69896, 1423160)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cJ
	kc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	Fn412(m, b+4656, l1, b+560, b+544)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(cK+-1) {
		goto J
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	if co == 0 {
		goto E
	}
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cv
	cw = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cw
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	Fn1266(m, b+2464, b+800, b+784, -1554927784)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if jK == 1 {
		bC = b + 2464
		goto K
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jM
	Fn1125(m, b+2224, b+768)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bC = b + 2224
K:
	N = *(*float64)(unsafe.Add(a, uint32(bC)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
M:
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(bE | 128)
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	Fn1576(m, b+4656, b+752, 32888, b+736, 1422800, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jR
	goto v
N:
	Fn2562(m, 42, 67664)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2562(m, 42, 67664)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2562(m, 42, 67664)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eO == 0 {
		goto N
	}
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ct
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cu
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jo
	Fn1576(m, b+4656, b+480, 87920, b+464, 1423232, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jz
	Fn2673(m, b+2512, b+448, 87784, 1425392)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l4)))
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jF
	Fn143(m, l0, l1, b+432, b+416, b+400, b+384)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto c
R:
	co = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if co != 9 {
		goto S
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = io
	Fn1082(m, b+4656, b+1152)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iq
T:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if iv == 1 {
		bj = b + 2576
		goto U
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ix
	Fn1125(m, b+4656, b+1136)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bj = b + 4656
U:
	G = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
W:
	if bl&128 == 0 {
		goto X
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iD
	Fn417(m, l0, l1, b+1120, b+1104, b+1088)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto c
Y:
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = he
	Fn2673(m, b+2576, b+1712, 87816, 1408472)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b1
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b3
	V = b + 1696
	y = b + 1680
	ea = m.G0
	l = ea - 32
	m.G0 = l
	b5 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if b5 != 1 {
		goto Z
	}
	hf = *(*int64)(unsafe.Add(a, uint32(y)+8))
	k0 = *(*float64)(unsafe.Add(a, uint32(V)))
	k1 = *(*float64)(unsafe.Add(a, uint32(y)))
	aj = base.B2i32(hf == 1) & base.F64_eq(k0, k1)
i:
	m.G0 = l + 32
	if aj != 0 {
		goto aa
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hl
	Fn2673(m, b+4656, b+1648, 93936, 1408544)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b7
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b8
	b9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b6
	W = b + 1632
	z = b + 1616
	ed = m.G0
	n = ed - 32
	m.G0 = n
	ca = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ca != 1 {
		goto ab
	}
	hm = *(*int64)(unsafe.Add(a, uint32(z)+8))
	k4 = *(*float64)(unsafe.Add(a, uint32(W)))
	k5 = *(*float64)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(hm == 1) & base.F64_eq(k4, k5)
j:
	m.G0 = n + 32
	if ak != 0 {
		goto ac
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hs
	Fn129(m, b+4656, l1, b+1296)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg == 0 {
		goto O
	}
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cb
	cc = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cc
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	Fn1266(m, b+2464, b+1280, b+1264, -1554927784)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if hv == 1 {
		a8 = b + 2464
		goto ad
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hx
	Fn1125(m, b+4656, b+1248)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	a8 = b + 4656
ad:
	D = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
af:
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_s(ba | 128)
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	Fn1576(m, b+2560, b+1232, 32888, b+1216, 1408904, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ag:
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gV
	Fn2673(m, b+2576, b+1888, 87816, 1408256)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bV
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gX
	U = b + 1872
	x = b + 1856
	d2 = m.G0
	k = d2 - 32
	m.G0 = k
	bX = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if bX != 1 {
		goto ah
	}
	gY = *(*int64)(unsafe.Add(a, uint32(x)+8))
	kW = *(*float64)(unsafe.Add(a, uint32(U)))
	kX = *(*float64)(unsafe.Add(a, uint32(x)))
	ai = base.B2i32(gY == 1) & base.F64_eq(kW, kX)
k:
	m.G0 = k + 32
	if ai != 0 {
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d4 == 0 {
		goto P
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bY
	bZ = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bZ
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bY
	Fn1266(m, b+2464, b+1840, b+1824, -1554927784)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if g5 == 1 {
		a1 = b + 2464
		goto ai
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g7
	Fn1125(m, b+4656, b+1808)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	a1 = b + 4656
ai:
	C = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
ak:
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_s(a3 | 128)
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b0
	Fn1576(m, b+2560, b+1792, 32888, b+1776, 1408328, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hc
	Fn130(m, b+4656, l1, b+1760)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
al:
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gH
	Fn2673(m, b+2560, b+2016, 68552, 1408040)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gL
	Fn2673(m, b+2528, b+2000, 87856, 1408112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gN
	Fn2673(m, b+2512, b+1984, 4392, 1408184)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gT
	Fn408(m, b+4656, l1, b+1968, b+1952, b+1936)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
d:
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gD
	Fn114(m, b+4656, l1, b+192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
u:
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gd
	Fn2673(m, b+2560, b+176, 87736, 1407104)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	Fn2673(m, b+2544, b+160, 71480, 1407176)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gj
	Fn113(m, b+4656, l1, b+144, b+128)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(l1)
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gl
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	j = dF + l1
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2416)))
	kV = *(*float64)(unsafe.Add(a, uint32(j)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gp
	Fn2673(m, b+2528, b+112, 87816, 1407392)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	Fn2673(m, b+2512, b+96, 69448, 1407464)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gx
	Fn408(m, b+4656, l1, b+80, b+64, b+48)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if 33030144 <= uint32(b+4656) {
		goto w
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dJ-(b+4656)) < 131073 {
		goto w
	}
	Fn946(m, b+4656)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
w:
	dL = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+2016)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(j)+2008)) = 0
	dM = 0
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT == dM {
		goto x
	}
	if uint32(l1) < uint32(aT) {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = int32(uint32(l1) >> 5)
	aV = dN + aU&134217472 + aU&224
	gy = *(*int64)(unsafe.Add(a, uint32(aV)))
	gz = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	if gy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gz^-1) == 0 {
		goto x
	}
am:
	dO = *(*int32)(unsafe.Add(a, _consts[15]))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(l1)>>9)))) = uint8(dP)
x:
	dQ = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+2064)) = uint8(dQ)
	*(*int64)(unsafe.Add(a, uint32(j)+2056)) = 0
	dR = 0
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	if aW == dR {
		goto y
	}
	if uint32(l1) < uint32(aW) {
		goto an
	}
	dS = *(*int32)(unsafe.Add(a, _consts[14]))
	aX = int32(uint32(l1) >> 5)
	aY = dS + aX&134217472 + aX&224
	gA = *(*int64)(unsafe.Add(a, uint32(aY)))
	gB = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if gA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gB^-1) == 0 {
		goto y
	}
an:
	dT = *(*int32)(unsafe.Add(a, _consts[15]))
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(l1)>>9)))) = uint8(dU)
y:
	dV = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+2048)) = uint8(dV)
	*(*int64)(unsafe.Add(a, uint32(j)+2040)) = 0
	goto b
e:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = an
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fi
	bJ = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = an
	O = b + 2048
	r = b + 2032
	dm = m.G0
	d = dm - 32
	m.G0 = d
	bK = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if bK != an {
		goto ao
	}
	fj = *(*int64)(unsafe.Add(a, uint32(r)+8))
	kw = *(*float64)(unsafe.Add(a, uint32(O)))
	kx = *(*float64)(unsafe.Add(a, uint32(r)))
	ac = base.B2i32(fj == 1) & base.F64_eq(kw, kx)
l:
	m.G0 = d + 32
	if ac != 0 {
		goto al
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ao
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fp
	bL = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ao
	P = b + 1920
	s = b + 1904
	do = m.G0
	e = do - 32
	m.G0 = e
	bM = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if bM != ao {
		goto ap
	}
	fq = *(*int64)(unsafe.Add(a, uint32(s)+8))
	kA = *(*float64)(unsafe.Add(a, uint32(P)))
	kB = *(*float64)(unsafe.Add(a, uint32(s)))
	ad = base.B2i32(fq == 1) & base.F64_eq(kA, kB)
m:
	m.G0 = e + 32
	if ad != 0 {
		goto ag
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ap
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fw
	bN = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ap
	Q = b + 1744
	t = b + 1728
	dq = m.G0
	f = dq - 32
	m.G0 = f
	bO = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if bO != ap {
		goto aq
	}
	fx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	kE = *(*float64)(unsafe.Add(a, uint32(Q)))
	kF = *(*float64)(unsafe.Add(a, uint32(t)))
	ae = base.B2i32(fx == 1) & base.F64_eq(kE, kF)
n:
	m.G0 = f + 32
	if ae != 0 {
		goto Y
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aq
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fD
	bP = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aq
	R = b + 1200
	u = b + 1184
	ds = m.G0
	g = ds - 32
	m.G0 = g
	bQ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bQ != aq {
		goto ar
	}
	fE = *(*int64)(unsafe.Add(a, uint32(u)+8))
	kI = *(*float64)(unsafe.Add(a, uint32(R)))
	kJ = *(*float64)(unsafe.Add(a, uint32(u)))
	af = base.B2i32(fE == 1) & base.F64_eq(kI, kJ)
o:
	m.G0 = g + 32
	if af != 0 {
		goto R
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ar
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fK
	bR = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	S = b + 512
	v = b + 496
	du = m.G0
	h = du - 32
	m.G0 = h
	bS = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if bS != ar {
		goto as
	}
	fL = *(*int64)(unsafe.Add(a, uint32(v)+8))
	kM = *(*float64)(unsafe.Add(a, uint32(S)))
	kN = *(*float64)(unsafe.Add(a, uint32(v)))
	ag = base.B2i32(fL == 1) & base.F64_eq(kM, kN)
p:
	m.G0 = h + 32
	if ag != 0 {
		goto Q
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = as
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fR
	bT = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	T = b + 368
	w = b + 352
	dw = m.G0
	i = dw - 32
	m.G0 = i
	bU = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bU != as {
		goto at
	}
	fS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	kQ = *(*float64)(unsafe.Add(a, uint32(T)))
	kR = *(*float64)(unsafe.Add(a, uint32(w)))
	ah = base.B2i32(fS == 1) & base.F64_eq(kQ, kR)
q:
	m.G0 = i + 32
	if ah == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fY
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(l1)
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = dy + l1
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+2416)))
	kU = *(*float64)(unsafe.Add(a, uint32(aS)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f1
	Fn2673(m, b+2528, b+336, 87816, 1425464)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f3
	Fn2673(m, b+2512, b+320, 69448, 1425536)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f9
	Fn408(m, b+4656, l1, b+304, b+288, b+272)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
B:
	ab = base.I32_trunc_sat_f64_u(aa)
	q = base.I32_wrap_i64(bI)
	dk = base.B2i32(q != 1)
	if q != 1 {
		goto au
	}
	if ab == 3 {
		goto u
	}
au:
	if q != 1 {
		goto av
	}
	if ab == 27 {
		goto d
	}
av:
	dl = base.B2i32(q != 1)
	if q != 1 {
		goto aw
	}
	if ab == 5 {
		goto d
	}
aw:
	if q != 1 {
		goto e
	}
	if ab == 4 {
		goto C
	}
	goto e
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = base.I32_wrap_i64(bK)
	if aH&-129 != 67 {
		goto ax
	}
	if aG&-129 == 67 {
		fk = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = fk
		fl = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = fl
		fm = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(d))) = fm
		fn = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = fn
		dn = Fn2655(m, d+16, d)
		a = m.M
		ac = dn
		goto l
	}
ax:
	if aH != aG {
		ac = 0
		goto l
	}
	ky = *(*float64)(unsafe.Add(a, uint32(O)))
	kz = *(*float64)(unsafe.Add(a, uint32(r)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(ky) == base.I32_trunc_sat_f64_u(kz))
	goto l
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aJ = base.I32_wrap_i64(bM)
	if aJ&-129 != 67 {
		goto ay
	}
	if aI&-129 == 67 {
		fr = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ft
		fu = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = fu
		dp = Fn2655(m, e+16, e)
		a = m.M
		ad = dp
		goto m
	}
ay:
	if aJ != aI {
		ad = 0
		goto m
	}
	kC = *(*float64)(unsafe.Add(a, uint32(P)))
	kD = *(*float64)(unsafe.Add(a, uint32(s)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(kC) == base.I32_trunc_sat_f64_u(kD))
	goto m
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = base.I32_wrap_i64(bO)
	if aL&-129 != 67 {
		goto az
	}
	if aK&-129 == 67 {
		fy = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = fz
		fA = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(f))) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = fB
		dr = Fn2655(m, f+16, f)
		a = m.M
		ae = dr
		goto n
	}
az:
	if aL != aK {
		ae = 0
		goto n
	}
	kG = *(*float64)(unsafe.Add(a, uint32(Q)))
	kH = *(*float64)(unsafe.Add(a, uint32(t)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(kG) == base.I32_trunc_sat_f64_u(kH))
	goto n
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aN = base.I32_wrap_i64(bQ)
	if aN&-129 != 67 {
		goto aA
	}
	if aM&-129 == 67 {
		fF = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = fF
		fG = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = fG
		fH = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g))) = fH
		fI = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = fI
		dt = Fn2655(m, g+16, g)
		a = m.M
		af = dt
		goto o
	}
aA:
	if aN != aM {
		af = 0
		goto o
	}
	kK = *(*float64)(unsafe.Add(a, uint32(R)))
	kL = *(*float64)(unsafe.Add(a, uint32(u)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(kK) == base.I32_trunc_sat_f64_u(kL))
	goto o
as:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aP = base.I32_wrap_i64(bS)
	if aP&-129 != 67 {
		goto aB
	}
	if aO&-129 == 67 {
		fM = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = fP
		dv = Fn2655(m, h+16, h)
		a = m.M
		ag = dv
		goto p
	}
aB:
	if aP != aO {
		ag = 0
		goto p
	}
	kO = *(*float64)(unsafe.Add(a, uint32(S)))
	kP = *(*float64)(unsafe.Add(a, uint32(v)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(kO) == base.I32_trunc_sat_f64_u(kP))
	goto p
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = base.I32_wrap_i64(bU)
	if aR&-129 != 67 {
		goto aC
	}
	if aQ&-129 == 67 {
		fT = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = fU
		fV = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(i))) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = fW
		dx = Fn2655(m, i+16, i)
		a = m.M
		ah = dx
		goto q
	}
aC:
	if aR != aQ {
		ah = 0
		goto q
	}
	kS = *(*float64)(unsafe.Add(a, uint32(T)))
	kT = *(*float64)(unsafe.Add(a, uint32(w)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(kS) == base.I32_trunc_sat_f64_u(kT))
	goto q
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = base.I32_wrap_i64(bX)
	if a0&-129 != 67 {
		goto aD
	}
	if aZ&-129 == 67 {
		gZ = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = gZ
		g0 = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = g0
		g1 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(k))) = g1
		g2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = g2
		d3 = Fn2655(m, k+16, k)
		a = m.M
		ai = d3
		goto k
	}
aD:
	if a0 != aZ {
		ai = 0
		goto k
	}
	kY = *(*float64)(unsafe.Add(a, uint32(U)))
	kZ = *(*float64)(unsafe.Add(a, uint32(x)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(kY) == base.I32_trunc_sat_f64_u(kZ))
	goto k
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		a2 = 0
		goto aE
	}
	cL = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), cL)), C)
	if base.F64_lt(av, float64(0)) != 0 {
		goto aF
	}
	cM = av
aG:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
aE:
	a3 = a2
	goto ak
aF:
	cM = base.F64_add(av, cL)
	goto aG
aa:
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = im
	Fn129(m, b+4656, l1, b+1664)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto b
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a5 = base.I32_wrap_i64(b5)
	if a5&-129 != 67 {
		goto aH
	}
	if a4&-129 == 67 {
		hg = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = hh
		hi = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l))) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = hj
		eb = Fn2655(m, l+16, l)
		a = m.M
		aj = eb
		goto i
	}
aH:
	if a5 != a4 {
		aj = 0
		goto i
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(V)))
	k3 = *(*float64)(unsafe.Add(a, uint32(y)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(k2) == base.I32_trunc_sat_f64_u(k3))
	goto i
ac:
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ce
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cf
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cf
	Fn117(m, b+2496, l1, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hI
	Fn2673(m, b+4656, b+1536, 87720, 1408976)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cg
	Fn2673(m, b+2560, b+1520, 87904, 1409048)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hK
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(ci+-1) {
		goto aI
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto r
	}
z:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hY
	Fn44(m, l0, l1, b+1456, b+1440, b+1424)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto c
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a7 = base.I32_wrap_i64(ca)
	if a7&-129 != 67 {
		goto aJ
	}
	if a6&-129 == 67 {
		hn = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = ho
		hp = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(n))) = hp
		hq = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = hq
		ee = Fn2655(m, n+16, n)
		a = m.M
		ak = ee
		goto j
	}
aJ:
	if a7 != a6 {
		ak = 0
		goto j
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(W)))
	k7 = *(*float64)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(k6) == base.I32_trunc_sat_f64_u(k7))
	goto j
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		a9 = 0
		goto aK
	}
	cN = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), cN)), D)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto aL
	}
	cO = aw
aM:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
aK:
	ba = a9
	goto af
aL:
	cO = base.F64_add(aw, cN)
	goto aM
aN:
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h0
	Fn129(m, b+4656, l1, b+1408)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h6
	Fn142(m, b+4656, l1, b+1392, b+1376, b+1360)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = h8
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cj
	ck = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cj
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ia
	X = b + 1344
	A = b + 1328
	et = m.G0
	o = et - 32
	m.G0 = o
	cl = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if cl != 1 {
		goto aO
	}
	ib = *(*int64)(unsafe.Add(a, uint32(A)+8))
	k8 = *(*float64)(unsafe.Add(a, uint32(X)))
	k9 = *(*float64)(unsafe.Add(a, uint32(A)))
	al = base.B2i32(ib == 1) & base.F64_eq(k8, k9)
s:
	m.G0 = o + 32
	if al != 0 {
		goto aP
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ii
	Fn2673(m, b+4656, b+1312, 87688, 1417904)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cm
aQ:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	goto c
r:
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if hN == 1 {
		bb = l4
		goto aR
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hP
	Fn1125(m, b+4656, b+1488)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bb = b + 4656
aR:
	E = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
aT:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if hQ == 1 {
		be = b + 2480
		goto aU
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hS
	Fn1125(m, b+2224, b+1472)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	be = b + 2224
aU:
	F = *(*float64)(unsafe.Add(a, uint32(be)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
aW:
	if bg&bd == 0 {
		goto aN
	}
	goto z
aI:
	if ci == 0 {
		goto r
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hM
	en = Fn2548(m, b+1504)
	a = m.M
	if en != 0 {
		goto z
	}
	goto r
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		bc = 0
		goto aX
	}
	cR = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), cR)), E)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto aY
	}
	cS = ax
aZ:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cS))
aX:
	bd = bc
	goto aT
aY:
	cS = base.F64_add(ax, cR)
	goto aZ
aV:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bf = 0
		goto a0
	}
	cT = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), cT)), F)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto a1
	}
	cU = ay
a2:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
a0:
	bg = bf
	goto aW
a1:
	cU = base.F64_add(ay, cT)
	goto a2
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	goto aQ
aO:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = base.I32_wrap_i64(cl)
	if bi&-129 != 67 {
		goto a3
	}
	if bh&-129 == 67 {
		ic = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ic
		id = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(o))) = ie
		ig = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ig
		eu = Fn2655(m, o+16, o)
		a = m.M
		al = eu
		goto s
	}
a3:
	if bi != bh {
		al = 0
		goto s
	}
	la = *(*float64)(unsafe.Add(a, uint32(X)))
	lb = *(*float64)(unsafe.Add(a, uint32(A)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(la) == base.I32_trunc_sat_f64_u(lb))
	goto s
S:
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = is
	Fn2673(m, b+4656, b+1168, 32888, 1417976)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iu
	goto T
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		bk = 0
		goto a4
	}
	cV = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), cV)), G)
	if base.F64_lt(az, float64(0)) != 0 {
		goto a5
	}
	cW = az
a6:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
a4:
	bl = bk
	goto W
a5:
	cW = base.F64_add(az, cV)
	goto a6
X:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eB != 9 {
		goto a7
	}
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iF
	Fn1082(m, b+4656, b+1056)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iH
a8:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if iM == 1 {
		bm = b + 2576
		goto a9
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iO
	Fn1125(m, b+4656, b+1040)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bm = b + 4656
a9:
	H = *(*float64)(unsafe.Add(a, uint32(bm)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	bp = int32(uint32(bo)>>7) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(bp)
	iP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iS
	Fn2673(m, b+2560, b+1024, 87904, 1422656)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if iT == 1 {
		bq = b + 2576
		goto bc
	}
	iU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iV
	Fn1125(m, b+4656, b+1008)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bq = b + 4656
bc:
	I = *(*float64)(unsafe.Add(a, uint32(bq)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
be:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if iW == 1 {
		bt = b + 2560
		goto bf
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iY
	Fn1125(m, b+2224, b+992)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bt = b + 2224
bf:
	J = *(*float64)(unsafe.Add(a, uint32(bt)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
bh:
	cp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cp
	if bv&bs != 0 {
		goto bi
	}
	am = float64(0)
bj:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = am
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iZ
	c3 = float64(0)
	if base.F64_gt(am, c3)|base.F64_lt(am, c3) != 0 {
		goto bk
	}
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cq
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cr
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cr
	Fn117(m, b+4656, l1, b+976, b+960, b+944, b+928)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i9
	Fn2673(m, b+2544, b+912, 87904, 1422728)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if ja == 1 {
		bw = b + 2560
		goto bl
	}
	jb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jc
	Fn1125(m, b+4656, b+896)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bw = b + 4656
bl:
	K = *(*float64)(unsafe.Add(a, uint32(bw)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
bn:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if jd == 1 {
		bz = b + 2544
		goto bo
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jf
	Fn1125(m, b+2224, b+880)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bz = b + 2224
bo:
	L = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	if bB&by != 0 {
		goto br
	}
	c8 = float64(0)
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = c8
bk:
	if bp == 0 {
		goto v
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(cs+-1) {
		goto bt
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto A
	}
	goto h
a7:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iJ
	Fn2673(m, b+4656, b+1072, 32888, 1422584)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iL
	goto a8
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		bn = 0
		goto bu
	}
	cX = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), cX)), H)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto bv
	}
	cY = aA
bw:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
bu:
	bo = bn
	goto bb
bv:
	cY = base.F64_add(aA, cX)
	goto bw
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		br = 0
		goto bx
	}
	cZ = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), cZ)), I)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto by
	}
	c0 = aB
bz:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
bx:
	bs = br
	goto be
by:
	c0 = base.F64_add(aB, cZ)
	goto bz
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		bu = 0
		goto bA
	}
	c1 = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), c1)), J)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bB
	}
	c2 = aC
bC:
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c2))
bA:
	bv = bu
	goto bh
bB:
	c2 = base.F64_add(aC, c1)
	goto bC
bi:
	am = float64(1)
	goto bj
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		bx = 0
		goto bD
	}
	c4 = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), c4)), K)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bE
	}
	c5 = aD
bF:
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
bD:
	by = bx
	goto bn
bE:
	c5 = base.F64_add(aD, c4)
	goto bF
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		bA = 0
		goto bG
	}
	c6 = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), c6)), L)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bH
	}
	c7 = aE
bI:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
bG:
	bB = bA
	goto bq
bH:
	c7 = base.F64_add(aE, c6)
	goto bI
br:
	c8 = float64(1)
	goto bs
A:
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jn
	Fn417(m, l0, l1, b+848, b+832, b+816)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto c
bt:
	if cs == 0 {
		goto h
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jh
	eM = Fn2548(m, b+864)
	a = m.M
	if eM == 0 {
		goto h
	}
	goto A
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		bD = 0
		goto bJ
	}
	db = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), db)), N)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bK
	}
	dc = aF
bL:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
bJ:
	bE = bD
	goto M
bK:
	dc = base.F64_add(aF, db)
	goto bL
F:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bG = base.I32_wrap_i64(cA)
	if bG&-129 != 67 {
		goto bM
	}
	if bF&-129 == 67 {
		jV = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = jV
		jW = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = jW
		jX = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(p))) = jX
		jY = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = jY
		e0 = Fn2655(m, p+16, p)
		a = m.M
		Z = e0
		goto f
	}
bM:
	if bG != bF {
		Z = 0
		goto f
	}
	le = *(*float64)(unsafe.Add(a, uint32(Y)))
	lf = *(*float64)(unsafe.Add(a, uint32(B)))
	Z = base.B2i32(base.I32_trunc_sat_f64_u(le) == base.I32_trunc_sat_f64_u(lf))
	goto f
G:
	dd = float64(0)
	goto H
J:
	if cK == 0 {
		goto g
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kf
	e8 = Fn2548(m, b+528)
	a = m.M
	if e8 != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, bv, b, aq, d, e, f, g, h, D, J, bw, bx, by, i, bz int32
	var bA, bB, bC, bD, bE, K, w, x, s, t, bF, ar, bG, as, at, aa int32
	var L, bH, bI, bJ, bK, N, bL, bM, O, au, av, aw, E, bN, bO, bP int32
	var bQ, bR, bS, ax, ay, bT, bU, az, ab, ac, G, aA, bV, bW, aB, bX int32
	var aC, bY, aD, aE, P, Q, R, S, T, ad, bZ, ae, af, b0, aF, b1 int32
	var b2, aG, ag, ah, H, aH, b3, b4, aI, b5, aJ, b6, aK, aL, C, u int32
	var y, z, l, U, aM, V, b7, b8, aN, b9, ca, cb, cc, cd, ce, cf int32
	var cg, aO, ch, n, v, o, p, k, F, ci, aP, cj, ck, cl, cm, cn int32
	var ai, co, cp, cq, cr, cs, ct, aQ, aj, cu, cv, cw, aR, aS, cx, cy int32
	var aT, ak, al, I, aU, cz, cA, aV, cB, aW, cC, aX, aY, aZ, a0, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, a1, a2, am, a3, a4, cM, an, cN int32
	var cO, cP, cQ, cR, cS, cT int32
	var j, a5, a6, q, cU, cV, cW, W, A, cX, a7, a8, r, cY, a9, cZ float64
	var ba, bb, c0, c1 float64
	var c, c2, c3, c4, c5, c6, c7, bc, bd, c8, c9, be, bf, da, db, ao int64
	var dc, dd, de, bg, df, bh, bi, dg, dh, di, dj, bj, bk, dk, dl, dm int64
	var dn, bl, do, dp, dq, dr, ds, dt, bm, bn, X, du, dv, dw, dx, dy int64
	var dz, dA, ap, dB, Y, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bo, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, bp, d8, d9, ea, eb, ec, ed, ee, ef, bq int64
	var br, Z, eg, eh, ei, ej, bs, bt, ek, el, em, en, eo, ep, eq, er int64
	var es, et, eu, bu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bS, bU, bV, b0, b2, b3, cc, ch, cw, cy, cz, cF, cH
	B = 0
	bv = m.G0
	b = bv - 3312
	m.G0 = b
	aq = -1
	d = B
	e = B
	f = B
	g = B
	h = B
	j = float64(0)
	D = B
	J = B
q:
	switch aq + -1 {
	case 0:
		P = d
		Q = e
		R = f
		S = g
		T = h
		W = j
		ad = J
		goto e
	case 1:
		C = d
		u = e
		y = f
		z = g
		l = h
		A = j
		U = D
		aM = J
		goto f
	case 2:
		aZ = J
		goto g
	default:
	}
	if 33030144 <= uint32(b+1232) {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+1232)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	bx = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(bx)
	Fn946(m, b+1232)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
h:
	c = 0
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
	i = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c3
	Fn2673(m, b+1200, b+696, 73800, 1266920)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c7
	Fn2673(m, b+1008, b+680, 91272, 1266992)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	Fn2673(m, b+992, b+664, 97136, 1267064)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = db
	Fn2673(m, b+976, b+648, 100248, 1267136)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	dc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dc
	if 1 < uint64(ao+-1) {
		goto r
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto i
	}
j:
	cw = 0
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aS
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
	if aR < cx {
		aW = aS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	cy = 0
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
	if aT <= ak {
		aU = ak
		goto s
	}
	al = ak
t:
	if al != 0 {
		goto u
	}
	I = 8
v:
	if I < aT {
		al = I
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = I
	aU = I
s:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[18]))
	aV = Fn942(m, cA, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = aV
	if aV != 0 {
		goto w
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	m.G0 = b + 3312
	return
c:
	goto x
a:
	cL = int32(m.ExcTag)
	eu = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cL == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
g:
	if aZ != 0 {
		goto A
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = br
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	a0 = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	Fn1735(m, b+768, b+104, b+88, b+72, b+56)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(a0)
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn486(m, b+736, l1, b+40, b+24, b+8)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cG + -1
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if ci == 7 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
C:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	cj = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(cj)
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dX
	Fn2673(m, b+800, b+280, 69424, 1064672)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.B2i32(cl != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cZ) != 0))
D:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(bo+-1) {
		goto E
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto m
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = r
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bp
	c0 = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c0
	if bp != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	cs = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(cs)
	Fn2562(m, 42, 67664)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
G:
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = ae + -1
	dU = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dV
	n = P
	v = Q
	o = R
	p = S
	k = T
	r = W
	F = af
	goto l
f:
	if aM != 0 {
		goto H
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bn
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = A
	V = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	du = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dx
	Fn1735(m, b+1056, b+472, b+456, b+440, b+424)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = A
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(u))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = z
	cX = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cX
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = A
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dA
	Fn2673(m, b+880, b+408, 67960, 1267424)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	dB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dB
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_wrap_i64(ap) == 7 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
J:
	*(*int64)(unsafe.Add(a, uint32(u))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a7
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(V)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dH
	Fn1735(m, b+848, b+392, b+376, b+360, b+344)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(V)
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dK
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dN
	Fn486(m, b+832, l1, b+328, b+312, b+296)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = cb + -1
L:
	*(*int32)(unsafe.Add(a, _consts[16])) = aO + -1
	n = C
	v = u
	o = y
	p = z
	k = l
	r = A
	F = U
	goto l
e:
	bZ = 0
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = base.B2i32(ad == bZ)
	if ad != 0 {
		goto G
	}
	b0 = 0
	aF = ae + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aF
	b1 = *(*int32)(unsafe.Add(a, _consts[17]))
	if ae < b1 {
		aJ = aF
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = W
	b2 = 0
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	if aG <= ag {
		aH = ag
		goto M
	}
	ah = ag
N:
	if ah != 0 {
		goto O
	}
	H = 8
P:
	if H < aG {
		ah = H
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = H
	aH = H
M:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[18]))
	aI = Fn942(m, b4, aH*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = aI
	if aI != 0 {
		goto Q
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = q
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bE + l1
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	cU = *(*float64)(unsafe.Add(a, uint32(K)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	w = b + 1128
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	x = b + 1144
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	s = K + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	t = K + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	df = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	Fn2673(m, b+960, b+616, 67952, 1267208)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	ar = b + 1136
	bG = 2
	as = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[7]))))
	aa = as * 12
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	bH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	if uint32(bH) <= uint32(L) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))) = L + at
	bI = *(*int32)(unsafe.Add(a, _consts[10]))
	bJ = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(L)>>4)))) = uint8(bJ)
	N = L
S:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_convert_i32_u(N)
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bM + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(bG)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bL)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	au = N + 16
	av = 2147483647
	if uint32(au) < uint32(av) {
		goto T
	}
	aw = av
U:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aw
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dh
	E = b + 1160
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if bN != 7 {
		goto V
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto W
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dj
	Fn2673(m, b+944, b+600, 69424, 1267280)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
X:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dn
	Fn1576(m, b+928, b+584, 69424, b+568, 1064600, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = q
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bl
	cW = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cW
	if bl != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	Fn2562(m, 42, 67664)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
r:
	if ao == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = de
	bD = Fn2548(m, b+632)
	a = m.M
	if bD == 0 {
		goto j
	}
	goto i
R:
	bK = Fn2564(m, at, 7)
	a = m.M
	N = bK
	goto S
T:
	aw = au
	goto U
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	do = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dr
	Fn1576(m, b+912, b+552, 67952, b+536, 1267352, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = 0
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	ay = ax + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = ay
	ds = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dt
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	if ax < bT {
		aC = ay
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(i)
	bU = 0
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	if az <= ab {
		aA = ab
		goto Z
	}
	ac = ab
aa:
	if ac != 0 {
		goto ab
	}
	G = 8
ac:
	if G < az {
		ac = G
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = G
	aA = G
Z:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[18]))
	aB = Fn942(m, bW, aA*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = aB
	if aB != 0 {
		goto ad
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = *(*int32)(unsafe.Add(a, _consts[18]))
	aD = bY + aC*164 + -164
	aE = b + 716
	if aE == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	P = E
	Q = w
	R = s
	S = t
	T = x
	W = q
	ad = 0
	goto e
ad:
	bX = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = bX
	goto o
ab:
	G = ac << 1
	goto ac
ae:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	aK = b6 + aJ*164 + -164
	aL = b + 716
	if aL == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	C = P
	u = Q
	y = R
	z = S
	l = T
	A = W
	U = af
	aM = 0
	goto f
Q:
	b5 = *(*int32)(unsafe.Add(a, _consts[16]))
	aJ = b5
	goto n
O:
	H = ah << 1
	goto P
af:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cd + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = A
	ce = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(ce)
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	dS = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	dT = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dT
	Fn487(m, b+816, b, b+520, b+504, b+488)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = cg
	goto L
I:
	*(*int64)(unsafe.Add(a, uint32(l))) = 2
	aN = base.I32_trunc_sat_f64_u(a7)
	if aN != 0 {
		goto ag
	}
	a8 = float64(0)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = a8
	if aN == 0 {
		goto K
	}
	goto J
ag:
	a8 = float64(1)
	goto ah
B:
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	aP = base.I32_trunc_sat_f64_u(cY)
	if aP != 0 {
		goto ai
	}
	a9 = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = a9
	if aP == 0 {
		goto D
	}
	goto C
ai:
	a9 = float64(1)
	goto aj
m:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	ai = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(ai)
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	Fn2673(m, b+1040, b+248, 69424, 1064744)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cp != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(ai)
	Fn2562(m, 42, 67664)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
E:
	if bo == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	cm = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(cm)
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dZ
	cn = Fn2548(m, b+264)
	a = m.M
	if cn == 0 {
		goto d
	}
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(ai)
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn1576(m, b+1024, b+232, 69424, b+216, 1268720, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	aQ = 1
	aj = F & aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(aj)
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	Fn1576(m, b+784, b+200, 67952, b+184, 1268792, aQ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ed
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(aj)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	Fn2560(m, b+168)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
k:
	cC = *(*int32)(unsafe.Add(a, _consts[18]))
	aX = cC + aW*164 + -164
	aY = b + 716
	if aY == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = 0
	goto g
w:
	cB = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = cB
	goto k
u:
	I = al << 1
	goto v
al:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cI + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = j
	cJ = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3283)) = uint8(cJ)
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	es = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eq
	et = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = et
	Fn487(m, b+720, b, b+152, b+136, b+120)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto c
y:
	a1 = int32(eu)
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	am = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = b + 716
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a4 == 0 {
		goto p
	}
	if a3 == 0 {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(am)))
	if cM == a3 {
		goto am
	}
	an = 0
an:
	if an != 0 {
		c1 = *(*float64)(unsafe.Add(a, uint32(b)+3304))
		cN = *(*int32)(unsafe.Add(a, uint32(b)+3300))
		cO = *(*int32)(unsafe.Add(a, uint32(b)+3296))
		cP = *(*int32)(unsafe.Add(a, uint32(b)+3292))
		cQ = *(*int32)(unsafe.Add(a, uint32(b)+3288))
		cR = *(*int32)(unsafe.Add(a, uint32(b)+3284))
		cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3283)))
		aq = an
		d = cR
		e = cQ
		f = cP
		g = cO
		h = cN
		j = c1
		D = cS
		J = a2
		goto q
	}
	Fn21(m, am, a2)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	an = a4
	goto an
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, ai, u, v, o, l, aj, ak, al, am, e, an, n int32
	var w, x, ao, y, ap, z, A, aq, k, ar, B, as, C, D, at, au int32
	var av, E, aw, F, G, ax, ay, p, i, az, aA, c, H, q, aB, aC int32
	var aD, I, aE, aF, J, j, aG, aH, d, K, r, aI, aJ, aK, L, aL int32
	var aM, N, O, aN, P, aO, Q, aP, R, aQ, aR, aS, aT, aU, aV int32
	var f, S, T, aW, aX, U, aY, aZ, V, a0, a1, W, g, X, Y, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, Z, h, aa, ab, bb, bc, bd, be int64
	var bf, s, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, ac int64
	var bC, bD, bE, bF, bG, t, bH, bI, ad, ae, bJ float64
	af = m.G0
	b = af - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+368)) < 131073 {
		goto h
	}
	Fn946(m, b+368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	o = u * 12
	l = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(aj) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = l + v
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = 37
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(l)>>4)))) = uint8(al)
	e = l
m:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an+e))) = l1
	n = e + 32
	w = 0
n:
	x = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ao + n
	*(*uint8)(unsafe.Add(a, uint32(y+-16))) = uint8(x)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(y+-24))) = S
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ap + n
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = S
	A = w + 2
	if 2 != A {
		n = n + 32
		w = A
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aq+e)+4)) = 2
	k = ai + e
	bC = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = bC
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto d
	}
	ar = 0
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if B == ar {
		goto d
	}
	if uint32(e) < uint32(B) {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, _consts[14]))
	C = int32(uint32(e) >> 5)
	D = as + C&134217472 + C&224
	aW = *(*int64)(unsafe.Add(a, uint32(D)))
	aX = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aX^-1) == 0 {
		goto d
	}
o:
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(e)>>9)))) = uint8(au)
d:
	bD = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bD
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto e
	}
	av = 0
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	if E == av {
		goto e
	}
	if uint32(e) < uint32(E) {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	F = int32(uint32(e) >> 5)
	G = aw + F&134217472 + F&224
	aY = *(*int64)(unsafe.Add(a, uint32(G)))
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aZ^-1) == 0 {
		goto e
	}
p:
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>9)))) = uint8(ay)
e:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if V != 7 {
		goto q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto f
	}
q:
	p = base.I32_wrap_i64(V)
	if p != 33 {
		goto r
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	i = b + 272
	az = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(b+240)))
	q = H + base.I32_trunc_sat_f64_u(bF)
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if aB == az {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aC != 0 {
		goto t
	}
s:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
b:
	Y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	I = base.I32_wrap_i64(Y)
	if I == 33 {
		goto u
	}
	if I != 6 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
i:
	m.G0 = c + 48
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	aE = Fn2654(m, b+224, 7664, 6)
	a = m.M
	t = base.F64_convert_i32_s(aE)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	if base.F64_eq(t, float64(0)) != 0 {
		goto f
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn2673(m, b+352, b+208, 31320, 1267496)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if J != 33 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	j = b + 256
	aG = 0
	aH = m.G0
	d = aH - 48
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(b+192)))
	r = K + base.I32_trunc_sat_f64_u(bH)
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if aI == aG {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aJ != 0 {
		goto z
	}
y:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Z
c:
	ab = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bb
	L = base.I32_wrap_i64(ab)
	if L == 33 {
		goto A
	}
	if L != 6 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
j:
	m.G0 = d + 48
	be = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	aL = Fn2654(m, b+176, 7648, 8)
	a = m.M
	ae = base.F64_convert_i32_s(aL)
C:
	if base.F64_eq(ae, float64(0)) != 0 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s == 0 {
		goto k
	}
	if s != 7 {
		goto D
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto k
	}
D:
	aM = 0
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	O = Fn2542(m, aM, 6)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	P = O + aN
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P))) = N + 419
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(O)
	aO = 0
	Q = Fn2542(m, aO, 6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Q + aP
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R))) = N + 420
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(Q)
	if base.I32_wrap_i64(s) != 32 {
		goto E
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn1462(m, b+304, b+80, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
g:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 2416
	return
a:
	return
l:
	am = Fn2564(m, v, 37)
	a = m.M
	e = am
	goto m
k:
	Fn2562(m, 42, 68480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	Fn488(m, b+352, aT, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
r:
	t = base.F64_convert_i32_u(base.B2i32(2 < uint32(p&-5)) & base.B2i32(p&-129 != 67))
	goto w
t:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(H+aD)))
	if g == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2543(m, c+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto i
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bG = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bG))
	goto i
x:
	if J == 6 {
		goto F
	}
	ad = float64(0)
G:
	ae = ad
	goto C
z:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(K+aK)))
	if h == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aa
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn2543(m, d+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto j
A:
	bc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	Fn1236(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bI = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bI))
	goto j
F:
	ad = float64(1)
	goto G
E:
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn2673(m, b+288, b+160, 31320, 1477448)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	Fn1735(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, d, e, D, E int32
	var F, G, H, I, J, K int32
	var c, f, g, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, h, i, aa, ab, j, k, ac, ad, ae, af, l, n, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, o int64
	var p, q, r float64
	s = m.G0
	b = s - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+368)) < 131073 {
		goto d
	}
	Fn946(m, b+368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v == 0 {
		goto f
	}
	f = 4679454417605361664
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	Fn1576(m, b+320, b+272, 68640, b+256, 1267568, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn1576(m, b+320, b+240, 4392, b+224, 1267640, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn489(m, b+320, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn1576(m, b+320, b+192, 97136, b+176, 1267784, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn2673(m, b+320, b+160, 68704, 1267856)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = p
	i = h & 4294967295
	if i != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto e
	}
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	Fn2673(m, b+352, b+144, 4208, 1267928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if k != 1 {
		goto i
	}
	if j != 1 {
		goto b
	}
	if base.F64_ne(r, q) != 0 {
		goto b
	}
c:
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1576(m, b+336, b+96, 68704, b+80, 1268000, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2416
	return
a:
	return
j:
	Fn2562(m, 42, 67664)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn2673(m, b+336, b+64, 4208, 1268072)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn1576(m, b+320, b+48, 4208, b+32, 1268144, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn485(m, b+320, l1, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
g:
	Fn2562(m, 42, 67664)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2562(m, 42, 67664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_wrap_i64(j)
	e = base.I32_wrap_i64(k)
	if e&-129 != 67 {
		goto k
	}
	if d&-129 == 67 {
		goto l
	}
k:
	if e != d {
		goto b
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(q) {
		goto c
	}
	goto b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	D = Fn2655(m, b+128, b+112)
	a = m.M
	if D == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b1, b, b2, b3, e, aa, ab, z, t, b4, b5, b6, b7, f, b8, ac int32
	var b9, ad, ca, d, cb, ae, cc, af, ag, cd, ce, cf, u, cg, A, ch int32
	var ci, cj, ck, cl, ah, cm, ai, B, cn, co, aj, cp, ak, cq, cr, cs int32
	var al, am, C, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, D int32
	var cF, an, cG, cH, ao, ap, E, cI, cJ, cK, cL, aq, ar, as, F, cM int32
	var cN, cO, cP, at, au, av, G, v, cQ, cR, cS, s, w, aw, cT, ax int32
	var cU, H, ay, az, cV, cW, aA, cX, cY, cZ, c0, aB, c1, c2, c3, c4 int32
	var aC, c5, aD, c6, c7, aE, c8, c9, da, db, dc, dd, de, aF, df, dg int32
	var dh, di, aG, dj, aH, dk, dl, aI, dm, aJ, I, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, aK, aL, J, dA, dB, aM, dC, aN int32
	var dD, aO, aP, aQ, K, dE, aR, dF, dG, dH, aS, aT, aU, L, dI, aV int32
	var dJ, dK int32
	var c, aW, dL, dM, aX, aY, N, dN, dO, dP, dQ, aZ, dR, O, P, dS int64
	var dT, a0, dU, dV, dW, dX, a1, dY, a2, dZ, d0, d1, d2, a3, a4, d3 int64
	var d4, d5, a5, k, d6, d7, d8, d9, l, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, Q, eo, ep, eq, er, es, R, et, eu int64
	var ev, ew, ex, ey, ez, a6, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, S int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, a7, a8, fc int64
	var fd, a9, fe, ff, fg, ba, bb, bc, bd, be, bf, bg, x, bh, n, bi int64
	var bj, bk, fh, g, fi, fj, fk, fl, fm, fn, T, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, o, fx, fy, fz, fA, fB, fC, fD, fE, bl, fF, bm int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bn, bo, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, U, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, p, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int64
	var bp, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var bq, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, br, bs int64
	var gR, gS, gT, gU, gV, gW, bt, bu, gX, gY, gZ, bv, g0, g1, bw, g2 int64
	var g3, g4, bx, g5, g6, by, g7, g8, g9 int64
	var ha, hb, bz, hc, V, h, W, bA, bB, hd, he, q, hf, hg, bC, bD float64
	var bE, bF, hh, bG, bH, hi, X, i, bI, bJ, Y, bK, hj, bL, hk, bM float64
	var bN, j, hl, y, bO, bP, hm, bQ, hn, r, bR, bS, ho, bT, Z, bU float64
	var hp, hq, hr, hs, bV, bW, ht, hu, bX, bY, hv, bZ, b0 float64
	b1 = m.G0
	b = b1 - 4080
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b2-(b+2000)) < 131073 {
		goto q
	}
	Fn946(m, b+2000)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[7]))))
	z = aa * 12
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(b4) <= uint32(t) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = t + ab
	b5 = *(*int32)(unsafe.Add(a, _consts[10]))
	b6 = 37
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(t)>>4)))) = uint8(b6)
	f = t
L:
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b8+f))) = l1
	ac = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = b9 + f + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(ac)
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ca+f)+4)) = 1
	d = e + f
	ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ha
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aW)
	if uint32(base.I32_wrap_i64(aW)) < 3 {
		goto f
	}
	cb = 0
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	if ae == cb {
		goto f
	}
	if uint32(f) < uint32(ae) {
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, _consts[14]))
	af = int32(uint32(f) >> 5)
	ag = cc + af&134217472 + af&224
	dL = *(*int64)(unsafe.Add(a, uint32(ag)))
	dM = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if dL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(dM^-1) == 0 {
		goto f
	}
M:
	cd = *(*int32)(unsafe.Add(a, _consts[15]))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(f)>>9)))) = uint8(ce)
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aX == 0 {
		goto r
	}
	if aX != 7 {
		goto N
	}
	hb = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hb) == 0 {
		goto r
	}
N:
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = N
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dQ
	cf = 0
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn1737(m, b+1936, b+1488)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1960)))
	if aZ != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		i = float64(0)
		goto c
	}
O:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	O = dR
	P = aZ
	A = cf
	V = bz
	h = float64(0)
	W = hc
s:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dT
	Fn2673(m, b+1984, b+1472, 4384, 1131992)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(a0+-1) {
		goto P
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto g
	}
	i = h
c:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	Fn2673(m, b+4064, b+1056, 4384, 1132424)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = S
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eZ
	if 1 < uint64(S+-1) {
		goto Q
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto t
	}
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if c0 != 7 {
		goto v
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(hl) != 0 {
		goto v
	}
	aB = 0
	y = i
R:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fn
	Fn2673(m, b+4064, b+432, 4384, 1132496)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = T
	fo = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fo
	if 1 < uint64(T+-1) {
		goto S
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto h
	}
T:
	bx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bx
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(e+aS)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aT)
	aU = e + aT
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2048)))
	hv = *(*float64)(unsafe.Add(a, uint32(aU)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto U
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto i
	}
b:
	m.G0 = b + 4080
	return
a:
	return
K:
	b7 = Fn2564(m, ab, 37)
	a = m.M
	f = b7
	goto L
r:
	at = 72
	au = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[7]))))
	G = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	if uint32(cQ) <= uint32(v) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = v + av
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(v)>>4)))) = uint8(at)
	s = v
W:
	w = e + s
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	ba = 4639516856749654016
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	aw = b + 144
	j = *(*float64)(unsafe.Add(a, uint32(aw)))
	bc = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	bd = bc + -1
	if 3 < uint64(bd) {
		goto j
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto X
	}
	be = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(be) {
		goto Y
	}
	bf = be
Z:
	x = bf
w:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = cW + s
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	if x == 0 {
		goto aa
	}
	bh = x
ab:
	*(*int64)(unsafe.Add(a, uint32(aA+cV)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = n
	bi = 4639516856749654016
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = n
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(s)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	Fn840(m, b+1984, b+128, b+112, b+96, b+80)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fj
	Fn1108(m, b+1648, b+64, b+48, b+32, b+16)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = fl
	Fn2560(m, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	i = X
	goto c
g:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dX
	Fn2673(m, b+4064, b+1440, 30944, 1132064)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a1
	dY = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dY
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = h
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = a2
	if a1 != a2 {
		goto ad
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_gt(hd, h) != 0 {
		goto x
	}
ae:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d4
	Fn2673(m, b+1904, b+1392, 87688, 1132136)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d5
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	he = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	k = a5
	q = he
	ai = base.B2i32(base.I32_wrap_i64(P) == 7)
	B = base.B2i32(base.I32_trunc_sat_f64_u(V) == 0)
af:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d9
	Fn2673(m, b+1920, b+1376, 4392, 1132208)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if A&1 != 0 {
		goto ag
	}
	co = 0
	aj = Fn2542(m, co, 6)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = aj + cp
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak))) = u + 357
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aj)
ag:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = l
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ej
	Fn34(m, b+1888, b+1360, cq, b+1344, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if cs != 7 {
		goto y
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(hf) != 0 {
		goto y
	}
	if ai != 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	i = h
	goto c
P:
	if a0 == 0 {
		goto g
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dV
	ci = Fn2548(m, b+1456)
	a = m.M
	if ci != 0 {
		i = h
		goto c
	}
	goto g
x:
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a3
	ah = 1
	k = O
	q = W
	ai = ah
	B = ah
	goto af
ad:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d2
	ck = Fn2667(m, b+1424, b+1408)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 1 {
		goto ae
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(al)
	am = e + al
	C = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	hg = *(*float64)(unsafe.Add(a, uint32(am)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = base.I64_extend_i32_u(C) & 255
	if 1 < uint32((C+-1)&255) {
		goto ai
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto z
	}
k:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Q
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eo
	if 1 < uint64(Q+-1) {
		goto aj
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto A
	}
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = R
	et = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = et
	if 1 < uint64(R+-1) {
		goto ak
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto B
	}
m:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = h
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eC
	Fn532(m, b+4064, cA, b+1152, b+1136, b+1120)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eG
	cC = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	switch cC {
	case 0:
		goto al
	default:
	case 7:
		goto am
	}
an:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eM
	Fn1576(m, b+4064, b+1104, 87688, b+1088, 1132352, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eO
	D = b + 1920
ao:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eS
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eU
	Fn1737(m, b+4064, b+1072)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eW
	X = base.F64_add(h, float64(1))
	an = 1
	if base.I32_wrap_i64(k) != 7 {
		O = k
		P = k
		A = an
		V = q
		h = X
		W = q
		goto s
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		O = k
		P = k
		A = an
		V = q
		h = X
		W = q
		goto s
	}
	goto ac
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(B)
	if B == 0 {
		i = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = q
	i = h
	goto c
z:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = en
	goto k
ai:
	if C&255 == 0 {
		goto k
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = el
	ct = Fn2548(m, b+1248)
	a = m.M
	if ct == 0 {
		goto k
	}
	goto z
A:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = es
	Fn2673(m, b+1856, b+1216, 87704, 1132280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 2
	cw = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(base.B2i32(cw == 7) & base.B2i32(base.I32_trunc_sat_f64_u(hh) == 0))
	goto l
aj:
	if Q == 0 {
		goto l
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eq
	cu = Fn2548(m, b+1232)
	a = m.M
	if cu == 0 {
		goto l
	}
	goto A
B:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ez
	Fn530(m, b+4064, cy, b+1184, b+1168)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto m
ak:
	if R == 0 {
		goto m
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ev
	cx = Fn2548(m, b+1200)
	a = m.M
	if cx == 0 {
		goto m
	}
	goto B
al:
	Fn2562(m, 42, 67664)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(hi) != 0 {
		goto an
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
	D = b + 1888
	goto ao
t:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = e3
	ap = e + ao
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	Y = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = base.I64_extend_i32_u(E) & 255
	if 1 < uint32((E+-1)&255) {
		goto ap
	}
	bK = float64(0)
	if base.F64_gt(Y, bK)|base.F64_lt(Y, bK) == 1 {
		goto C
	}
d:
	a8 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a8
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e+aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(ar)
	as = e + ar
	F = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2048)))
	hk = *(*float64)(unsafe.Add(a, uint32(as)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = base.I64_extend_i32_u(F) & 255
	if 1 < uint32((F+-1)&255) {
		goto aq
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto D
	}
	goto b
Q:
	if S == 0 {
		goto u
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	cH = Fn2548(m, b+1040)
	a = m.M
	if cH == 0 {
		goto u
	}
	goto t
C:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if cJ != 7 {
		goto n
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.I32_trunc_sat_f64_u(hj) == 0 {
		goto d
	}
n:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e9
	Fn530(m, b+4064, ao, b+1008, b+992)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fb
	Fn2673(m, b+4064, b+976, 87688, 1112696)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = a7
	bL = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = bL
	if base.I32_wrap_i64(a7) != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(bL) != 0 {
		goto n
	}
	goto d
ap:
	if E&255 == 0 {
		goto d
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e5
	cI = Fn2548(m, b+1024)
	a = m.M
	if cI == 0 {
		goto d
	}
	goto C
D:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = i
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	cO = *(*int32)(unsafe.Add(a, uint32(e+cN)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fe
	Fn528(m, b+1856, cO, b+944, b+928)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
aq:
	if F&255 == 0 {
		goto b
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fd
	cM = Fn2548(m, b+960)
	a = m.M
	if cM == 0 {
		goto b
	}
	goto D
V:
	cS = Fn2564(m, av, at)
	a = m.M
	s = cS
	goto W
j:
	x = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
X:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
ar:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
as:
	x = base.I64_extend_i32_u(az) | -2212217395085312
	goto w
Y:
	bf = 9221120237041090560
	goto Z
E:
	cT = 0
	ax = Fn2542(m, cT, 4)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ax + cU
	bg = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(j, float64(0))
	if uint64(bg) < 4294967296 {
		goto at
	}
	ay = 2
au:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ay
	az = ax
	goto as
at:
	ay = 1
	goto au
aa:
	bh = -2243003720663040
	goto ab
v:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fY
	Fn531(m, b+4064, b+912)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f0
	aF = 0
	r = i
av:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f2
	Fn2673(m, b+4064, b+896, 4384, 1132712)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = U
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f3
	if 1 < uint64(U+-1) {
		goto aw
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto o
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aK)
	aL = e + aK
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	hs = *(*float64)(unsafe.Add(a, uint32(aL)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto ay
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto F
	}
p:
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bv
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(e+aO)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aP)
	aQ = e + aP
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2048)))
	hu = *(*float64)(unsafe.Add(a, uint32(aQ)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto az
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto G
	}
	goto b
h:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fu
	Fn2673(m, b+4064, b+352, 4392, 1132568)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fw
	if aB&1 != 0 {
		goto aA
	}
	c4 = 0
	aC = Fn2542(m, c4, 6)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = aC + c5
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aD))) = u + 356
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(aC)
aA:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = o
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fE
	Fn33(m, b+4064, b+336, c6, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bl
	fF = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fF
	if base.I32_wrap_i64(bl) == 7 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4607182418800017408
aC:
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = y
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fI
	Fn532(m, b+4064, c8, b+240, b+224, b+208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fM
	da = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	switch da {
	case 0:
		goto aD
	default:
	case 7:
		goto aE
	}
aF:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fS
	Fn1576(m, b+4064, b+192, 87688, b+176, 1132640, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
aG:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bn
aH:
	fT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fU
	Fn1737(m, b+4064, b+160)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fW
	aB = 1
	y = base.F64_add(y, float64(1))
	goto R
S:
	if T == 0 {
		goto h
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fq
	c2 = Fn2548(m, b+416)
	a = m.M
	if c2 != 0 {
		goto T
	}
	goto h
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aE = base.I32_trunc_sat_f64_u(hm)
	if aE != 0 {
		goto aI
	}
	bQ = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bQ
	if aE == 0 {
		goto aH
	}
	goto aC
aI:
	bQ = float64(1)
	goto aJ
aD:
	Fn2562(m, 42, 67664)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(hn) != 0 {
		goto aF
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fO
	goto aG
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = r
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f9
	Fn2673(m, b+4064, b+768, 4392, 1132784)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gb
	if aF&1 != 0 {
		goto aK
	}
	di = 0
	aG = Fn2542(m, di, 6)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = aG + dj
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aH))) = u + 358
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aG)
aK:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = p
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gn
	Fn35(m, b+4064, b+752, dk, b+736, b+720, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bp
	gp = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gp
	if base.I32_wrap_i64(bp) == 7 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = 4607182418800017408
aM:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = e + dm
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	Z = *(*float64)(unsafe.Add(a, uint32(aJ)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto aN
	}
	bU = float64(0)
	if base.F64_gt(Z, bU)|base.F64_lt(Z, bU) == 1 {
		goto H
	}
e:
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = r
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gG
	Fn532(m, b+4064, du, b+528, b+512, b+496)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gK
	dw = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	switch dw {
	case 0:
		goto aO
	default:
	case 7:
		goto aP
	}
aQ:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gQ
	Fn1576(m, b+4064, b+480, 87688, b+464, 1133072, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aR:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = br
aS:
	gR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gS
	Fn1737(m, b+4064, b+448)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gU
	aF = 1
	r = base.F64_add(r, float64(1))
	goto av
aw:
	if U == 0 {
		goto o
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f5
	dg = Fn2548(m, b+880)
	a = m.M
	if dg != 0 {
		goto ax
	}
	goto o
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 2
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aI = base.I32_trunc_sat_f64_u(ho)
	if aI != 0 {
		goto aT
	}
	bT = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bT
	if aI == 0 {
		goto aS
	}
	goto aM
aT:
	bT = float64(1)
	goto aU
H:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gt
	Fn2673(m, b+1776, b+608, 87704, 1132856)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if dp != 7 {
		goto aV
	}
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(hp) == 0 {
		goto e
	}
aV:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gv
	Fn2673(m, b+4064, b+592, 68400, 1132928)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4072))
	if dr != 7 {
		goto I
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.I32_trunc_sat_f64_u(hq) != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = r
aW:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gD
	Fn1747(m, b+4064, b+560, b+544)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto e
aN:
	if I&255 == 0 {
		goto e
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gr
	dn = Fn2548(m, b+624)
	a = m.M
	if dn == 0 {
		goto e
	}
	goto H
I:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gx
	Fn2673(m, b+1744, b+576, 68400, 1133000)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gz
	goto aW
aO:
	Fn2562(m, 42, 67664)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(hr) != 0 {
		goto aQ
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	goto aR
J:
	Fn2562(m, 42, 68480)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if bt == 0 {
		goto J
	}
	if bt != 7 {
		goto aX
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(ht) == 0 {
		goto J
	}
aX:
	dB = 0
	aM = Fn2542(m, dB, 6)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = aM + dC
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aN))) = u + 362
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aM)
	bu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gZ
	Fn1746(m, b+4064, b+848, b+832)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto p
ay:
	if J&255 == 0 {
		goto p
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gW
	dA = Fn2548(m, b+864)
	a = m.M
	if dA == 0 {
		goto p
	}
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = r
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bw
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aR)
	dF = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bw
	Fn528(m, b+4064, dF, b+800, b+784)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
az:
	if K&255 == 0 {
		goto b
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g1
	dE = Fn2548(m, b+816)
	a = m.M
	if dE == 0 {
		goto b
	}
	goto G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = y
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = by
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aV)
	dJ = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	Fn528(m, b+4064, dJ, b+384, b+368)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
U:
	if L&255 == 0 {
		goto b
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g6
	dI = Fn2548(m, b+400)
	a = m.M
	if dI == 0 {
		goto b
	}
	goto i
	goto i
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d0, b, d1, d2, Y, G, d3, d4, d, a7, aN, d5, d6, d7, a8, d8 int32
	var d9, ea, eb, a9, ec, ed, ee, ef, eg, eh, an, c, ao, ba, ei, ap int32
	var bb, ej, aq, bc, ek, Z, H, el, n, bd, be, em, ar, aa, I, en int32
	var o, bf, bg, eo, as, ab, J, ep, p, bh, bi, eq, at, ac, K, er int32
	var q, bj, bk, es, au, ad, L, et, r, bl, bm, eu, av, ev, bn, ew int32
	var bo, bp, bq, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, br int32
	var bs, eJ, eK, eL, eM, bt, eN, bu, bv, aO, aw, eO, eP, eQ, eR, ax int32
	var eS, eT, ay, bw, bx, by, B, eU, bz, eV, eW, s, eX, ae, aP, bA int32
	var aQ, eY, eZ, e0, aR, aS, aT, e1, e2, bB, bC, e3, e4, e5, N, e6 int32
	var e7, e, bD, aU, e8, e9, fa, bE, fb, af, O, fc, t, bF, bG, fd int32
	var az, fe, ag, P, ff, u, bH, bI, fg, aA, ah, Q, fh, v, bJ, bK int32
	var fi, aB, ai, R, fj, w, bL, bM, fk, aC, aj, S, fl, x, bN, bO int32
	var fm, aD, ak, T, fn, y, bP, bQ, fo, aE, al, U, fp, z, bR, bS int32
	var fq, aF, bT, fr, fs, f, bU, aV, ft, fu, fv, bV, fw, fx, fy, fz int32
	var fA, bW, bX, bY, aW, aG, fB, fC, fD, C, aH, bZ, fE, b0, fF, aX int32
	var b1, b2, fG, fH, b3, b4, fI, b5, fJ, aY, b6, b7, fK, b8, b9, fL int32
	var ca, fM, aZ, cb, cc, fN, cd, fO, fP, fQ, ce, cf, cg, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var g, f7, ch, f8, f9, ci, D, cj, ck, ga, gb, gc, gd, ge, gf, gg int64
	var cl, gh, gi, gj, gk, cm, gl, gm, gn, gp, gq, gr, gs, cn, gt, gu int64
	var gv, gw, gx, gy, gz, gA, co, gB, gC, gD, cp, gE, gF, gG, gH, cq int64
	var gI, gJ, gK, gL, cr, gM, gN, gO, gP, cs, gQ, gR, gS, ct, gT, gU int64
	var gV, gW, gX, cu, gY, gZ, g0, cv, g1, g2, g3, g4, g5, cw, g6, g7 int64
	var g8, cx, g9, ha, hb, hc, hd, cy, he, hf, hg, cz, hh, hi, hj, hk int64
	var hl, cA, hm, hn, ho, cB, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, aI, cC, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, cD, cE, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, cF, cG, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, a0, cH, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, aJ, cI int64
	var cJ, iI, cK, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, cL, E int64
	var cM, cN, iU, iV, iW, iX, iY, cO, cP, iZ, i0, cQ, i1, i2, i3, i4 int64
	var i5, i6, i7, cR, i8, i9, ja, cS, jb, jc, jd, je, jf, cT, jg, jh int64
	var ji, cU, jj, jk, jl, jm, jn, cV, jo, jp, jq, cW, jr, js, jt, ju int64
	var jv, cX, jw, jx, jy, cY, jz, jA, jB, jC, jD, cZ, jE, jF, jG, c0 int64
	var jH, jI, jJ, jK, jL, c1, c2, c3, jM, jN, c4, jO, jP, jQ, jR, jS int64
	var jT, jU, c5, F, c6, c7, jV, jW, jX, jY, jZ, j0, j1, c8, c9, da int64
	var db, dc, dd, de, df, aK, dg, j2, j3, dh, di, dj, dk, dl, aL, dm int64
	var dn, do, dp, dq, dr, ds, dt, aM, du, A, dv, dw, dx, j4, dy, dz int64
	var h, dA, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, dB int64
	var dC, dD, dE, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, dF, dG, kI int64
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY int64
	var kZ, k0, dH, dI, dJ, dK, i, k1, dL, dM, dN, dO, am, a1, dP, a2 float64
	var dQ, a3, dR, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le float64
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, V, W, dS, a4 float64
	var dT, lr, ls, lt, dU, a5, dV, lu, lv, lw, lx, dW, dX, ly, lz, lA float64
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ float64
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l8, l9, ma, mb, mc, md, me float64
	var j, k, l, X, dY, a6, dZ, mf float64
	d0 = m.G0
	b = d0 - 4640
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto F
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d1-(b+2544)) < 131073 {
		goto F
	}
	Fn946(m, b+2544)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
F:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = f7
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g
	Y = base.I32_wrap_i64(ch)
	if Y != 33 {
		goto S
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f9
	G = b + 2400
	d3 = 0
	d4 = m.G0
	d = d4 - 48
	m.G0 = d
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	kZ = *(*float64)(unsafe.Add(a, uint32(b+1920)))
	aN = a7 + base.I32_trunc_sat_f64_u(kZ)
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d5 == d3 {
		goto T
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if d6 != 0 {
		goto U
	}
T:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ci
e:
	ck = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ck
	ga = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ga
	a8 = base.I32_wrap_i64(ck)
	if a8 == 33 {
		goto V
	}
	if a8 != 6 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(G))) = 4665131079630323712
G:
	m.G0 = d + 48
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ge
	d8 = Fn2654(m, b+1904, 7648, 8)
	a = m.M
	dI = base.F64_convert_i32_s(d8)
X:
	if base.F64_eq(dI, float64(0)) != 0 {
		goto Y
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gg
	Fn819(m, b+2512, b+176)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(cl+-1) {
		goto Z
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto H
	}
b:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kf
	Fn818(m, b+4624, l1, b+144, b+128, b+112, b+96)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = kh
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fS == 0 {
		goto aa
	}
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kl
	Fn1576(m, b+4624, b+80, 87752, b+64, 1122056, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kp
	Fn1576(m, b+4624, b+48, 68552, b+32, 1122128, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kt
	Fn1576(m, b+4624, b+16, 87920, b, 1122200, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kv
d:
	m.G0 = b + 4640
	return
a:
	return
S:
	if Y == 6 {
		goto ab
	}
	dH = float64(0)
ac:
	dI = dH
	goto X
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = *(*int64)(unsafe.Add(a, uint32(a7+d7)))
	if D == 0 {
		cj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cj
		goto e
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
		goto e
	}
	if D&4398046511104 != 0 {
		Fn2543(m, d+32, D)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto e
W:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(G))) = 4665148671816368128
	goto G
V:
	gb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gc
	Fn1236(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	k0 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k0))
	goto G
ab:
	dH = float64(1)
	goto ac
ad:
	Fn2562(m, 42, 67664)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dF
	dG = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dG
	kI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kN
	Fn818(m, l2, l1, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kO
	mf = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = mf
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f3 == 0 {
		goto ad
	}
	kP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kS
	Fn1576(m, b+2480, b+1792, 87752, b+1776, 1121120, 1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kW
	Fn1576(m, b+2464, b+1760, 87920, b+1744, 1121192, 1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kY
	goto d
m:
	kw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kx
	Fn2673(m, b+2512, b+1696, 69592, 1121264)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dB = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dB
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dC
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kB
	Fn818(m, b+4592, l1, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if fZ == 0 {
		goto ae
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kF
	Fn1576(m, b+4608, b+1616, 87920, b+1600, 1119104, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kH
	goto d
Y:
	i = base.F64_convert_i32_u(l1)
	if Y&-129 != 67 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gk
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = eb + l1
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+432)))
	k1 = *(*float64)(unsafe.Add(a, uint32(a9)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gl
	Fn2673(m, b+2448, b+304, 69896, 1121048)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gs
	Fn221(m, b+2384, b+288, b+272, b+256)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(cn+-1) {
		goto ag
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) != 1 {
		goto n
	}
	am = float64(26)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = am
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = co
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gB
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4607182418800017408
	goto b
Z:
	if cl == 0 {
		goto b
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gi
	ea = Fn2548(m, b+160)
	a = m.M
	if ea == 0 {
		goto b
	}
	goto H
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gD
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	c = an + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+216))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a1
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp != 1 {
		goto ah
	}
	if ao != 1 {
		goto g
	}
	if base.F64_eq(dP, a1) != 0 {
		goto l
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq != 1 {
		goto ai
	}
	if ap != 1 {
		goto h
	}
	if base.F64_eq(dQ, a2) != 0 {
		goto m
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a3
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr != 1 {
		goto aj
	}
	if aq != 1 {
		goto i
	}
	if base.F64_eq(dR, a3) != 0 {
		goto o
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	k2 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = k2
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cs
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cs
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gS
	Z = b + 1536
	H = b + 1520
	el = m.G0
	n = el - 32
	m.G0 = n
	ct = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if ct != 1 {
		goto ak
	}
	gT = *(*int64)(unsafe.Add(a, uint32(H)+8))
	k3 = *(*float64)(unsafe.Add(a, uint32(Z)))
	k4 = *(*float64)(unsafe.Add(a, uint32(H)))
	ar = base.B2i32(gT == 1) & base.F64_eq(k3, k4)
p:
	m.G0 = n + 32
	if ar != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	k7 = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = k7
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cu
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cu
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g0
	aa = b + 1360
	I = b + 1344
	en = m.G0
	o = en - 32
	m.G0 = o
	cv = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if cv != 1 {
		goto am
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	k8 = *(*float64)(unsafe.Add(a, uint32(aa)))
	k9 = *(*float64)(unsafe.Add(a, uint32(I)))
	as = base.B2i32(g1 == 1) & base.F64_eq(k8, k9)
q:
	m.G0 = o + 32
	if as != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	lc = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = lc
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cw
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cw
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g8
	ab = b + 1200
	J = b + 1184
	ep = m.G0
	p = ep - 32
	m.G0 = p
	cx = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if cx != 1 {
		goto ao
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	ld = *(*float64)(unsafe.Add(a, uint32(ab)))
	le = *(*float64)(unsafe.Add(a, uint32(J)))
	at = base.B2i32(g9 == 1) & base.F64_eq(ld, le)
r:
	m.G0 = p + 32
	if at != 0 {
		goto ap
	}
	lh = *(*float64)(unsafe.Add(a, uint32(c)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = lh
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1776)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cy
	he = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hg
	ac = b + 1040
	K = b + 1024
	er = m.G0
	q = er - 32
	m.G0 = q
	cz = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if cz != 1 {
		goto aq
	}
	hh = *(*int64)(unsafe.Add(a, uint32(K)+8))
	li = *(*float64)(unsafe.Add(a, uint32(ac)))
	lj = *(*float64)(unsafe.Add(a, uint32(K)))
	au = base.B2i32(hh == 1) & base.F64_eq(li, lj)
s:
	m.G0 = q + 32
	if au != 0 {
		goto ar
	}
	lm = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = lm
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cA
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ho
	ad = b + 1008
	L = b + 992
	et = m.G0
	r = et - 32
	m.G0 = r
	cB = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if cB != 1 {
		goto as
	}
	hp = *(*int64)(unsafe.Add(a, uint32(L)+8))
	ln = *(*float64)(unsafe.Add(a, uint32(ad)))
	lo = *(*float64)(unsafe.Add(a, uint32(L)))
	av = base.B2i32(hp == 1) & base.F64_eq(ln, lo)
t:
	m.G0 = r + 32
	if av == 0 {
		goto at
	}
ar:
	hu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if hu == 1 {
		bn = l6
		goto au
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hw
	Fn1125(m, b+4624, b+976)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bn = b + 4624
au:
	V = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
aw:
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a0
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_s(bs | 32)
	cH = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cH
	ip = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iu
	Fn818(m, b+4624, l1, b+960, b+944, b+928, b+912)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iw
	ix = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ix
	lu = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = lu
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eK == 0 {
		goto ax
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iB
	Fn1576(m, b+2480, b+896, 87752, b+880, 1121768, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iF
	Fn1576(m, b+2464, b+864, 87920, b+848, 1121840, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iH
	bt = b + 2432
	eN = 4
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[7]))))
	aO = bu * 12
	aw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	eO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	if uint32(eO) <= uint32(aw) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8]))) = aw + bv
	eP = *(*int32)(unsafe.Add(a, _consts[10]))
	eQ = 7
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(aw)>>4)))) = uint8(eQ)
	ax = aw
az:
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bt))) = base.F64_convert_i32_u(ax)
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = eT + ax
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(eN)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 65536
	bw = ax + 16
	bx = 2147483647
	if uint32(bw) < uint32(bx) {
		goto aA
	}
	by = bx
aB:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = by
	lv = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	B = an + base.I32_trunc_sat_f64_u(lv)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 117901063
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = aJ
	eU = 4
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eU)
	bz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[29])))
	if bz != 0 {
		goto aC
	}
	eV = 0
	eW = m.G0
	s = eW - 32
	m.G0 = s
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[30])))
	aP = Fn2633(m, ae, ae)
	a = m.M
	bA = ae << 3
	if bA == eV {
		goto aD
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eY = *(*int32)(unsafe.Add(a, uint32(aQ+aP)+4))
	base.MemoryCopy(m, aQ+eY, aQ+88224, bA)
aD:
	if ae < 1 {
		goto aE
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = 88224
	aS = eZ
	aT = e0
aF:
	cI = *(*int64)(unsafe.Add(a, uint32(aT+aR)))
	if cI&-8796093022208 != -1618481116086272 {
		bB = aT
		goto aG
	}
	e1 = Fn2642(m, base.I32_wrap_i64(cI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(e1)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cJ
	iI = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = iI
	Fn2639(m, aP, aS, s)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = e2
aG:
	bC = aS + 1
	if ae != bC {
		aR = aR + 8
		aS = bC
		aT = bB
		goto aF
	}
aE:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aP)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cK
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iL
	Fn1500(m, b+4624, b+832, 1058120, b+816)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
aH:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if e4 == 0 {
		goto aI
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iP
	Fn1576(m, b+4624, b+800, 87736, b+784, 1121912, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iR
	goto d
n:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gw
	dN = float64(27)
	ef = Fn2654(m, b+224, 88136, 4)
	a = m.M
	if ef != 0 {
		am = dN
		goto f
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gy
	eg = Fn2654(m, b+208, 88144, 4)
	a = m.M
	if eg != 0 {
		am = dN
		goto f
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gA
	eh = Fn2654(m, b+192, 88152, 4)
	a = m.M
	if eh != 0 {
		goto aJ
	}
	dO = float64(5)
aK:
	am = dO
	goto f
ag:
	if cn == 0 {
		goto n
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gu
	ee = Fn2548(m, b+240)
	a = m.M
	if ee == 0 {
		goto n
	}
	am = float64(26)
	goto f
aJ:
	dO = float64(27)
	goto aK
ah:
	ba = base.I32_wrap_i64(cp)
	if ba&-129 != 67 {
		goto aL
	}
	if ao&127 == 67 {
		goto aM
	}
aL:
	if ba != ao {
		goto g
	}
	if base.I32_trunc_sat_f64_u(dP) != base.I32_trunc_sat_f64_u(a1) {
		goto g
	}
	goto l
aM:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gH
	ei = Fn2655(m, b+1888, b+1872)
	a = m.M
	if ei != 0 {
		goto l
	}
	goto g
ai:
	bb = base.I32_wrap_i64(cq)
	if bb&-129 != 67 {
		goto aN
	}
	if ap&127 == 67 {
		goto aO
	}
aN:
	if bb != ap {
		goto h
	}
	if base.I32_trunc_sat_f64_u(dQ) != base.I32_trunc_sat_f64_u(a2) {
		goto h
	}
	goto m
aO:
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gL
	ej = Fn2655(m, b+1728, b+1712)
	a = m.M
	if ej != 0 {
		goto m
	}
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4620693217682128896
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dA
	j5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if j5 == dA {
		ce = l6
		goto aP
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j7
	Fn1125(m, b+4624, b+1552)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ce = b + 4624
aP:
	X = *(*float64)(unsafe.Add(a, uint32(ce)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
aR:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_convert_i32_s(cg | 24)
	goto b
aj:
	bc = base.I32_wrap_i64(cr)
	if bc&-129 != 67 {
		goto aS
	}
	if aq&127 == 67 {
		goto aT
	}
aS:
	if bc != aq {
		goto i
	}
	if base.I32_trunc_sat_f64_u(dR) != base.I32_trunc_sat_f64_u(a3) {
		goto i
	}
	goto o
aT:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gP
	ek = Fn2655(m, b+1584, b+1568)
	a = m.M
	if ek != 0 {
		goto o
	}
	goto i
I:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bX = 72
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[7]))))
	aW = bW * 12
	aG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	fB = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	if uint32(fB) <= uint32(aG) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8]))) = aG + bY
	fC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(fC+int32(uint32(aG)>>4)))) = uint8(bX)
	C = aG
aV:
	aH = an + C
	c8 = 3
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	c9 = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c9
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	bZ = b + 480
	j = *(*float64)(unsafe.Add(a, uint32(bZ)))
	db = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	dc = db + -1
	if uint64(c8) < uint64(dc) {
		goto u
	}
	switch base.I32_wrap_i64(dc) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto aW
	}
	dd = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dd) {
		goto aX
	}
	de = dd
aY:
	aK = de
J:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = fH + C
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	if aK == 0 {
		goto aZ
	}
	dg = aK
a0:
	*(*int64)(unsafe.Add(a, uint32(b3+fG)+16)) = dg
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j3
	b4 = b + 464
	k = *(*float64)(unsafe.Add(a, uint32(b4)))
	dh = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	di = dh + -1
	if 3 < uint64(di) {
		goto v
	}
	switch base.I32_wrap_i64(di) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto a1
	}
	dj = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dj) {
		goto a2
	}
	dk = dj
a3:
	aL = dk
K:
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = fK + C
	*(*int32)(unsafe.Add(a, uint32(b8))) = 2
	if aL == 0 {
		goto a4
	}
	dm = aL
a5:
	*(*int64)(unsafe.Add(a, uint32(b8+8)+16)) = dm
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dn
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dn
	b9 = b + 448
	l = *(*float64)(unsafe.Add(a, uint32(b9)))
	dp = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	dq = dp + -1
	if 3 < uint64(dq) {
		goto w
	}
	switch base.I32_wrap_i64(dq) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto a6
	}
	dr = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dr) {
		goto a7
	}
	ds = dr
a8:
	aM = ds
L:
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = fN + C
	*(*int32)(unsafe.Add(a, uint32(cd))) = 3
	if aM == 0 {
		goto a9
	}
	du = aM
ba:
	*(*int64)(unsafe.Add(a, uint32(cd+16)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(aH))) = 3
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = A
	dv = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dv
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(C)
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dx
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j4
	Fn840(m, b+4624, b+432, b+416, b+400, b+384)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dz
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	Fn1108(m, l4, b+368, b+352, b+336, b+320)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	goto b
c:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j1
	goto I
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4642648265865560064
	goto c
aI:
	Fn2562(m, 42, 67664)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2562(m, 42, 67664)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn2562(m, 42, 67664)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn2562(m, 42, 67664)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn2562(m, 42, 67664)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if Y != 33 {
		goto be
	}
	iS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iT
	N = b + 2192
	e6 = 0
	e7 = m.G0
	e = e7 - 48
	m.G0 = e
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	lw = *(*float64)(unsafe.Add(a, uint32(b+768)))
	aU = bD + base.I32_trunc_sat_f64_u(lw)
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e8 == e6 {
		goto bf
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if e9 != 0 {
		goto bg
	}
bf:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cL
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cL
j:
	cN = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cN
	iU = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iU
	bE = base.I32_wrap_i64(cN)
	if bE == 33 {
		goto bh
	}
	if bE != 6 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(N))) = 4665131079630323712
N:
	m.G0 = e + 48
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iY
	fb = Fn2654(m, b+752, 7664, 6)
	a = m.M
	dX = base.F64_convert_i32_s(fb)
bj:
	if base.F64_eq(dX, float64(0)) != 0 {
		goto x
	}
	cO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cO
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cO
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i0
	af = b + 736
	O = b + 720
	fc = m.G0
	t = fc - 32
	m.G0 = t
	cQ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if cQ != 1 {
		goto bk
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	ly = *(*float64)(unsafe.Add(a, uint32(af)))
	lz = *(*float64)(unsafe.Add(a, uint32(O)))
	az = base.B2i32(i1 == 1) & base.F64_eq(ly, lz)
y:
	m.G0 = t + 32
	if az != 0 {
		goto x
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i7
	Fn2673(m, b+2496, b+704, 68344, 1121984)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	lC = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = lC
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cR
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ja
	ag = b + 688
	P = b + 672
	ff = m.G0
	u = ff - 32
	m.G0 = u
	cS = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if cS != 1 {
		goto bl
	}
	jb = *(*int64)(unsafe.Add(a, uint32(P)+8))
	lD = *(*float64)(unsafe.Add(a, uint32(ag)))
	lE = *(*float64)(unsafe.Add(a, uint32(P)))
	aA = base.B2i32(jb == 1) & base.F64_eq(lD, lE)
z:
	m.G0 = u + 32
	if aA != 0 {
		goto bm
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	lH = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = lH
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cT
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ji
	ah = b + 656
	Q = b + 640
	fh = m.G0
	v = fh - 32
	m.G0 = v
	cU = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if cU != 1 {
		goto bn
	}
	jj = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	lI = *(*float64)(unsafe.Add(a, uint32(ah)))
	lJ = *(*float64)(unsafe.Add(a, uint32(Q)))
	aB = base.B2i32(jj == 1) & base.F64_eq(lI, lJ)
A:
	m.G0 = v + 32
	if aB != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	lM = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = lM
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cV
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cV
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jq
	ai = b + 624
	R = b + 608
	fj = m.G0
	w = fj - 32
	m.G0 = w
	cW = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if cW != 1 {
		goto bp
	}
	jr = *(*int64)(unsafe.Add(a, uint32(R)+8))
	lN = *(*float64)(unsafe.Add(a, uint32(ai)))
	lO = *(*float64)(unsafe.Add(a, uint32(R)))
	aC = base.B2i32(jr == 1) & base.F64_eq(lN, lO)
B:
	m.G0 = w + 32
	if aC != 0 {
		goto bq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	lR = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = lR
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cX
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jy
	aj = b + 592
	S = b + 576
	fl = m.G0
	x = fl - 32
	m.G0 = x
	cY = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if cY != 1 {
		goto br
	}
	jz = *(*int64)(unsafe.Add(a, uint32(S)+8))
	lS = *(*float64)(unsafe.Add(a, uint32(aj)))
	lT = *(*float64)(unsafe.Add(a, uint32(S)))
	aD = base.B2i32(jz == 1) & base.F64_eq(lS, lT)
C:
	m.G0 = x + 32
	if aD != 0 {
		goto bs
	}
	lW = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = lW
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cZ
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cZ
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jG
	ak = b + 560
	T = b + 544
	fn = m.G0
	y = fn - 32
	m.G0 = y
	c0 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if c0 != 1 {
		goto bt
	}
	jH = *(*int64)(unsafe.Add(a, uint32(T)+8))
	lX = *(*float64)(unsafe.Add(a, uint32(ak)))
	lY = *(*float64)(unsafe.Add(a, uint32(T)))
	aE = base.B2i32(jH == 1) & base.F64_eq(lX, lY)
D:
	m.G0 = y + 32
	if aE == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4625196817309499392
	goto b
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		br = 0
		goto bu
	}
	dU = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), dU)), V)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bv
	}
	dV = a5
bw:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dV))
bu:
	bs = br
	goto aw
ap:
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cF
	cG = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cG
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ic
	Fn818(m, l2, l1, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	id = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = id
	lt = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = lt
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eG == 0 {
		goto bb
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ii
	Fn1576(m, b+2480, b+1104, 87752, b+1088, 1121624, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = im
	Fn1576(m, b+2464, b+1072, 87920, b+1056, 1121696, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
	goto d
an:
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cD
	cE = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cE
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hV
	Fn818(m, l2, l1, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hW
	ls = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ls
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eC == 0 {
		goto bc
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h0
	Fn1576(m, b+2480, b+1264, 87752, b+1248, 1121480, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h4
	Fn1576(m, b+2464, b+1232, 87920, b+1216, 1121552, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h6
	goto d
al:
	hx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if hx == 1 {
		bo = l6
		goto bx
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hz
	Fn1125(m, b+4624, b+1504)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bo = b + 4624
bx:
	W = *(*float64)(unsafe.Add(a, uint32(bo)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
bz:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(bq | 2)
	cC = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aI
	hA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aI
	Fn818(m, l2, l1, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hF
	lr = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = lr
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ey == 0 {
		goto bd
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hJ
	Fn1576(m, b+2432, b+1424, 87752, b+1408, 1121336, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hN
	Fn1576(m, b+4624, b+1392, 87920, b+1376, 1121408, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hP
	goto d
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	be = base.I32_wrap_i64(ct)
	if be&-129 != 67 {
		goto bA
	}
	if bd&-129 == 67 {
		gU = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = gU
		gV = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = gV
		gW = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(n))) = gW
		gX = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = gX
		em = Fn2655(m, n+16, n)
		a = m.M
		ar = em
		goto p
	}
bA:
	if be != bd {
		ar = 0
		goto p
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(Z)))
	k6 = *(*float64)(unsafe.Add(a, uint32(H)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(k5) == base.I32_trunc_sat_f64_u(k6))
	goto p
am:
	bf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bg = base.I32_wrap_i64(cv)
	if bg&-129 != 67 {
		goto bB
	}
	if bf&-129 == 67 {
		g2 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = g2
		g3 = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = g3
		g4 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(o))) = g4
		g5 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = g5
		eo = Fn2655(m, o+16, o)
		a = m.M
		as = eo
		goto q
	}
bB:
	if bg != bf {
		as = 0
		goto q
	}
	la = *(*float64)(unsafe.Add(a, uint32(aa)))
	lb = *(*float64)(unsafe.Add(a, uint32(I)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(la) == base.I32_trunc_sat_f64_u(lb))
	goto q
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bi = base.I32_wrap_i64(cx)
	if bi&-129 != 67 {
		goto bC
	}
	if bh&-129 == 67 {
		ha = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = hb
		hc = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(p))) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = hd
		eq = Fn2655(m, p+16, p)
		a = m.M
		at = eq
		goto r
	}
bC:
	if bi != bh {
		at = 0
		goto r
	}
	lf = *(*float64)(unsafe.Add(a, uint32(ab)))
	lg = *(*float64)(unsafe.Add(a, uint32(J)))
	at = base.B2i32(base.I32_trunc_sat_f64_u(lf) == base.I32_trunc_sat_f64_u(lg))
	goto r
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bk = base.I32_wrap_i64(cz)
	if bk&-129 != 67 {
		goto bD
	}
	if bj&-129 == 67 {
		hi = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = hj
		hk = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(q))) = hk
		hl = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = hl
		es = Fn2655(m, q+16, q)
		a = m.M
		au = es
		goto s
	}
bD:
	if bk != bj {
		au = 0
		goto s
	}
	lk = *(*float64)(unsafe.Add(a, uint32(ac)))
	ll = *(*float64)(unsafe.Add(a, uint32(K)))
	au = base.B2i32(base.I32_trunc_sat_f64_u(lk) == base.I32_trunc_sat_f64_u(ll))
	goto s
as:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bm = base.I32_wrap_i64(cB)
	if bm&-129 != 67 {
		goto bE
	}
	if bl&-129 == 67 {
		hq = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(r))) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = ht
		eu = Fn2655(m, r+16, r)
		a = m.M
		av = eu
		goto t
	}
bE:
	if bm != bl {
		av = 0
		goto t
	}
	lp = *(*float64)(unsafe.Add(a, uint32(ad)))
	lq = *(*float64)(unsafe.Add(a, uint32(L)))
	av = base.B2i32(base.I32_trunc_sat_f64_u(lp) == base.I32_trunc_sat_f64_u(lq))
	goto t
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		bp = 0
		goto bF
	}
	dS = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), dS)), W)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto bG
	}
	dT = a4
bH:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dT))
bF:
	bq = bp
	goto bz
bG:
	dT = base.F64_add(a4, dS)
	goto bH
bv:
	dV = base.F64_add(a5, dU)
	goto bw
ay:
	eR = Fn2564(m, bv, 7)
	a = m.M
	ax = eR
	goto az
aA:
	by = bw
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(bz)
	goto aH
be:
	if 2 < uint32(Y&-5) {
		goto bI
	}
	dW = float64(0)
bJ:
	dX = dW
	goto bj
bg:
	fa = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	E = *(*int64)(unsafe.Add(a, uint32(bD+fa)))
	if E == 0 {
		cM = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cM
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cM
		goto j
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
		goto j
	}
	if E&4398046511104 != 0 {
		Fn2543(m, e+32, E)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto j
bi:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(N))) = 4665148671816368128
	goto N
bh:
	iV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = iW
	Fn1236(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	lx = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lx))
	goto N
bI:
	dW = float64(1)
	goto bJ
x:
	c1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c1
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4628855992006737920
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c1
	jM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jN
	al = b + 528
	U = b + 512
	fp = m.G0
	z = fp - 32
	m.G0 = z
	c4 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if c4 != c2 {
		goto bK
	}
	jO = *(*int64)(unsafe.Add(a, uint32(U)+8))
	l9 = *(*float64)(unsafe.Add(a, uint32(al)))
	ma = *(*float64)(unsafe.Add(a, uint32(U)))
	aF = base.B2i32(jO == 1) & base.F64_eq(l9, ma)
E:
	m.G0 = z + 32
	if aF == 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4657935875538157568
	goto I
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bG = base.I32_wrap_i64(cQ)
	if bG&-129 != 67 {
		goto bM
	}
	if bF&-129 == 67 {
		i2 = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = i2
		i3 = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = i3
		i4 = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(t))) = i4
		i5 = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = i5
		fd = Fn2655(m, t+16, t)
		a = m.M
		az = fd
		goto y
	}
bM:
	if bG != bF {
		az = 0
		goto y
	}
	lA = *(*float64)(unsafe.Add(a, uint32(af)))
	lB = *(*float64)(unsafe.Add(a, uint32(O)))
	az = base.B2i32(base.I32_trunc_sat_f64_u(lA) == base.I32_trunc_sat_f64_u(lB))
	goto y
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4624070917402656768
	goto b
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4622382067542392832
	goto b
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4621256167635550208
	goto b
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4621819117588971520
	goto b
bl:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bI = base.I32_wrap_i64(cS)
	if bI&-129 != 67 {
		goto bN
	}
	if bH&-129 == 67 {
		jc = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = jc
		jd = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = jd
		je = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(u))) = je
		jf = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = jf
		fg = Fn2655(m, u+16, u)
		a = m.M
		aA = fg
		goto z
	}
bN:
	if bI != bH {
		aA = 0
		goto z
	}
	lF = *(*float64)(unsafe.Add(a, uint32(ag)))
	lG = *(*float64)(unsafe.Add(a, uint32(P)))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(lF) == base.I32_trunc_sat_f64_u(lG))
	goto z
bn:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bK = base.I32_wrap_i64(cU)
	if bK&-129 != 67 {
		goto bO
	}
	if bJ&-129 == 67 {
		jk = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = jk
		jl = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(v))) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = jn
		fi = Fn2655(m, v+16, v)
		a = m.M
		aB = fi
		goto A
	}
bO:
	if bK != bJ {
		aB = 0
		goto A
	}
	lK = *(*float64)(unsafe.Add(a, uint32(ah)))
	lL = *(*float64)(unsafe.Add(a, uint32(Q)))
	aB = base.B2i32(base.I32_trunc_sat_f64_u(lK) == base.I32_trunc_sat_f64_u(lL))
	goto A
bp:
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bM = base.I32_wrap_i64(cW)
	if bM&-129 != 67 {
		goto bP
	}
	if bL&-129 == 67 {
		js = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = js
		jt = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = jt
		ju = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(w))) = ju
		jv = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = jv
		fk = Fn2655(m, w+16, w)
		a = m.M
		aC = fk
		goto B
	}
bP:
	if bM != bL {
		aC = 0
		goto B
	}
	lP = *(*float64)(unsafe.Add(a, uint32(ai)))
	lQ = *(*float64)(unsafe.Add(a, uint32(R)))
	aC = base.B2i32(base.I32_trunc_sat_f64_u(lP) == base.I32_trunc_sat_f64_u(lQ))
	goto B
br:
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bO = base.I32_wrap_i64(cY)
	if bO&-129 != 67 {
		goto bQ
	}
	if bN&-129 == 67 {
		jA = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = jA
		jB = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = jB
		jC = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(x))) = jC
		jD = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = jD
		fm = Fn2655(m, x+16, x)
		a = m.M
		aD = fm
		goto C
	}
bQ:
	if bO != bN {
		aD = 0
		goto C
	}
	lU = *(*float64)(unsafe.Add(a, uint32(aj)))
	lV = *(*float64)(unsafe.Add(a, uint32(S)))
	aD = base.B2i32(base.I32_trunc_sat_f64_u(lU) == base.I32_trunc_sat_f64_u(lV))
	goto C
bt:
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bQ = base.I32_wrap_i64(c0)
	if bQ&-129 != 67 {
		goto bR
	}
	if bP&-129 == 67 {
		jI = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = jI
		jJ = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = jJ
		jK = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(y))) = jK
		jL = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = jL
		fo = Fn2655(m, y+16, y)
		a = m.M
		aE = fo
		goto D
	}
bR:
	if bQ != bP {
		aE = 0
		goto D
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(ak)))
	l8 = *(*float64)(unsafe.Add(a, uint32(T)))
	aE = base.B2i32(base.I32_trunc_sat_f64_u(lZ) == base.I32_trunc_sat_f64_u(l8))
	goto D
bL:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch bT {
	case 0:
		goto bS
	case 1:
		goto bT
	case 2:
		goto bU
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto bV
	case 5:
		goto bW
	case 6:
		goto bX
	case 33:
		goto bY
	case 67:
		goto M
	default:
	}
	if bT == 195 {
		goto M
	}
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4665148671816368128
	goto c
bK:
	bR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bS = base.I32_wrap_i64(c4)
	if bS&-129 != 67 {
		goto bZ
	}
	if bR&-129 == 67 {
		jP = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = jP
		jQ = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = jQ
		jR = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(z))) = jR
		jS = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = jS
		fq = Fn2655(m, z+16, z)
		a = m.M
		aF = fq
		goto E
	}
bZ:
	if bS != bR {
		aF = 0
		goto E
	}
	mb = *(*float64)(unsafe.Add(a, uint32(al)))
	mc = *(*float64)(unsafe.Add(a, uint32(U)))
	aF = base.B2i32(base.I32_trunc_sat_f64_u(mb) == base.I32_trunc_sat_f64_u(mc))
	goto E
bY:
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jU
	fr = 0
	fs = m.G0
	f = fs - 48
	m.G0 = f
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	md = *(*float64)(unsafe.Add(a, uint32(b+496)))
	aV = bU + base.I32_trunc_sat_f64_u(md)
	ft = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ft == fr {
		goto b0
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if fu != 0 {
		goto b1
	}
b0:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = c5
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c5
k:
	c7 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c7
	jV = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = jV
	bV = base.I32_wrap_i64(c7)
	if bV == 33 {
		goto b2
	}
	if bV != 6 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4665131079630323712
O:
	m.G0 = f + 48
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jZ
	goto c
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4679414835186761728
	goto c
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4665131079630323712
	goto c
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4657900691166068736
	goto c
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4679413735675133952
	goto c
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4658340495817179136
	goto c
b1:
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	F = *(*int64)(unsafe.Add(a, uint32(bU+fv)))
	if F == 0 {
		c6 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = c6
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = c6
		goto k
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = F
		goto k
	}
	if F&4398046511104 != 0 {
		Fn2543(m, f+32, F)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto k
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4665148671816368128
	goto O
b2:
	jW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jX
	Fn1236(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 195
	me = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(me))
	goto O
aU:
	fD = Fn2564(m, bY, bX)
	a = m.M
	C = fD
	goto aV
u:
	aK = db<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto J
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto u
	}
b4:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b5:
	aK = base.I64_extend_i32_u(b2) | -2212217395085312
	goto J
aX:
	de = 9221120237041090560
	goto aY
P:
	fE = 0
	b0 = Fn2542(m, fE, 4)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = b0 + fF
	df = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(j, float64(0))
	if uint64(df) < 4294967296 {
		goto b6
	}
	b1 = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = b1
	b2 = b0
	goto b5
b6:
	b1 = 1
	goto b7
aZ:
	dg = -2243003720663040
	goto a0
v:
	aL = dh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto K
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto v
	}
b8:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	b7 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
b9:
	aL = base.I64_extend_i32_u(b7) | -2212217395085312
	goto K
a2:
	dk = 9221120237041090560
	goto a3
Q:
	fI = 0
	b5 = Fn2542(m, fI, 4)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = b5 + fJ
	dl = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(k, float64(0))
	if uint64(dl) < 4294967296 {
		goto ca
	}
	b6 = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b6
	b7 = b5
	goto b9
ca:
	b6 = 1
	goto cb
a4:
	dm = -2243003720663040
	goto a5
w:
	aM = dp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto L
a6:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto w
	}
cc:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	cc = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cd:
	aM = base.I64_extend_i32_u(cc) | -2212217395085312
	goto L
a7:
	ds = 9221120237041090560
	goto a8
R:
	fL = 0
	ca = Fn2542(m, fL, 4)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = ca + fM
	dt = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(l, float64(0))
	if uint64(dt) < 4294967296 {
		goto ce
	}
	cb = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cb
	cc = ca
	goto cd
ce:
	cb = 1
	goto cf
a9:
	du = -2243003720663040
	goto ba
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		cf = 0
		goto cg
	}
	dY = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), dY)), X)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto ch
	}
	dZ = a6
ci:
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dZ))
cg:
	cg = cf
	goto aR
ch:
	dZ = base.F64_add(a6, dY)
	goto ci
aa:
	Fn2562(m, 42, 67664)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2562(m, 42, 67664)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1005(m *base.Module) {
	a := m.M
	var c, aT, aU, aV, aW, aX, aY, aZ, H, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, I, a8, a9, gJ, gK, gL, ba, bb, bc, bd, be, bf, bg, bh, J int64
	var bi, bj, bk, bl, bm, bn, bo, bp, K, bq, br, bs, bt, bu, bv, bw int64
	var bx, L, by, bz, gM, gN, gO, bA, bB, bC, bD, bE, bF, bG, N, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, O, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var P, bX, bY, bZ, b0, b1, b2, b3, b4, Q, b5, b6, gP, gQ, gR, b7 int64
	var b8, b9, ca, cb, cc, cd, R, ce, cf, cg, ch, ci, cj, ck, cl, S int64
	var cm, cn, co, cp, cq, cr, cs, ct, T, cu, cv, cw, cx, cy, cz, cA int64
	var cB, U, cC, cD, cE, cF, cG, cH, cI, cJ, V, cK, cL, gS, gT, gU int64
	var cM, cN, cO, cP, cQ, cR, cS, W, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var X, c1, c2, gV, gW, gX, c3, c4, gY, gZ, c5, c6, g0, g1, g2, g3 int64
	var g4, g5, c7, g6, g7, g8, g9, ha, c8, c9, hb, hc, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, hd, he, hf, hg, dk, dl, hh, hi, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, hj, hk, hl, hm, dw, dx, hn, ho int64
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, hp, hq, dK, dL int64
	var hr, hs, dM, dN, ht, hu, hv, hw, dO, hx, dP, Y, dQ, hy, hz, dR int64
	var dS, hA, hB, hC, hD, hE, hF, dT, dU, hG, hH, hI, hJ, hK, hL, dV int64
	var dW, hM, hN, hO, hP, hQ, hR, dX, dY, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, dZ, x, d0, d1, h2, d2, h3, h4, h5, d3, d4, h6, h7 int64
	var h8, h9, d5, ia, ib, d6, d7, d8, d9, ea, eb, ic, id, ie, ig, ih int64
	var ii, ij, ik, il, im, in, io, ip, iq, ec, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, ed, ee, ef, eg, iD, iE, eh, ei, ej, ek int64
	var iF, iG, el, em, iH, iI, iJ, iK, iL, iM, en, eo, ep, iN, iO, iP int64
	var iQ, iR, eq, er, iS, iT, iU, iV, iW, iX, iY, iZ, es, et, i0, i1 int64
	var i2, i3, eu, ev, i4, i5, i6, i7, i8, i9, ja, jb, ew, ex, jc, jd int64
	var je, jf, jg, jh, ey, ez, ji, jj, eA, eB, eC, jk, jl, eD, eE, eF int64
	var eG, jm, jn int64
	var jo, b, eH, eI, ar, Z, jp, jq, jr, js, aa, jt, eJ, ju, eK, jv int32
	var A, eL, eM, eN, as, ab, jw, jx, jy, B, ac, eO, jz, eP, jA, at int32
	var eQ, eR, jB, jC, eS, eT, jD, eU, jE, au, eV, eW, jF, eX, jG, eY int32
	var eZ, e0, av, ad, jH, jI, jJ, y, ae, e1, jK, e2, jL, aw, e3, e4 int32
	var jM, jN, e5, e6, jO, e7, jP, ax, e8, e9, jQ, fa, fb, jR, fc, jS int32
	var ay, fd, fe, jT, ff, jU, fg, fh, fi, az, af, jV, jW, jX, w, ag int32
	var fj, jY, fk, jZ, aA, fl, fm, j0, j1, fn, fo, j2, fp, j3, aB, fq int32
	var fr, j4, fs, ft, j5, fu, j6, aC, fv, fw, j7, fx, fy, j8, fz, j9 int32
	var aD, fA, fB, ka, fC, kb, fD, fE, fF, aE, ah, kc, kd, ke, d, ai int32
	var fG, kf, fH, kg, aF, fI, fJ, kh, ki, fK, fL, kj, fM, kk, aG, fN int32
	var fO, kl, fP, fQ, km, fR, kn, aH, fS, fT, ko, fU, fV, kp, fW, kq int32
	var aI, fX, fY, kr, fZ, f0, ks, f1, kt, aJ, f2, f3, ku, f4, kv, f5 int32
	var f6, f7, aK, aj, kw, kx, ky, C, ak, f8, kz, f9, kA, aL, ga, gb int32
	var kB, kC, gc, gd, kD, ge, kE, aM, gf, gg, kF, gh, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var gi, gj, aN, al, k0, k1, k2, k3, D, gk, k4, am, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, aO, z, lz, e, gl, aP int32
	var lA, lB, lC, lD, lE, lF, an, lG, E, lH, aQ, lI, lJ, lK, lL, lM int32
	var ao, lN, F, lO, aR, lP, lQ, lR, lS, lT, lU, lV, lW, lX, gm, ap int32
	var gn, lY, gp, lZ, l0, l1, l2, l3, gq, gr, l4, gs, l5, gt, gu, l6 int32
	var gv, l7, l8, l9, ma, mb, mc, md, gw, gx, me, gy, mf, mg, mh, aq int32
	var mi, G, mj, aS, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v float64
	var gz, gA, gB, mx, gC, gD, gE, gF, gG, gH, gI float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = kH, kI, kT, kU, lc, ld, lE, lF, lK, lL, lR, lS, l9, ma
	c = 0
	jo = m.G0
	b = jo - 2928
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH<<1)+uint32(_consts[7]))))
	ar = eH * 12
	Z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	jp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	if uint32(jp) <= uint32(Z) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8]))) = Z + eI
	jq = *(*int32)(unsafe.Add(a, _consts[10]))
	jr = 37
	*(*uint8)(unsafe.Add(a, uint32(jq+int32(uint32(Z)>>4)))) = uint8(jr)
	aa = Z
ac:
	jt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jt+aa))) = 0
	eJ = 0
	ju = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = ju + aa + eJ
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eK)+16)) = uint8(eJ)
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jv+aa)+4)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	eL = 72
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(eM<<1)+uint32(_consts[7]))))
	as = eM * 12
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	jw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9])))
	if uint32(jw) <= uint32(ab) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8]))) = ab + eN
	jx = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(jx+int32(uint32(ab)>>4)))) = uint8(eL)
	B = ab
ae:
	ac = A + B
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	aT = 4679215823582134272
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aT
	eO = b + 1904
	f = *(*float64)(unsafe.Add(a, uint32(eO)))
	aV = *(*int64)(unsafe.Add(a, uint32(eO)+8))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto c
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto af
	}
	aX = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aX) {
		goto ag
	}
	aY = aX
ah:
	H = aY
s:
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
	eS = jC + B
	*(*int32)(unsafe.Add(a, uint32(eS))) = 1
	if H == 0 {
		goto ai
	}
	a0 = H
aj:
	*(*int64)(unsafe.Add(a, uint32(eS+jB)+16)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a1
	a2 = 4679225719186784256
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a1
	eT = b + 1888
	g = *(*float64)(unsafe.Add(a, uint32(eT)))
	a3 = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto d
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ak
	}
	a5 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a5) {
		goto al
	}
	a6 = a5
am:
	I = a6
t:
	jF = *(*int32)(unsafe.Add(a, _consts[1]))
	eX = jF + B
	*(*int32)(unsafe.Add(a, uint32(eX))) = 2
	if I == 0 {
		goto an
	}
	a8 = I
ao:
	*(*int64)(unsafe.Add(a, uint32(eX+8)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(B)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a9
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gJ
	Fn998(m, b+2784, b+1872)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[31])) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[32])) = gL
	eY = 72
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ<<1)+uint32(_consts[7]))))
	av = eZ * 12
	ad = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8])))
	jH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	if uint32(jH) <= uint32(ad) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8]))) = ad + e0
	jI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(ad)>>4)))) = uint8(eY)
	y = ad
aq:
	ae = A + y
	ba = 3
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	bb = 4679215823582134272
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bb
	e1 = b + 1856
	h = *(*float64)(unsafe.Add(a, uint32(e1)))
	bd = *(*int64)(unsafe.Add(a, uint32(e1)+8))
	be = bd + -1
	if uint64(ba) < uint64(be) {
		goto e
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ar
	}
	bf = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bf) {
		goto as
	}
	bg = bf
at:
	J = bg
u:
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = jN + y
	*(*int32)(unsafe.Add(a, uint32(e5))) = 1
	if J == 0 {
		goto au
	}
	bi = J
av:
	*(*int64)(unsafe.Add(a, uint32(e5+jM)+16)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bj
	bk = 4679231216744923136
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bj
	e6 = b + 1840
	i = *(*float64)(unsafe.Add(a, uint32(e6)))
	bl = *(*int64)(unsafe.Add(a, uint32(e6)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto f
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aw
	}
	bn = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bn) {
		goto ax
	}
	bo = bn
ay:
	K = bo
v:
	jQ = *(*int32)(unsafe.Add(a, _consts[1]))
	fa = jQ + y
	*(*int32)(unsafe.Add(a, uint32(fa))) = 2
	if K == 0 {
		goto az
	}
	bq = K
aA:
	*(*int64)(unsafe.Add(a, uint32(fa+8)+16)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = br
	bs = 4679232316256550912
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = br
	fb = b + 1824
	j = *(*float64)(unsafe.Add(a, uint32(fb)))
	bt = *(*int64)(unsafe.Add(a, uint32(fb)+8))
	bu = bt + -1
	if 3 < uint64(bu) {
		goto g
	}
	switch base.I32_wrap_i64(bu) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aB
	}
	bv = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bv) {
		goto aC
	}
	bw = bv
aD:
	L = bw
w:
	jT = *(*int32)(unsafe.Add(a, _consts[1]))
	ff = jT + y
	*(*int32)(unsafe.Add(a, uint32(ff))) = 3
	if L == 0 {
		goto aE
	}
	by = L
aF:
	*(*int64)(unsafe.Add(a, uint32(ff+16)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ae))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(y)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bz
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gM
	Fn998(m, b+2784, b+1808)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[33])) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[34])) = gO
	fg = 72
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(fh<<1)+uint32(_consts[7]))))
	az = fh * 12
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	jV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	if uint32(jV) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8]))) = af + fi
	jW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(af)>>4)))) = uint8(fg)
	w = af
aH:
	ag = A + w
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bA = 4679215823582134272
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bA
	fj = b + 1792
	k = *(*float64)(unsafe.Add(a, uint32(fj)))
	bC = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	bD = bC + -1
	if 3 < uint64(bD) {
		goto h
	}
	switch base.I32_wrap_i64(bD) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aI
	}
	bE = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bE) {
		goto aJ
	}
	bF = bE
aK:
	N = bF
x:
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[1]))
	fn = j1 + w
	*(*int32)(unsafe.Add(a, uint32(fn))) = 1
	if N == 0 {
		goto aL
	}
	bH = N
aM:
	*(*int64)(unsafe.Add(a, uint32(fn+j0)+16)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bI
	bJ = 4679231216744923136
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bI
	fo = b + 1776
	l = *(*float64)(unsafe.Add(a, uint32(fo)))
	bK = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	bL = bK + -1
	if 3 < uint64(bL) {
		goto i
	}
	switch base.I32_wrap_i64(bL) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aN
	}
	bM = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bM) {
		goto aO
	}
	bN = bM
aP:
	O = bN
y:
	j4 = *(*int32)(unsafe.Add(a, _consts[1]))
	fs = j4 + w
	*(*int32)(unsafe.Add(a, uint32(fs))) = 2
	if O == 0 {
		goto aQ
	}
	bP = O
aR:
	*(*int64)(unsafe.Add(a, uint32(fs+8)+16)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bQ
	bR = 4679249908442595328
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bQ
	ft = b + 1760
	n = *(*float64)(unsafe.Add(a, uint32(ft)))
	bS = *(*int64)(unsafe.Add(a, uint32(ft)+8))
	bT = bS + -1
	if 3 < uint64(bT) {
		goto j
	}
	switch base.I32_wrap_i64(bT) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aS
	}
	bU = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bU) {
		goto aT
	}
	bV = bU
aU:
	P = bV
z:
	j7 = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = j7 + w
	*(*int32)(unsafe.Add(a, uint32(fx))) = 3
	if P == 0 {
		goto aV
	}
	bX = P
aW:
	*(*int64)(unsafe.Add(a, uint32(fx+16)+16)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bY
	bZ = 4679250458198409216
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bY
	fy = b + 1744
	o = *(*float64)(unsafe.Add(a, uint32(fy)))
	b0 = *(*int64)(unsafe.Add(a, uint32(fy)+8))
	b1 = b0 + -1
	if 3 < uint64(b1) {
		goto k
	}
	switch base.I32_wrap_i64(b1) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aX
	}
	b2 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(b2) {
		goto aY
	}
	b3 = b2
aZ:
	Q = b3
A:
	ka = *(*int32)(unsafe.Add(a, _consts[1]))
	fC = ka + w
	*(*int32)(unsafe.Add(a, uint32(fC))) = 4
	if Q == 0 {
		goto a0
	}
	b5 = Q
a1:
	*(*int64)(unsafe.Add(a, uint32(fC+24)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(ag))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(w)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b6
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gP
	Fn998(m, b+2784, b+1728)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[36])) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[37])) = gR
	fD = 72
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE<<1)+uint32(_consts[7]))))
	aE = fE * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	kc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
	if uint32(kc) <= uint32(ah) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8]))) = ah + fF
	kd = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(kd+int32(uint32(ah)>>4)))) = uint8(fD)
	d = ah
a3:
	ai = A + d
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	b7 = 4679253206977478656
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b7
	fG = b + 1712
	p = *(*float64)(unsafe.Add(a, uint32(fG)))
	b9 = *(*int64)(unsafe.Add(a, uint32(fG)+8))
	ca = b9 + -1
	if 3 < uint64(ca) {
		goto l
	}
	switch base.I32_wrap_i64(ca) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a4
	}
	cb = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cb) {
		goto a5
	}
	cc = cb
a6:
	R = cc
B:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[1]))
	fK = ki + d
	*(*int32)(unsafe.Add(a, uint32(fK))) = 1
	if R == 0 {
		goto a7
	}
	ce = R
a8:
	*(*int64)(unsafe.Add(a, uint32(fK+kh)+16)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cf
	cg = 4679253756733292544
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cf
	fL = b + 1696
	q = *(*float64)(unsafe.Add(a, uint32(fL)))
	ch = *(*int64)(unsafe.Add(a, uint32(fL)+8))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto m
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a9
	}
	cj = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cj) {
		goto ba
	}
	ck = cj
bb:
	S = ck
C:
	kl = *(*int32)(unsafe.Add(a, _consts[1]))
	fP = kl + d
	*(*int32)(unsafe.Add(a, uint32(fP))) = 2
	if S == 0 {
		goto bc
	}
	cm = S
bd:
	*(*int64)(unsafe.Add(a, uint32(fP+8)+16)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cn
	co = 4679254306489106432
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cn
	fQ = b + 1680
	r = *(*float64)(unsafe.Add(a, uint32(fQ)))
	cp = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto n
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto be
	}
	cr = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cr) {
		goto bf
	}
	cs = cr
bg:
	T = cs
D:
	ko = *(*int32)(unsafe.Add(a, _consts[1]))
	fU = ko + d
	*(*int32)(unsafe.Add(a, uint32(fU))) = 3
	if T == 0 {
		goto bh
	}
	cu = T
bi:
	*(*int64)(unsafe.Add(a, uint32(fU+16)+16)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cv
	cw = 4679254856244920320
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cv
	fV = b + 1664
	s = *(*float64)(unsafe.Add(a, uint32(fV)))
	cx = *(*int64)(unsafe.Add(a, uint32(fV)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto o
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bj
	}
	cz = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cz) {
		goto bk
	}
	cA = cz
bl:
	U = cA
E:
	kr = *(*int32)(unsafe.Add(a, _consts[1]))
	fZ = kr + d
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 4
	if U == 0 {
		goto bm
	}
	cC = U
bn:
	*(*int64)(unsafe.Add(a, uint32(fZ+24)+16)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cD
	cE = 4679255406000734208
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cD
	f0 = b + 1648
	t = *(*float64)(unsafe.Add(a, uint32(f0)))
	cF = *(*int64)(unsafe.Add(a, uint32(f0)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto p
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bo
	}
	cH = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cH) {
		goto bp
	}
	cI = cH
bq:
	V = cI
F:
	ku = *(*int32)(unsafe.Add(a, _consts[1]))
	f4 = ku + d
	*(*int32)(unsafe.Add(a, uint32(f4))) = 5
	if V == 0 {
		goto br
	}
	cK = V
bs:
	*(*int64)(unsafe.Add(a, uint32(f4+32)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(ai))) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(d)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cL
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gS
	Fn998(m, b+2784, b+1632)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[38])) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[39])) = gU
	f5 = 72
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[7]))))
	aK = f6 * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8])))
	kw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	if uint32(kw) <= uint32(aj) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8]))) = aj + f7
	kx = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(kx+int32(uint32(aj)>>4)))) = uint8(f5)
	C = aj
bu:
	ak = A + C
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	cM = 4679215823582134272
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cM
	f8 = b + 1616
	u = *(*float64)(unsafe.Add(a, uint32(f8)))
	cO = *(*int64)(unsafe.Add(a, uint32(f8)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto q
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bv
	}
	cQ = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cQ) {
		goto bw
	}
	cR = cQ
bx:
	W = cR
G:
	kB = 0
	kC = *(*int32)(unsafe.Add(a, _consts[1]))
	gc = kC + C
	*(*int32)(unsafe.Add(a, uint32(gc))) = 1
	if W == 0 {
		goto by
	}
	cT = W
bz:
	*(*int64)(unsafe.Add(a, uint32(gc+kB)+16)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cU
	cV = 4679258704535617536
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cU
	gd = b + 1600
	v = *(*float64)(unsafe.Add(a, uint32(gd)))
	cW = *(*int64)(unsafe.Add(a, uint32(gd)+8))
	cX = cW + -1
	if 3 < uint64(cX) {
		goto r
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bA
	}
	cY = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cY) {
		goto bB
	}
	cZ = cY
bC:
	X = cZ
H:
	kF = *(*int32)(unsafe.Add(a, _consts[1]))
	gh = kF + C
	*(*int32)(unsafe.Add(a, uint32(gh))) = 2
	if X == 0 {
		goto bD
	}
	c1 = X
bE:
	*(*int64)(unsafe.Add(a, uint32(gh+8)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(C)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c2
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gV
	Fn998(m, b+2784, b+1584)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = 8
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[40])) = gW
	kI = 0
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[41])) = gX
	c3 = 4679262003070500864
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c4
	gY = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gY
	gZ = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gZ
	Fn1266(m, b+2912, b+1568, b+1552, 795997144)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c5
	c6 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c5
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g1
	Fn1266(m, b+2896, b+1536, b+1520, 132808088)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g2
	g3 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g5
	Fn1726(m, b+2880, b+1504, b+1488)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = Fn1369(m)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(kM)
	c7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c7
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g8
	g9 = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ha
	Fn947(m, b+2784, b+1472, b+1456, b+1440)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	c8 = 4679263102582128640
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c9
	hb = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hc
	Fn1266(m, b+2784, b+1424, b+1408, -1309052332)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = db
	dc = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = da
	Fn1266(m, b+2784, b+1392, b+1376, 132808088)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = df
	dg = 4679264202093756416
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = de
	Fn1266(m, b+2784, b+1360, b+1344, 1183039982)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dj
	hd = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hd
	he = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = di
	Fn1726(m, b+2784, b+1328, b+1312)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = 8
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[48])) = hf
	kU = 0
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[49])) = hg
	dk = 4679263102582128640
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dk
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dl
	hh = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hi
	Fn1266(m, b+2784, b+1296, b+1280, -1309052332)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dn
	do = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	Fn1266(m, b+2784, b+1264, b+1248, 132808088)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dr
	ds = 4679265851361198080
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dq
	Fn1266(m, b+2784, b+1232, b+1216, -475492168)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dv
	hj = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = du
	Fn1726(m, b+2784, b+1200, b+1184)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[50])) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[51])) = hm
	kZ = 2
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(gi<<1)+uint32(_consts[7]))))
	aN = gi * 12
	al = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9])))
	if uint32(k0) <= uint32(al) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8]))) = al + gj
	k1 = *(*int32)(unsafe.Add(a, _consts[10]))
	k2 = 72
	*(*uint8)(unsafe.Add(a, uint32(k1+int32(uint32(al)>>4)))) = uint8(k2)
	D = al
bG:
	gk = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = k4 + D
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = kZ
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = gk
	dw = 4679263102582128640
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dx
	hn = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hn
	ho = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ho
	Fn1266(m, b+2784, b+1168, b+1152, -1309052332)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dz
	dA = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dy
	Fn1266(m, b+2784, b+1136, b+1120, 132808088)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dD
	dE = 4679264202093756416
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dC
	Fn1266(m, b+2784, b+1104, b+1088, 1183039982)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dG
	k8 = 0
	Fn2639(m, D, k8, b+1072)
	a = m.M
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dI
	dJ = 4679263102582128640
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dI
	hp = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hp
	hq = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hq
	Fn1266(m, b+2864, b+1056, b+1040, -1309052332)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dK
	dL = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dK
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hs
	Fn1266(m, b+2848, b+1024, b+1008, 132808088)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dM
	dN = 4679265851361198080
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dM
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hu
	Fn1266(m, b+2832, b+992, b+976, -475492168)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hw
	Fn2639(m, D, 1, b+960)
	a = m.M
	lc = 0
	*(*float64)(unsafe.Add(a, _consts[52])) = base.F64_convert_i32_u(D)
	ld = 8
	dO = 72
	*(*int64)(unsafe.Add(a, _consts[53])) = dO
	*(*int64)(unsafe.Add(a, _consts[54])) = dO
	hx = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[55])) = hx
	dP = 4679267500628639744
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dP
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Y
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	Fn1290(m, b+2784, b+944, b+928)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[56])) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[57])) = hz
	lf = Fn1365(m)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(lf)
	lh = *(*int32)(unsafe.Add(a, _consts[58]))
	if lh == 0 {
		goto bH
	}
	dR = 4679294438663520256
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dR
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dS
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hB
	hC = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hC
	hD = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hD
	Fn1269(m, b+2784, b+912, b+896, b+880, 588181694)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hF
	lj = *(*int32)(unsafe.Add(a, _consts[60]))
	if lj != 0 {
		gz = float64(57624)
		goto bI
	}
	lk = Fn1358(m)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	gz = base.F64_convert_i32_u(lk)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gz
	lm = *(*int32)(unsafe.Add(a, _consts[58]))
	if lm == 0 {
		goto bJ
	}
	dT = 4679294988419334144
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dU
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hJ
	Fn1269(m, b+2784, b+864, b+848, b+832, 561236152)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hL
	lo = *(*int32)(unsafe.Add(a, _consts[61]))
	if lo != 0 {
		gA = float64(57632)
		goto bK
	}
	lp = Fn1352(m)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	gA = base.F64_convert_i32_u(lp)
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gA
	lr = *(*int32)(unsafe.Add(a, _consts[58]))
	if lr == 0 {
		goto bL
	}
	dV = 4679295538175148032
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dW
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hN
	hO = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hO
	hP = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hP
	Fn1269(m, b+2784, b+816, b+800, b+784, 1324961726)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hR
	lt = *(*int32)(unsafe.Add(a, _consts[62]))
	if lt != 0 {
		gB = float64(57600)
		goto bM
	}
	lu = Fn1350(m)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gB = base.F64_convert_i32_u(lu)
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gB
	lw = *(*int32)(unsafe.Add(a, _consts[58]))
	if lw == 0 {
		goto bN
	}
	dX = 4679296637686775808
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dX
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dY
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hT
	hU = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hU
	hV = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hV
	Fn1269(m, b+2784, b+768, b+752, b+736, -1711475521)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hX
	hY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hY
	hZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hZ
	Fn1624(m, b+2784, b+720)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = h1
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aO = base.I32_trunc_sat_f64_u(mx)
	z = 0
bO:
	lz = *(*int32)(unsafe.Add(a, uint32(A+aO)))
	if lz <= z {
		goto bP
	}
	e = b + 2784
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = gl + aO
	lA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(lA) <= uint32(z) {
		goto bQ
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(z) < uint32(lB) {
		goto bR
	}
bQ:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(e))) = dZ
b:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h2
	if base.I32_wrap_i64(d1) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aO)
	d2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h3
	Fn1554(m, b+2784, b+208, z)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h5
bS:
	lE = 0
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, _consts[63])) = d3
	lF = 8
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, _consts[64])) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d3
	h6 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h6
	h7 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h7
	Fn1552(m, b+2128, b+192)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h9
	an = b + 176
	lG = m.G0
	E = lG - 16
	m.G0 = E
	d5 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if 1 < uint64(d5+-1) {
		goto bT
	}
	gC = *(*float64)(unsafe.Add(a, uint32(an)))
	gD = float64(0)
	aQ = base.F64_gt(gC, gD) | base.F64_lt(gC, gD)
I:
	m.G0 = E + 16
	if aQ == 0 {
		goto bU
	}
	d6 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d7
	d8 = 4679298286954217472
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d6
	Fn1266(m, b+2784, b+160, b+144, 1389047385)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ea
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	ie = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ie
	ig = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	Fn1728(m, b+2784, b+128, b+112, b+96)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ii
bV:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iq
	ao = b + 48
	lN = m.G0
	F = lN - 16
	m.G0 = F
	ec = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if 1 < uint64(ec+-1) {
		goto bW
	}
	gE = *(*float64)(unsafe.Add(a, uint32(ao)))
	gF = float64(0)
	aR = base.F64_gt(gE, gF) | base.F64_lt(gE, gF)
J:
	m.G0 = F + 16
	if aR != 0 {
		goto bX
	}
	it = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = it
	iu = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iu
	Fn1165(m, b+2096, b+32)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iy
	Fn1176(m, b+2784, b+16, b)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
bX:
	z = z + 1
	goto bO
ab:
	js = Fn2564(m, eI, 37)
	a = m.M
	aa = js
	goto ac
ad:
	jy = Fn2564(m, eN, eL)
	a = m.M
	B = jy
	goto ae
c:
	H = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
bY:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	eR = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bZ:
	H = base.I64_extend_i32_u(eR) | -2212217395085312
	goto s
ag:
	aY = 9221120237041090560
	goto ah
K:
	jz = 0
	eP = Fn2542(m, jz, 4)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, _consts[1]))
	at = eP + jA
	aZ = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(f, float64(0))
	if uint64(aZ) < 4294967296 {
		goto b0
	}
	eQ = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eQ
	eR = eP
	goto bZ
b0:
	eQ = 1
	goto b1
ai:
	a0 = -2243003720663040
	goto aj
d:
	I = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
ak:
	if base.F64_ge(g, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
b2:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	eW = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
b3:
	I = base.I64_extend_i32_u(eW) | -2212217395085312
	goto t
al:
	a6 = 9221120237041090560
	goto am
L:
	jD = 0
	eU = Fn2542(m, jD, 4)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, _consts[1]))
	au = eU + jE
	a7 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(g, float64(0))
	if uint64(a7) < 4294967296 {
		goto b4
	}
	eV = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eV
	eW = eU
	goto b3
b4:
	eV = 1
	goto b5
an:
	a8 = -2243003720663040
	goto ao
a:
	return
ap:
	jJ = Fn2564(m, e0, eY)
	a = m.M
	y = jJ
	goto aq
e:
	J = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
ar:
	if base.F64_ge(h, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
b6:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	e4 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
b7:
	J = base.I64_extend_i32_u(e4) | -2212217395085312
	goto u
as:
	bg = 9221120237041090560
	goto at
M:
	jK = 0
	e2 = Fn2542(m, jK, 4)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = e2 + jL
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(h, float64(0))
	if uint64(bh) < 4294967296 {
		goto b8
	}
	e3 = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = e3
	e4 = e2
	goto b7
b8:
	e3 = 1
	goto b9
au:
	bi = -2243003720663040
	goto av
f:
	K = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
aw:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
ca:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	e9 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
cb:
	K = base.I64_extend_i32_u(e9) | -2212217395085312
	goto v
ax:
	bo = 9221120237041090560
	goto ay
N:
	jO = 0
	e7 = Fn2542(m, jO, 4)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = e7 + jP
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(i, float64(0))
	if uint64(bp) < 4294967296 {
		goto cc
	}
	e8 = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = e8
	e9 = e7
	goto cb
cc:
	e8 = 1
	goto cd
az:
	bq = -2243003720663040
	goto aA
g:
	L = bt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
aB:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
ce:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	fe = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cf:
	L = base.I64_extend_i32_u(fe) | -2212217395085312
	goto w
aC:
	bw = 9221120237041090560
	goto aD
O:
	jR = 0
	fc = Fn2542(m, jR, 4)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = fc + jS
	bx = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(j, float64(0))
	if uint64(bx) < 4294967296 {
		goto cg
	}
	fd = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fd
	fe = fc
	goto cf
cg:
	fd = 1
	goto ch
aE:
	by = -2243003720663040
	goto aF
aG:
	jX = Fn2564(m, fi, fg)
	a = m.M
	w = jX
	goto aH
h:
	N = bC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
aI:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
ci:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	fm = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cj:
	N = base.I64_extend_i32_u(fm) | -2212217395085312
	goto x
aJ:
	bF = 9221120237041090560
	goto aK
P:
	jY = 0
	fk = Fn2542(m, jY, 4)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = fk + jZ
	bG = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(k, float64(0))
	if uint64(bG) < 4294967296 {
		goto ck
	}
	fl = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fl
	fm = fk
	goto cj
ck:
	fl = 1
	goto cl
aL:
	bH = -2243003720663040
	goto aM
i:
	O = bK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto y
aN:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto i
	}
cm:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	fr = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cn:
	O = base.I64_extend_i32_u(fr) | -2212217395085312
	goto y
aO:
	bN = 9221120237041090560
	goto aP
Q:
	j2 = 0
	fp = Fn2542(m, j2, 4)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = fp + j3
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(l, float64(0))
	if uint64(bO) < 4294967296 {
		goto co
	}
	fq = 2
cp:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fq
	fr = fp
	goto cn
co:
	fq = 1
	goto cp
aQ:
	bP = -2243003720663040
	goto aR
j:
	P = bS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto z
aS:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cq
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
cq:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	fw = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cr:
	P = base.I64_extend_i32_u(fw) | -2212217395085312
	goto z
aT:
	bV = 9221120237041090560
	goto aU
R:
	j5 = 0
	fu = Fn2542(m, j5, 4)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = fu + j6
	bW = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(n, float64(0))
	if uint64(bW) < 4294967296 {
		goto cs
	}
	fv = 2
ct:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fv
	fw = fu
	goto cr
cs:
	fv = 1
	goto ct
aV:
	bX = -2243003720663040
	goto aW
k:
	Q = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto A
aX:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
cu:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	fB = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cv:
	Q = base.I64_extend_i32_u(fB) | -2212217395085312
	goto A
aY:
	b3 = 9221120237041090560
	goto aZ
S:
	j8 = 0
	fz = Fn2542(m, j8, 4)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = fz + j9
	b4 = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(o, float64(0))
	if uint64(b4) < 4294967296 {
		goto cw
	}
	fA = 2
cx:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = fA
	fB = fz
	goto cv
cw:
	fA = 1
	goto cx
a0:
	b5 = -2243003720663040
	goto a1
a2:
	ke = Fn2564(m, fF, fD)
	a = m.M
	d = ke
	goto a3
l:
	R = b9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto B
a4:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
cy:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	fJ = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cz:
	R = base.I64_extend_i32_u(fJ) | -2212217395085312
	goto B
a5:
	cc = 9221120237041090560
	goto a6
T:
	kf = 0
	fH = Fn2542(m, kf, 4)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = fH + kg
	cd = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(p, float64(0))
	if uint64(cd) < 4294967296 {
		goto cA
	}
	fI = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = fI
	fJ = fH
	goto cz
cA:
	fI = 1
	goto cB
a7:
	ce = -2243003720663040
	goto a8
m:
	S = ch<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto C
a9:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cC
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
cC:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	fO = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cD:
	S = base.I64_extend_i32_u(fO) | -2212217395085312
	goto C
ba:
	ck = 9221120237041090560
	goto bb
U:
	kj = 0
	fM = Fn2542(m, kj, 4)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = fM + kk
	cl = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(q, float64(0))
	if uint64(cl) < 4294967296 {
		goto cE
	}
	fN = 2
cF:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = fN
	fO = fM
	goto cD
cE:
	fN = 1
	goto cF
bc:
	cm = -2243003720663040
	goto bd
n:
	T = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto D
be:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cG
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
cG:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	fT = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cH:
	T = base.I64_extend_i32_u(fT) | -2212217395085312
	goto D
bf:
	cs = 9221120237041090560
	goto bg
V:
	km = 0
	fR = Fn2542(m, km, 4)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = fR + kn
	ct = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(r, float64(0))
	if uint64(ct) < 4294967296 {
		goto cI
	}
	fS = 2
cJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fS
	fT = fR
	goto cH
cI:
	fS = 1
	goto cJ
bh:
	cu = -2243003720663040
	goto bi
o:
	U = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto E
bj:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cK
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto o
	}
cK:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	fY = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cL:
	U = base.I64_extend_i32_u(fY) | -2212217395085312
	goto E
bk:
	cA = 9221120237041090560
	goto bl
W:
	kp = 0
	fW = Fn2542(m, kp, 4)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = fW + kq
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(s, float64(0))
	if uint64(cB) < 4294967296 {
		goto cM
	}
	fX = 2
cN:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fX
	fY = fW
	goto cL
cM:
	fX = 1
	goto cN
bm:
	cC = -2243003720663040
	goto bn
p:
	V = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto F
bo:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto p
	}
cO:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	f3 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cP:
	V = base.I64_extend_i32_u(f3) | -2212217395085312
	goto F
bp:
	cI = 9221120237041090560
	goto bq
X:
	ks = 0
	f1 = Fn2542(m, ks, 4)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = f1 + kt
	cJ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(t, float64(0))
	if uint64(cJ) < 4294967296 {
		goto cQ
	}
	f2 = 2
cR:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f2
	f3 = f1
	goto cP
cQ:
	f2 = 1
	goto cR
br:
	cK = -2243003720663040
	goto bs
bt:
	ky = Fn2564(m, f7, f5)
	a = m.M
	C = ky
	goto bu
q:
	W = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto G
bv:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cS
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto q
	}
cS:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	gb = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cT:
	W = base.I64_extend_i32_u(gb) | -2212217395085312
	goto G
bw:
	cR = 9221120237041090560
	goto bx
Y:
	kz = 0
	f9 = Fn2542(m, kz, 4)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = f9 + kA
	cS = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(u, float64(0))
	if uint64(cS) < 4294967296 {
		goto cU
	}
	ga = 2
cV:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ga
	gb = f9
	goto cT
cU:
	ga = 1
	goto cV
by:
	cT = -2243003720663040
	goto bz
r:
	X = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto H
bA:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cW
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto r
	}
cW:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	gg = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
cX:
	X = base.I64_extend_i32_u(gg) | -2212217395085312
	goto H
bB:
	cZ = 9221120237041090560
	goto bC
Z:
	kD = 0
	ge = Fn2542(m, kD, 4)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = ge + kE
	c0 = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(v, float64(0))
	if uint64(c0) < 4294967296 {
		goto cY
	}
	gf = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = gf
	gg = ge
	goto cX
cY:
	gf = 1
	goto cZ
bD:
	c1 = -2243003720663040
	goto bE
bF:
	k3 = Fn2564(m, gj, 72)
	a = m.M
	D = k3
	goto bG
c0:
	Fn2562(m, 42, 64200)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn2562(m, 42, 64200)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn2562(m, 42, 64200)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn2562(m, 42, 64200)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	Fn2562(m, 42, 64200)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn2562(m, 42, 64200)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn2562(m, 42, 64200)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn2562(m, 42, 64200)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn2562(m, 42, 64200)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn2562(m, 42, 64200)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn2562(m, 42, 64200)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	lR = 0
	iz = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iz
	lS = 8
	iA = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iA
	iB = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iB
	iC = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iC
	Fn1260(m, b+2784, b+704, b+688)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, _consts[58]))
	if lU == 0 {
		goto c6
	}
	ed = 4679030006117040128
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ef
	eg = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eg
	Fn1269(m, b+2784, b+672, b+656, b+640, -199021106)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iE
	lW = *(*int32)(unsafe.Add(a, _consts[58]))
	if lW == 0 {
		goto c5
	}
	eh = 4679253756733292544
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	Fn1269(m, b+2784, b+624, b+608, b+592, -1368812677)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	gm = 0
	iF = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iF
	iG = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iG
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	gn = Fn2542(m, gm, 6)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[1]))
	gp = gn + lY
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = gm
	*(*int32)(unsafe.Add(a, uint32(gp))) = ap + 60
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gn)
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if lZ == 0 {
		goto c4
	}
	el = 4679298836710031360
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = el
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = em
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = em
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iK
	Fn1269(m, b+2784, b+576, b+560, b+544, 492411378)
	a = m.M
	l0 = m.ExcPending
	if l0 != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iM
	l1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if l1 != 0 {
		gG = float64(57632)
		goto c7
	}
	l2 = Fn1352(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	gG = base.F64_convert_i32_u(l2)
c7:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gG
	gq = 0
	gr = Fn2542(m, gq, 6)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, _consts[1]))
	gs = gr + l4
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gs))) = ap + 61
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gr)
	en = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = en
	eo = 4679300485977473024
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eo
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = en
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iP
	Fn1269(m, b+2784, b+528, b+512, b+496, -723495549)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	gt = 0
	iQ = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iR
	gu = Fn2542(m, gt, 6)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = gu + l6
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap + 62
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gu)
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if l7 == 0 {
		goto c3
	}
	eq = 4679302135244914688
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eq
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = er
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = er
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iV
	Fn1269(m, b+2784, b+480, b+464, b+448, 280507039)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iX
	l9 = 0
	iY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iY
	ma = 8
	iZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iZ
	es = 4679304334268170240
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = es
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = et
	i0 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i1
	Fn1266(m, b+2784, b+432, b+416, 1079421440)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = i3
	mc = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if mc == 0 {
		goto c2
	}
	eu = 4679303234756542464
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eu
	ev = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ev
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ev
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i7
	Fn1269(m, b+2784, b+400, b+384, b+368, 156637649)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = i9
	gw = 0
	ja = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jb
	gx = Fn2542(m, gw, 6)
	a = m.M
	me = *(*int32)(unsafe.Add(a, _consts[1]))
	gy = gx + me
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(gy))) = ap + 63
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gx)
	mf = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if mf == 0 {
		goto c1
	}
	ew = 4679304884023984128
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ew
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ex
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	je = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jf
	Fn1269(m, b+2784, b+352, b+336, b+320, 2022770350)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jh
	ey = 4679305983535611904
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ey
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ez
	ji = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ji
	jj = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jj
	Fn1266(m, b+2784, b+304, b+288, 740530769)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eA
	aq = b + 272
	mi = m.G0
	G = mi - 16
	m.G0 = G
	eC = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if 1 < uint64(eC+-1) {
		goto c8
	}
	gH = *(*float64)(unsafe.Add(a, uint32(aq)))
	gI = float64(0)
	aS = base.F64_gt(gH, gI) | base.F64_lt(gH, gI)
aa:
	m.G0 = G + 16
	if aS == 0 {
		goto c9
	}
	mk = *(*int32)(unsafe.Add(a, _consts[58]))
	if mk == 0 {
		goto c0
	}
	eD = 4679307083047239680
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eD
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eE
	eF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eF
	eG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	jm = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jm
	jn = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jn
	Fn1269(m, b+2784, b+256, b+240, b+224, 1387444787)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
c9:
	m.G0 = b + 2928
	return
bR:
	lC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = *(*int64)(unsafe.Add(a, uint32(gl+lC+z<<3)))
	if x == 0 {
		d0 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = d0
		*(*int64)(unsafe.Add(a, uint32(e))) = d0
		goto b
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = x
		goto b
	}
	if x&4398046511104 != 0 {
		Fn2543(m, e, x)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto b
bU:
	lK = 0
	ij = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	lL = 8
	ik = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	im = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	Fn1590(m, b+2784, b+80, b+64)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = io
	goto bV
bT:
	if base.B2i32(d5 == 0) != 0 {
		aQ = 0
		goto I
	}
	ia = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ib
	lH = Fn2548(m, E)
	a = m.M
	aQ = lH
	goto I
bW:
	if base.B2i32(ec == 0) != 0 {
		aR = 0
		goto J
	}
	ir = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(F))) = is
	lO = Fn2548(m, F)
	a = m.M
	aR = lO
	goto J
c8:
	if base.B2i32(eC == 0) != 0 {
		aS = 0
		goto aa
	}
	jk = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(G))) = jl
	mj = Fn2548(m, G)
	a = m.M
	aS = mj
	goto aa
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, k, bw, eT, eU, bx, eV, eW, by, eX, eY, eZ, e0, e1, e2, ay int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, bz, bA, fk, fl, fm, fn, bB, fo, fp, fq, fr, fs, ft, az, fu int64
	var bC, fv, fw, bD, bE, bF, fx, fy, bG, fz, fA, aA, fB, fC, fD, bH int64
	var e, bI, fE, fF, fG, fH, bJ, bK, fI, fJ, bL, fK, fL, bM, fM, fN int64
	var fO, fP, fQ, bN, fR, fS, fT, bO, fU, fV, fW, fX, fY, fZ, f0, aB int64
	var f1, f2, z, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, bP, bQ, bR, bS, gh, gi, gj, gk, bT, bU, gl, gm, bV, gn, gp int64
	var bW, gq, gr, gs, gt, gu, bX, gv, gw, aC, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, aD, gJ, aE, gK, gL, bY, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, bZ, gV, gW, gX, gY, gZ, g0, g1, g2, b0, g3 int64
	var g4, b1, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, aF, hf, hg, hh int64
	var hi int64
	var hj, b, f, n, d, i, U, aG, aH, p, b2, b3, b4, b5, V, b6 int32
	var hk, hl, b7, b8, A, aI, hm, b9, hn, ca, aJ, aK, W, cb, cc, cd int32
	var X, aL, Y, ho, ce, B, cf, cg, hp, ch, ci, hq, cj, aM, hr, hs int32
	var ck, aN, cl, cm, C, cn, ht, hu, aO, aP, aQ, hv, co, hw, q, hx int32
	var cp, cq, hy, hz, hA, Z, aR, hB, hC, cr, cs, ct, cu, cv, aa, hD int32
	var aS, aT, hE, cw, cx, hF, ab, cy, hG, cz, cA, hH, cB, aU, D, hI int32
	var cC, aV, cD, hJ, cE, E, hK, cF, hL, cG, cH, cI, hM, cJ, cK, hN int32
	var cL, cM, hO, hP, hQ, cN, hR, hS, aW, hT, hU, hV, aX, hW, hX, cO int32
	var hY, hZ, h0, h1, h2, cP, h3, h4, h5, cQ, cR, cS, h6, cT, cU, aY int32
	var h7, h8, h9, ia, ib, ic, id, cV, c, r, ac, ie, aZ, F, cW, cX int32
	var cY, cZ, ad, c0, ig, ih, c1, c2, G, a0, ii, c3, ij, c4, c5, ik int32
	var c6, ae, il, a1, a2, af, c7, c8, im, ag, a3, ah, in, c9, H, da int32
	var db, io, dc, dd, ip, de, a4, iq, ir, df, a5, dg, dh, I, di, is int32
	var it, a6, a7, a8, iu, dj, iv, s, iw, dk, ix, iy, iz, ai, a9, iA int32
	var iB, dl, dm, dn, do, dp, aj, iC, ba, bb, iD, dq, dr, iE, ak, ds int32
	var iF, dt, du, iG, dv, dw, bc, dx, iH, iI, iJ, dy, iK, dz, iL, iM int32
	var iN, dA, iO, iP, dB, iQ, iR, t, dC, dD, bd, u, al, iS, be, J int32
	var dE, am, dF, iT, iU, dG, dH, K, bf, iV, dI, iW, dJ, dK, iX, dL int32
	var an, iY, bg, bh, ao, dM, dN, iZ, ap, bi, aq, i0, dO, L, dP, dQ int32
	var i1, dR, dS, i2, dT, bj, i3, i4, dU, bk, dV, dW, N, dX, i5, i6 int32
	var bl, bm, bn, i7, dY, i8, v, i9, dZ, ja, d0, jb, ar, bo, jc, jd int32
	var d1, d2, d3, d4, d5, as, je, bp, bq, jf, d6, d7, jg, d8, at, jh int32
	var d9, ea, ji, eb, ec, br, ed, jj, jk, jl, ee, jm, ef, jn, jo, eg int32
	var eh, au, jp, ei, av, ej, ek, jq, el, O, em, jr, en, eo, js, jt int32
	var ju, jv, bs, jw, ep, P, eq, aw, er, es, jx, et, eu, jy, ev, ew int32
	var jz, ex, jA, jB, jC, jD, jE, jF, jG, Q, j, ey, ez, jH, eA, eB int32
	var eC, jI, eD, eE, jJ, eF, eG, jK, jL, jM, eH, jN, jO, bt, jP, jQ int32
	var jR, bu, jS, jT, eI, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, l, o, w, j2, eJ, j3, g, eK, j4, eL, h, j5, R, x, j6 float64
	var j7, j8, eM, eN, j9, eO, bv, ka, S, y, kb, eP, kc, kd, eQ, eR float64
	var ke, ax, kf, eS float64
	T = 0
	hj = m.G0
	b = hj - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	j1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(j1)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 7 {
		goto d
	}
	if f == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	i = d + f
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if U != 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = aG * 20
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = aH + p
	if base.I32_wrap_i64(k) != 5 {
		goto ac
	}
	if aH < 1 {
		goto i
	}
	b3 = base.I32_trunc_sat_f64_u(l)
	b4 = 2147483647
	if uint32(b3) < uint32(b4) {
		goto ad
	}
	b5 = b4
ae:
	V = p
af:
	b6 = d + V
	hk = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if hk != b5 {
		goto ag
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	if hl&255 == 5 {
		q = V
		goto k
	}
ag:
	b7 = V + 20
	if b7 < b2 {
		V = b7
		goto af
	}
d:
	if n != 33 {
		goto ah
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	Fn1259(m, b+1104, b+48, b+32, b+16, b)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_eq(j3, float64(0)) != 0 {
		goto ai
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
f:
	m.G0 = b + 1120
	return
q:
	Fn2562(m, 42, 4656)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2562(m, 42, 4816)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2562(m, 42, 4776)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2562(m, 42, 4736)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cV = base.I32_trunc_sat_f64_u(eL)
	if cV == 0 {
		goto am
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = c + cV
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if ac != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eL
	ie = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = ie * 20
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cW = aZ + F
	if base.I32_wrap_i64(e) != 5 {
		goto ao
	}
	if aZ < 1 {
		goto c
	}
	cX = base.I32_trunc_sat_f64_u(h)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto ap
	}
	cZ = cY
aq:
	ad = F
ar:
	c0 = c + ad
	ig = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	if ig != cZ {
		goto as
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c0+18))))
	if ih&255 == 5 {
		s = ad
		goto l
	}
as:
	c1 = ad + 20
	if c1 < cW {
		ad = c1
		goto ar
	}
c:
	if n != 7 {
		goto at
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fM
	dx = base.I32_wrap_i64(bM)
	if dx == 7 {
		goto u
	}
	if dx != 33 {
		goto au
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fO
	Fn1258(m, b+1088, b+512)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
v:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fT
av:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = z
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f3
	if z == 0 {
		goto j
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if z != 7 {
		goto aw
	}
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto j
	}
aw:
	dB = base.I32_wrap_i64(z)
	if dB == 7 {
		bP = z
		eO = eN
		goto w
	}
	if dB != 33 {
		goto ax
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gb
	Fn1259(m, b+1104, b+480, b+464, b+448, b+432)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	goto f
x:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fA
	Fn1256(m, b+1104, b+768)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fB
	if base.I32_wrap_i64(aA) == 7 {
		bH = aA
		goto t
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto f
y:
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto q
	}
	goto x
o:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bG
	goto y
ai:
	Fn2562(m, 42, 46928)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.I32_wrap_i64(bB) == 7 {
		bH = bB
		goto t
	}
	if 11 < uint32(n+-80) {
		goto ay
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ft
	Fn1253(m, l0, b+752, b+736, b+720)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto f
m:
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e2
	hI = *(*int32)(unsafe.Add(a, _consts[66]))
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cC = d + base.I32_trunc_sat_f64_u(j2)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+6)))
	if aV != 0 {
		goto az
	}
	cD = cC + 12
aA:
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if aV != 0 {
		goto aB
	}
	cE = 20
aC:
	E = D + -1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d+hJ+cE*E+16))))
	if hK&9 != 8 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if hL != 0 {
		goto aD
	}
	cG = d + cF + E*20
	*(*uint8)(unsafe.Add(a, uint32(cG)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(cG)+8)) = eJ
aE:
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto h
	}
	hM = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	if cJ == hM {
		goto h
	}
	cK = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cJ) {
		goto aF
	}
	hN = *(*int32)(unsafe.Add(a, _consts[14]))
	cL = int32(uint32(f) >> 5)
	cM = hN + cL&134217472 + cL&224
	e3 = *(*int64)(unsafe.Add(a, uint32(cM)))
	e4 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(cK))%64))&(e4^-1) == 0 {
		goto aG
	}
aF:
	hO = *(*int32)(unsafe.Add(a, _consts[15]))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(f)>>9)))) = uint8(hP)
aG:
	hQ = *(*int32)(unsafe.Add(a, _consts[10]))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+cK))))
	if cN == 7 {
		goto h
	}
	if cN == 246 {
		goto h
	}
	hR = 7
	hS = *(*int32)(unsafe.Add(a, _consts[67]))
	aW = int32(uint32(f) >> 13)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS+aW))))
	switch hT + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
h:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e6
	goto f
i:
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e0
	goto e
z:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aJ
	}
	cB = 2147483647
aK:
	if base.F64_ne(w, w) != 0 {
		goto aL
	}
	aU = cB
aM:
	if aU != 0 {
		D = aU
		goto m
	}
	goto d
ab:
	if base.I32_wrap_i64(k) != 5 {
		goto aN
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cq == 0 {
		goto i
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[66]))
	hA = *(*int32)(unsafe.Add(a, uint32(d+hz+U*24)+8))
	Z = hA + d + 17
	aR = hy
aO:
	hB = *(*int32)(unsafe.Add(a, uint32(Z+-5)))
	if hB != base.I32_trunc_sat_f64_u(l) {
		goto aP
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hC&255 == 5 {
		goto aQ
	}
aP:
	cr = aR + 1
	if cq != cr {
		Z = Z + 12
		aR = cr
		goto aO
	}
	goto d
k:
	if q == 0 {
		goto d
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = base.F64_add(base.F64_div(base.F64_convert_i32_s(q-hx), float64(20)), float64(1))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cp = base.I32_trunc_sat_f64_s(w)
	if cp != 0 {
		D = cp
		goto m
	}
	goto d
ac:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b8&8 != 0 {
		goto aR
	}
	if aH < 1 {
		goto i
	}
	A = p
aS:
	aI = d + A
	hm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if hm != l4 {
		goto aT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if b9 == base.I32_trunc_sat_f64_u(l) {
		q = A
		goto k
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aI+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(b9)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eU
	hn = Fn2655(m, b+912, b+896)
	a = m.M
	if hn != 0 {
		q = A
		goto k
	}
aT:
	ca = A + 20
	if ca < b2 {
		A = ca
		goto aS
	}
	goto d
ad:
	b5 = b3
	goto ae
aR:
	if b8&32 == 0 {
		goto aU
	}
	aJ = d + p
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	W = aK & 31
	cb = int32(1) << (uint(aK) % 32)
	if cb < 16 {
		X = 0
		goto A
	}
	if 15 < uint32(W) {
		goto aV
	}
	o = base.F64_convert_i32_u(int32(5) << (uint(W) % 32))
aW:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto B
	}
	X = base.I32_trunc_sat_f64_s(o)
A:
	aL = int32(int64(aJ) + int64(int32(20)<<(uint(aK)%32)))
	if X == 0 {
		goto aX
	}
	base.MemoryFill(m, aL, int32(0), X)
aX:
	if aG < 1 {
		goto aY
	}
	Y = 0
aZ:
	ho = *(*int32)(unsafe.Add(a, uint32(aJ+Y*20)))
	ce = ho
a0:
	B = ce & int32(int64(int32(2)<<(uint(W)%32))+int64(int32(-1)))
	if cb < 32769 {
		goto a1
	}
	cf = 2
	cg = aL + int32(uint32(B)>>(uint(cf)%32))*20 + B<<(uint(cf)%32)&12
	hp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hp != 0 {
		goto C
	}
	ch = Y + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	aM = ch
a2:
	if aM != aG {
		Y = aM
		goto aZ
	}
aY:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	hs = hr & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(hs)
aU:
	ck = d + p
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+19)))
	cl = int32(int64(ck) + int64(int32(20)<<(uint(aN)%32)))
	cm = l4
a3:
	C = cm & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aN)%32) < 32769 {
		goto a4
	}
	cn = 2
	ht = *(*int32)(unsafe.Add(a, uint32(cl+int32(uint32(C)>>(uint(cn)%32))*20+C<<(uint(cn)%32)&12)))
	aO = ht
a5:
	if aO == 0 {
		goto d
	}
	aP = p + -20 + aO*20
	aQ = d + aP
	hv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hv != l4 {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if co == base.I32_trunc_sat_f64_u(l) {
		q = aP
		goto k
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(co)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eW
	hw = Fn2655(m, b+944, b+928)
	a = m.M
	if hw != 0 {
		q = aP
		goto k
	}
a6:
	cm = C + 1
	goto a3
B:
	if base.F64_lt(o, float64(0)) != 0 {
		goto a7
	}
	cc = 2147483647
a8:
	if base.F64_ne(o, o) != 0 {
		goto a9
	}
	cd = cc
ba:
	X = cd
	goto A
aV:
	o = base.F64_convert_i32_s(int32(10) << (uint(W) % 32))
	goto aW
a7:
	cc = -2147483648
	goto a8
a9:
	cd = 0
	goto ba
bb:
	cj = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(cj)
	aM = cj
	goto a2
C:
	ce = B + 1
	goto a0
a1:
	ci = aL + B>>3*20 + B<<1&14
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if hq == 0 {
		goto bb
	}
	goto C
a4:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(cl+C>>3*20+C<<1&14))))
	aO = hu
	goto a5
aQ:
	D = aR + 1
	goto m
aN:
	if U == 1 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, _consts[66]))
	ct = U * 24
	cu = cs + ct
	cv = d + cu
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+6)))
	if 11 < uint32(aa) {
		goto bc
	}
	if aa == 0 {
		goto i
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	aS = d + hD + 8
	aT = 0
bd:
	hE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hE == l4 {
		goto be
	}
	cw = aT + 1
	if aa != cw {
		aS = aS + 12
		aT = cw
		goto bd
	}
	goto d
D:
	hG = *(*int32)(unsafe.Add(a, uint32(d+cy+ct)+8))
	cz = d + hG + ab*12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == base.I32_trunc_sat_f64_u(l) {
		D = ab
		goto m
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(cz+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eY
	hH = Fn2655(m, b+976, b+960)
	a = m.M
	if hH != 0 {
		D = ab
		goto m
	}
	goto d
be:
	ab = aT + 1
	cy = cs
	goto D
bc:
	cx = Fn1627(m, cu, aa, l4)
	a = m.M
	if cx == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, _consts[66]))
	ab = cx
	cy = hF
	goto D
aJ:
	cB = -2147483648
	goto aK
aL:
	aU = 0
	goto aM
az:
	cD = d + hI + aV*24 + 8
	goto aA
aB:
	cE = 12
	goto aC
aD:
	cH = d + cF
	cI = E << 3
	*(*float64)(unsafe.Add(a, uint32(cH+cI+E&-8+8))) = eJ
	*(*uint8)(unsafe.Add(a, uint32(cH+E+cI&-64))) = uint8(ay)
	goto aE
E:
	h0 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(f)>>4)))) = uint8(hR)
	goto h
aI:
	if f&8191 != 0 {
		goto h
	}
	goto E
aH:
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[68]))
	aX = hV + aW*12
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	if hW&8 == hU {
		cO = aW
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cO = hX
bf:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	hZ = base.I32_rem_u_s(f-cO<<13, hY)
	if hZ == 0 {
		goto E
	}
	goto h
ah:
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	if n != 9 {
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = h2 + f
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+20)))
	if h3 != 0 {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fj&4294967167 != 67 {
		goto e
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bz
	bA = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bA
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	h4 = Fn2655(m, b+880, b+864)
	a = m.M
	if h4 == 0 {
		goto e
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h5 != 1 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(g, base.F64_trunc(g)) != 0 {
		goto e
	}
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto bg
	}
	if base.F64_lt(base.F64_div(float64(1), g), float64(0)) != 0 {
		goto e
	}
bg:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto F
	}
	cS = base.I32_trunc_sat_f64_s(g)
bh:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = cS
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	goto f
a:
	return
F:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bi
	}
	cQ = 2147483647
bj:
	if base.F64_ne(g, g) != 0 {
		goto bk
	}
	cR = cQ
bl:
	cS = cR
	goto bh
bi:
	cQ = -2147483648
	goto bj
bk:
	cR = 0
	goto bl
ay:
	if n != 36 {
		goto x
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fu
	aY = Fn1067(m, b+848)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if aY == -1 {
		goto bm
	}
	if !(aY < cU) {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(aY)
	bE = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fy
	Fn1070(m, b+992, b+832, b+816)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ib != 0 {
		goto q
	}
	goto y
bm:
	if base.I32_wrap_i64(az) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eK
	h8 = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_trunc_sat_f64_u(eK))))
	if h8 != 6 {
		goto o
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fw
	bD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	h9 = Fn2655(m, b+800, b+784)
	a = m.M
	if h9 == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(cU)
	goto q
G:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = he
	kf = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	j = base.I32_trunc_sat_f64_u(kf)
	ey = c + j
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(l3)))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ey)+6)))
	if jH != 0 {
		goto bn
	}
	eA = c + ez + Q*20
	*(*uint8)(unsafe.Add(a, uint32(eA)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(eA)+8)) = eS
bo:
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto g
	}
	if j == 0 {
		goto g
	}
	jI = 0
	eD = *(*int32)(unsafe.Add(a, _consts[13]))
	if eD == jI {
		goto g
	}
	eE = int32(uint32(j) >> 4)
	if uint32(j) < uint32(eD) {
		goto bp
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[14]))
	eF = int32(uint32(j) >> 5)
	eG = jJ + eF&134217472 + eF&224
	hf = *(*int64)(unsafe.Add(a, uint32(eG)))
	hg = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	if hf&(int64(1)<<(uint(base.I64_extend_i32_u(eE))%64))&(hg^-1) == 0 {
		goto bq
	}
bp:
	jK = *(*int32)(unsafe.Add(a, _consts[15]))
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(jK+int32(uint32(j)>>9)))) = uint8(jL)
bq:
	jM = *(*int32)(unsafe.Add(a, _consts[10]))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(jM+eE))))
	if eH == 7 {
		goto g
	}
	if eH == 246 {
		goto g
	}
	jN = 7
	jO = *(*int32)(unsafe.Add(a, _consts[67]))
	bt = int32(uint32(j) >> 13)
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+bt))))
	switch jP + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
g:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	goto f
j:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g2
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b0
	ex = base.I32_wrap_i64(b0)
	if ex == 7 {
		goto H
	}
	if ex != 33 {
		goto bt
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g4
	Fn1191(m, b+1104, b+128)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(b1+-1) {
		goto bu
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	eR = float64(0)
	ax = base.F64_convert_i32_u(base.F64_gt(eQ, eR) | base.F64_lt(eQ, eR) ^ 1)
r:
	if base.F64_ne(ax, float64(0)) != 0 {
		goto aj
	}
bv:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	jF = Fn1561(m, b+80, b+64, l4, 14)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	Q = jF
	goto G
I:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gU
	kd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	eq = c + base.I32_trunc_sat_f64_u(kd)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eq)+6)))
	er = eq + 12
	if aw != 0 {
		goto bw
	}
	es = er
bx:
	jx = *(*int32)(unsafe.Add(a, uint32(es)))
	if aw != 0 {
		goto by
	}
	et = 20
bz:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c+jx+et*P+16))))
	if eu&1 == 0 {
		goto bA
	}
	jy = *(*int32)(unsafe.Add(a, uint32(er)))
	if aw != 0 {
		goto bB
	}
	ev = P*20 + 8
bC:
	ew = *(*int32)(unsafe.Add(a, uint32(c+ev+jy)+4))
	if ew == 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ew)
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gZ
	Fn1728(m, b+1104, b+288, b+272, b+256)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g1
	goto f
s:
	jw = *(*int32)(unsafe.Add(a, _consts[66]))
	ep = jw
	P = bs + -1
	goto I
bD:
	Fn2562(m, 42, 4656)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn2562(m, 42, 4736)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2562(m, 42, 4704)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gL
	jp = *(*int32)(unsafe.Add(a, _consts[66]))
	kc = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ei = c + base.I32_trunc_sat_f64_u(kc)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+6)))
	ej = ei + 12
	if av != 0 {
		goto bF
	}
	ek = ej
bG:
	jq = *(*int32)(unsafe.Add(a, uint32(ek)))
	if av != 0 {
		goto bH
	}
	el = 20
bI:
	O = au + -1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c+jq+el*O+16))))
	if em&1 == 0 {
		goto bJ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ej)))
	if av != 0 {
		goto bK
	}
	en = O*20 + 8
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(c+en+jr)+4))
	if eo == 0 {
		goto bE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(eo)
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gQ
	Fn1728(m, b+1104, b+592, b+576, b+560)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto f
bM:
	au = a9 + 1
	goto p
J:
	if bc != 0 {
		au = bc
		goto p
	}
	goto c
K:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bN
	}
	dv = 2147483647
bO:
	if base.F64_ne(x, x) != 0 {
		goto bP
	}
	dw = dv
bQ:
	bc = dw
	goto J
an:
	if base.I32_wrap_i64(e) != 5 {
		goto bR
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if dk == 0 {
		goto c
	}
	ix = 0
	iy = *(*int32)(unsafe.Add(a, _consts[66]))
	iz = *(*int32)(unsafe.Add(a, uint32(c+iy+ac*24)+8))
	ai = iz + c + 17
	a9 = ix
bS:
	iA = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	if iA != base.I32_trunc_sat_f64_u(h) {
		goto bT
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if iB&255 == 5 {
		goto bM
	}
bT:
	dl = a9 + 1
	if dk != dl {
		ai = ai + 12
		a9 = dl
		goto bS
	}
	goto c
l:
	if s == 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-iw), float64(20)), float64(1))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto K
	}
	bc = base.I32_trunc_sat_f64_s(x)
	goto J
ao:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c2&8 != 0 {
		goto bU
	}
	if aZ < 1 {
		goto c
	}
	G = F
bV:
	a0 = c + G
	ii = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ii != l4 {
		goto bW
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if c3 == base.I32_trunc_sat_f64_u(h) {
		s = G
		goto l
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(a0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(c3)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bI
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	ij = Fn2655(m, b+624, b+608)
	a = m.M
	if ij != 0 {
		s = G
		goto l
	}
bW:
	c4 = G + 20
	if c4 < cW {
		G = c4
		goto bV
	}
	goto c
ap:
	cZ = cX
	goto aq
bU:
	if c2&32 == 0 {
		goto bX
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	c5 = b + 1104
	ik = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	j5 = *(*float64)(unsafe.Add(a, uint32(b+672)))
	ae = c6 + base.I32_trunc_sat_f64_u(j5)
	il = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a1 = c6 + il
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	af = a2 & 31
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c8 = int32(1) << (uint(a2) % 32)
	if c8 < 16 {
		ag = ik
		goto L
	}
	if 15 < uint32(af) {
		goto bY
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(af) % 32))
bZ:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto M
	}
	ag = base.I32_trunc_sat_f64_s(R)
L:
	a3 = int32(int64(a1) + int64(int32(20)<<(uint(a2)%32)))
	if ag == 0 {
		goto b0
	}
	base.MemoryFill(m, a3, int32(0), ag)
b0:
	if c7 < 1 {
		goto b1
	}
	ah = 0
b2:
	in = *(*int32)(unsafe.Add(a, uint32(a1+ah*20)))
	c9 = in
b3:
	H = c9 & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if c8 < 32769 {
		goto b4
	}
	da = 2
	db = a3 + int32(uint32(H)>>(uint(da)%32))*20 + H<<(uint(da)%32)&12
	io = *(*int32)(unsafe.Add(a, uint32(db)))
	if io != 0 {
		goto N
	}
	dc = ah + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	a4 = dc
b5:
	if a4 != c7 {
		ah = a4
		goto b2
	}
b1:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(c5))) = bJ
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = bJ
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	ir = iq & 223
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(ir)
bX:
	df = c + F
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+19)))
	dg = int32(int64(df) + int64(int32(20)<<(uint(a5)%32)))
	dh = l4
b6:
	I = dh & int32(int64(int32(2)<<(uint(a5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a5)%32) < 32769 {
		goto b7
	}
	di = 2
	is = *(*int32)(unsafe.Add(a, uint32(dg+int32(uint32(I)>>(uint(di)%32))*20+I<<(uint(di)%32)&12)))
	a6 = is
b8:
	if a6 == 0 {
		goto c
	}
	a7 = F + -20 + a6*20
	a8 = c + a7
	iu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if iu != l4 {
		goto b9
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if dj == base.I32_trunc_sat_f64_u(h) {
		s = a7
		goto l
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dj)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bK
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fJ
	iv = Fn2655(m, b+656, b+640)
	a = m.M
	if iv != 0 {
		s = a7
		goto l
	}
b9:
	dh = I + 1
	goto b6
M:
	im = Fn2551(m, R)
	a = m.M
	ag = im
	goto L
bY:
	R = base.F64_convert_i32_s(int32(10) << (uint(af) % 32))
	goto bZ
ca:
	de = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(de)
	a4 = de
	goto b5
N:
	c9 = H + 1
	goto b3
b4:
	dd = a3 + H>>3*20 + H<<1&14
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if ip == 0 {
		goto ca
	}
	goto N
b7:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dg+I>>3*20+I<<1&14))))
	a6 = it
	goto b8
bR:
	if ac == 1 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, _consts[66]))
	dn = ac * 24
	do = dm + dn
	dp = c + do
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(dp)+6)))
	if 11 < uint32(aj) {
		goto cb
	}
	if aj == 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	ba = c + iC + 8
	bb = 0
cc:
	iD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if iD == l4 {
		goto cd
	}
	dq = bb + 1
	if aj != dq {
		ba = ba + 12
		bb = dq
		goto cc
	}
	goto c
O:
	iF = *(*int32)(unsafe.Add(a, uint32(c+ds+dn)+8))
	dt = c + iF + ak*12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == base.I32_trunc_sat_f64_u(h) {
		au = ak
		goto p
	}
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(dt+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(du)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bL
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fL
	iG = Fn2655(m, b+704, b+688)
	a = m.M
	if iG == 0 {
		goto c
	}
	au = ak
	goto p
cd:
	ak = bb + 1
	ds = dm
	goto O
cb:
	dr = Fn1627(m, do, aj, l4)
	a = m.M
	if dr == 0 {
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, _consts[66]))
	ak = dr
	ds = iE
	goto O
bN:
	dv = -2147483648
	goto bO
bP:
	dw = 0
	goto bQ
at:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bO
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fU
	dz = base.I32_wrap_i64(bO)
	if dz == 7 {
		goto P
	}
	if dz != 33 {
		goto ce
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fW
	Fn1258(m, b+1088, b+544)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aB = fX
	eM = j7
cf:
	if base.I32_wrap_i64(aB) == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eM
cg:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f2
	goto av
u:
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dy = c + base.I32_trunc_sat_f64_u(j6)
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(dy)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fR
	iK = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(iK)
	goto v
au:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fQ
	Fn1256(m, b+1104, b+496)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iJ == 7 {
		goto u
	}
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bN
	goto v
Q:
	Fn1453(m, b+1104, n)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto cg
P:
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dA = c + base.I32_trunc_sat_f64_u(j8)
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(dA)+5)))
	iO = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	aB = f0
	eM = base.F64_convert_i32_s(iO)
	goto cf
ce:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fZ
	Fn1256(m, b+1104, b+528)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iN != 7 {
		goto Q
	}
	goto P
w:
	t = base.I32_trunc_sat_f64_u(h)
	dC = 2147483647
	if uint32(t) < uint32(dC) {
		goto ch
	}
	dD = dC
ci:
	bQ = e & 4294967295
	bR = bP
	bv = eO
cj:
	bd = base.I32_trunc_sat_f64_u(bv)
	if bd == 0 {
		goto b
	}
	u = c + bd
	al = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if al != 0 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bv
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	be = iS * 20
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dE = be + J
	if bQ != 5 {
		goto cl
	}
	if be < 1 {
		goto b
	}
	am = J
cm:
	dF = c + am
	iT = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	if iT != dD {
		goto cn
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dF+18))))
	if iU&255 == 5 {
		v = am
		goto n
	}
cn:
	dG = am + 20
	if dG < dE {
		am = dG
		goto cm
	}
b:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bW
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gq
	ed = base.I32_wrap_i64(bW)
	if ed == 7 {
		goto R
	}
	if ed != 33 {
		goto co
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gs
	Fn1258(m, b+1088, b+240)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
S:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gw
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	ef = base.I32_wrap_i64(aC)
	if ef == 7 {
		aE = aC
		goto T
	}
	if ef != 33 {
		goto cp
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	Fn1259(m, b+1104, b+208, b+192, b+176, b+160)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
	goto f
ax:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gf
	Fn1256(m, b+1008, b+416)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bP = gg
	eO = j9
	goto w
ch:
	dD = t
	goto ci
U:
	if br != 0 {
		bs = br
		goto s
	}
	goto b
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cq
	}
	eb = 2147483647
cr:
	if base.F64_ne(y, y) != 0 {
		goto cs
	}
	ec = eb
ct:
	br = ec
	goto U
ck:
	if bQ != 5 {
		goto cu
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if dZ == 0 {
		goto b
	}
	ja = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[66]))
	jb = *(*int32)(unsafe.Add(a, uint32(c+d0+al*24)+8))
	ar = c + 17 + jb
	bo = ja
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if jc != t {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jd&255 == 5 {
		ep = d0
		P = bo
		goto I
	}
cw:
	d1 = bo + 1
	if dZ != d1 {
		ar = ar + 12
		bo = d1
		goto cv
	}
	goto b
n:
	if v == 0 {
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(v-i9), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	br = base.I32_trunc_sat_f64_s(y)
	goto U
cl:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dH&8 != 0 {
		goto cx
	}
	if be < 1 {
		goto b
	}
	K = J
cy:
	bf = c + K
	iV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if iV != l4 {
		goto cz
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if dI == t {
		v = K
		goto n
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(bf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dI)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	iW = Fn2655(m, b+320, b+304)
	a = m.M
	if iW != 0 {
		v = K
		goto n
	}
cz:
	dJ = K + 20
	if dJ < dE {
		K = dJ
		goto cy
	}
	goto b
cx:
	if dH&32 == 0 {
		goto cA
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gk
	dK = b + 1104
	iX = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	ka = *(*float64)(unsafe.Add(a, uint32(b+368)))
	an = dL + base.I32_trunc_sat_f64_u(ka)
	iY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bg = dL + iY
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+19)))
	ao = bh & 31
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	dN = int32(1) << (uint(bh) % 32)
	if dN < 16 {
		ap = iX
		goto W
	}
	if 15 < uint32(ao) {
		goto cB
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
cC:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto X
	}
	ap = base.I32_trunc_sat_f64_s(S)
W:
	bi = int32(int64(bg) + int64(int32(20)<<(uint(bh)%32)))
	if ap == 0 {
		goto cD
	}
	base.MemoryFill(m, bi, int32(0), ap)
cD:
	if dM < 1 {
		goto cE
	}
	aq = 0
cF:
	i0 = *(*int32)(unsafe.Add(a, uint32(bg+aq*20)))
	dO = i0
cG:
	L = dO & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if dN < 32769 {
		goto cH
	}
	dP = 2
	dQ = bi + int32(uint32(L)>>(uint(dP)%32))*20 + L<<(uint(dP)%32)&12
	i1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if i1 != 0 {
		goto Y
	}
	dR = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	bj = dR
cI:
	if bj != dM {
		aq = bj
		goto cF
	}
cE:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(dK))) = bT
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = bT
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	i4 = i3 & 223
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(i4)
cA:
	dU = c + J
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+19)))
	dV = int32(int64(dU) + int64(int32(20)<<(uint(bk)%32)))
	dW = l4
cJ:
	N = dW & int32(int64(int32(2)<<(uint(bk)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bk)%32) < 32769 {
		goto cK
	}
	dX = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(dV+int32(uint32(N)>>(uint(dX)%32))*20+N<<(uint(dX)%32)&12)))
	bl = i5
cL:
	if bl == 0 {
		goto b
	}
	bm = J + -20 + bl*20
	bn = c + bm
	i7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if i7 != l4 {
		goto cM
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if dY == t {
		v = bm
		goto n
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dY)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	i8 = Fn2655(m, b+352, b+336)
	a = m.M
	if i8 != 0 {
		v = bm
		goto n
	}
cM:
	dW = N + 1
	goto cJ
X:
	iZ = Fn2551(m, S)
	a = m.M
	ap = iZ
	goto W
cB:
	S = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto cC
cN:
	dT = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(dS))) = uint16(dT)
	bj = dT
	goto cI
Y:
	dO = L + 1
	goto cG
cH:
	dS = bi + L>>3*20 + L<<1&14
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if i2 == 0 {
		goto cN
	}
	goto Y
cK:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dV+N>>3*20+N<<1&14))))
	bl = i6
	goto cL
cu:
	if al == 1 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[66]))
	d3 = al * 24
	d4 = d2 + d3
	d5 = c + d4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+6)))
	if 11 < uint32(as) {
		goto cO
	}
	if as == 0 {
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	bp = c + je + 8
	bq = 0
cP:
	jf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if jf == l4 {
		goto cQ
	}
	d6 = bq + 1
	if as != d6 {
		bp = bp + 12
		bq = d6
		goto cP
	}
	goto b
Z:
	jh = *(*int32)(unsafe.Add(a, uint32(c+d8+d3)+8))
	d9 = c + jh + at*12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea == t {
		bs = at
		goto s
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(d9+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(ea)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gp
	ji = Fn2655(m, b+400, b+384)
	a = m.M
	if ji == 0 {
		goto b
	}
	bs = at
	goto s
cQ:
	d8 = d2
	at = bq + 1
	goto Z
cO:
	d7 = Fn1627(m, d4, as, l4)
	a = m.M
	if d7 == 0 {
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, _consts[66]))
	d8 = jg
	at = d7
	goto Z
cq:
	eb = -2147483648
	goto cr
cs:
	ec = 0
	goto ct
R:
	kb = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ee = c + base.I32_trunc_sat_f64_u(kb)
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(ee)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gv
	jm = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(jm)
	goto S
co:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gu
	Fn1256(m, b+1104, b+224)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if jl == 7 {
		goto R
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bX
	goto S
T:
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	eg = base.I32_trunc_sat_f64_u(eP)
	if eg == bd {
		goto j
	}
	eh = 0
	if base.B2i32(aE == 7)&base.B2i32(eg == eh) == eh {
		bR = aE
		bv = eP
		goto cj
	}
	goto j
cp:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gI
	Fn1256(m, b+1104, b+144)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gJ
	if aD == 0 {
		goto j
	}
	aE = aD
	goto T
bJ:
	if em&8 == 0 {
		goto bD
	}
	Q = O
	goto G
bF:
	ek = c + jp + av*24 + 8
	goto bG
bH:
	el = 12
	goto bI
bK:
	en = O<<3 + O&-8 + 8
	goto bL
bA:
	if eu&8 == 0 {
		goto ak
	}
	goto j
bw:
	es = c + ep + aw*24 + 8
	goto bx
by:
	et = 12
	goto bz
bB:
	ev = P<<3 + P&-8 + 8
	goto bC
H:
	ke = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ke))+4)))
	ax = base.F64_convert_i32_u(jE & 1)
	goto r
bt:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	Fn1256(m, b+1088, b+96)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if jD != 7 {
		goto bv
	}
	goto H
bu:
	if base.B2i32(b1 == 0) != 0 {
		ax = base.F64_convert_i32_u(int32(1))
		goto r
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g6
	jB = Fn2548(m, b+112)
	a = m.M
	ax = base.F64_convert_i32_u(base.B2i32(jB == 0))
	goto r
bn:
	eB = c + ez
	eC = Q << 3
	*(*float64)(unsafe.Add(a, uint32(eB+eC+Q&-8+8))) = eS
	*(*uint8)(unsafe.Add(a, uint32(eB+Q+eC&-64))) = uint8(aF)
	goto bo
aa:
	jW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(j)>>4)))) = uint8(jN)
	goto g
bs:
	if j&8191 != 0 {
		goto g
	}
	goto aa
br:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[68]))
	bu = jR + bt*12
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
	if jS&8 == jQ {
		eI = bt
		goto cR
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eI = jT
cR:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	jV = base.I32_rem_u_s(j-eI<<13, jU)
	if jV == 0 {
		goto aa
	}
	goto g
	goto g
}
func Fn2615(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, b, bv, ad, ae, af, u, bw, bx, ag, by, bz, D, bA, bB, bC int32
	var E, bD, bE, ah, bF, bG, bH, bI, bJ, ai, k, bK, bL, aj, l, F int32
	var bM, G, n, H, ak, v, w, al, bN, bO, I, am, o, x, J, bP int32
	var an, K, ao, p, y, ap, bQ, L, q, N, f, bR, aq, ar, as, at int32
	var au, av, aw, ax, bS, O, ay, bT, bU, c, P, Q, g, bV, az, aA int32
	var aB, aC, aD, aE, aF, aG, bW, R, aH, bX, bY, h, S, aI, aJ, bZ int32
	var T, b0, z, b1, aK, b2, b3, b4, A, b5, b6, b7, b8, b9, aL, aM int32
	var i, ca, aN, aO, aP, aQ, aR, aS, aT, aU, cb, U, aV, cc, cd, j int32
	var V, aW, r, B, aX, aY, ce, aZ, cf, a0, cg, ch, a1, ci, a2, a3 int32
	var cj, W int32
	var ck, s, cl, cm, a4, cn, d, co, a5, a6, X, a7, a8, a9, ba, bb int64
	var cp, bc, cq, cr, Y, bd, be, bf, bg, bh, cs, bi, ct, cu, bj, cv int64
	var cw, cx, Z, bk, bl, bm, bn, bo, cy, bp, cz, cA int64
	var bq, cB, br, e, C, aa, t, bs, ab, ac, bt, cC, cD float64
	_, _ = ce, ci
	bu = m.G0
	b = bu - 64
	m.G0 = b
	if l0 < 1 {
		goto i
	}
	bv = 0
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = int32(uint32(l0) >> 5)
	ck = *(*int64)(unsafe.Add(a, uint32(ad+ae&67108608+ae&224)))
	af = int32(uint32(l0) >> 4)
	s = int64(1) << (uint(base.I64_extend_i32_u(af)) % 64)
	if ck&s == 0 {
		W = bv
		goto e
	}
	u = ad + int32(uint32(l0)>>8)&8388604<<3
	cl = *(*int64)(unsafe.Add(a, uint32(u)))
	if cl&s == 0 {
		goto f
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[69]))
	if bx == bw {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if cm&s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 1
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if a4&s != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a4 | s
f:
	ag = 0
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	if by == ag {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, _consts[67]))
	D = int32(uint32(l0) >> 13)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+D))))
	switch bA + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	bK = *(*int32)(unsafe.Add(a, _consts[69]))
	if bK == bJ {
		w = ag
		goto B
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(k) < uint32(aj) {
		goto C
	}
	l = aj
D:
	if uint32(k) < uint32(l) {
		goto E
	}
	F = k
F:
	bM = *(*int32)(unsafe.Add(a, _consts[14]))
	G = l0 + l<<4 + ai + 16
	n = l
G:
	if F != n {
		goto H
	}
	v = F
j:
	*(*int32)(unsafe.Add(a, _consts[71])) = v
	w = v
B:
	if uint32(k) <= uint32(w) {
		goto i
	}
	al = 0
I:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	I = l0 + w<<4 + 16
	am = k - w
	o = bN
	x = bO
J:
	J = x + I
	d = *(*int64)(unsafe.Add(a, uint32(J+-8)))
	if 18444492273895866367 < uint64(d) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	bq = base.F64_reinterpret_i64(d)
	p = bP
	y = 1
	C = bq
	aa = bq
k:
	ap = base.I32_trunc_sat_f64_s(aa)
	if ap < 1 {
		L = p
		q = y
		t = C
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(ap) < uint32(bQ) {
		Q = p
		goto L
	}
	L = p
	q = y
	t = C
l:
	N = 1
	if uint32(q) < 3 {
		c = N
		goto a
	}
	if q != 4 {
		bs = t
		goto M
	}
	if base.F64_lt(t, float64(2.251799813685248e+15)) != 0 {
		c = N
		goto a
	}
	bs = base.F64_add(t, float64(-2.251799813685248e+15))
M:
	f = base.I32_trunc_sat_f64_s(bs)
	if f == 0 {
		c = N
		goto a
	}
	if f < 1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bR) <= uint32(f) {
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[72]))
	if ar == aq {
		c = aq
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[73]))
	au = ar + -1
	X = base.I64_extend_i32_u(f)<<8 | base.I64_extend_i32_u(q&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(X)>>(uint(a7)%64)) ^ X) * -49064778989728563
	av = au & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(at+av<<3)))
	if a9 == 0 {
		c = as
		goto a
	}
	aw = av
	ba = a9
N:
	if ba != X {
		goto O
	}
	P = 1
n:
	if P == 0 {
		r = o
		B = x
		goto g
	}
	Q = L
L:
	if Q == 0 {
		r = o
		B = x
		goto g
	}
	ab = base.F64_convert_i32_u(Q)
	g = base.I32_trunc_sat_f64_s(ab)
	if g == 0 {
		h = 1
		goto b
	}
	if g < 1 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bV) <= uint32(g) {
		goto o
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	if aA == az {
		h = az
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[73]))
	aD = aA + -1
	Y = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(Y)>>(uint(bd)%64)) ^ Y) * -49064778989728563
	aE = aD & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aC+aE<<3)))
	if bf == 0 {
		h = aB
		goto b
	}
	aF = aE
	bg = bf
P:
	if bg != Y {
		goto Q
	}
	S = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ab
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	aI = b + 16
	aJ = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[74]))
	T = *(*int32)(unsafe.Add(a, _consts[75]))
	if T == aJ {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(aI)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b0 != 4 {
		bt = ac
		goto R
	}
	if base.F64_lt(ac, float64(2.251799813685248e+15)) != 0 {
		z = 0
		goto S
	}
	bt = base.F64_add(ac, float64(-2.251799813685248e+15))
R:
	z = base.I32_trunc_sat_f64_s(bt)
S:
	b1 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(z) < uint32(aK) {
		A = b1
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(b3) <= uint32(z) {
		A = b2
		goto q
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(T+int32(uint32(z)>>3)&536870910))))
	A = b4
q:
	*(*int32)(unsafe.Add(a, _consts[74])) = A
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	if A != 0 {
		goto h
	}
	b5 = 0
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(T+b5))))
	*(*int32)(unsafe.Add(a, _consts[74])) = b6
h:
	cC = *(*float64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2577(m, cC, b7)
	a = m.M
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[75]))
	if b9 == b8 {
		goto T
	}
	Fn2613(m)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, _consts[74])) = bZ
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if S != 0 {
		r = o
		B = aL
		goto g
	}
	aM = 1
	i = base.I32_trunc_sat_f64_s(ab)
	if i == 0 {
		j = aM
		goto c
	}
	if i < 1 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(ca) <= uint32(i) {
		goto r
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[72]))
	if aO == aN {
		j = aN
		goto c
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[73]))
	aR = aO + -1
	Z = base.I64_extend_i32_u(i)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bk = 33
	bl = (int64(uint64(Z)>>(uint(bk)%64)) ^ Z) * -49064778989728563
	aS = aR & base.I32_wrap_i64(int64(uint64(bl)>>(uint(bk)%64))^bl)
	bm = *(*int64)(unsafe.Add(a, uint32(aQ+aS<<3)))
	if bm == 0 {
		j = aP
		goto c
	}
	aT = aS
	bn = bm
U:
	if bn != Z {
		goto V
	}
	V = 1
s:
	if V != 0 {
		goto W
	}
	aW = o
X:
	r = aW
	B = aL
g:
	aX = am + -1
	if aX != 0 {
		I = I + 16
		am = aX
		o = r
		x = B
		goto J
	}
	if r == 0 {
		W = al
		goto e
	}
t:
	aY = *(*int32)(unsafe.Add(a, _consts[77]))
	if aY < 1 {
		goto Y
	}
	ce = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[77])) = aZ
	cf = *(*int32)(unsafe.Add(a, _consts[78]))
	a0 = cf + aZ<<3
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Fn2576(m, cg, ch)
	a = m.M
	goto t
e:
	m.G0 = b + 64
	return W
i:
	W = 0
	goto e
u:
	bH = *(*int32)(unsafe.Add(a, _consts[10]))
	bI = 252
	*(*uint8)(unsafe.Add(a, uint32(bH+af))) = uint8(bI)
	goto d
A:
	if l0&8191 != 0 {
		goto d
	}
	goto u
z:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[68]))
	E = bC + D*12
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bD&8 == bB {
		ah = D
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ah = bE
Z:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bG = base.I32_rem_u_s(l0-ah<<13, bF)
	if bG == 0 {
		goto u
	}
	goto d
C:
	l = bL
	goto D
E:
	F = l
	goto F
aa:
	v = n
	goto j
H:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 1 {
		v = n
		goto j
	}
	ak = int32(uint32(H) >> 5)
	cn = *(*int64)(unsafe.Add(a, uint32(bM+ak&67108608+ak&224)+16))
	if int64(uint64(cn)>>(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&1 == 0 {
		G = G + 16
		n = n + 1
		goto G
	}
	goto aa
K:
	if d&4398046511104 == 0 {
		goto ab
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a6 = co
	e = cB
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = base.I32_wrap_i64(a6)
	if ao == 4 {
		goto ad
	}
	p = K
	y = ao
	C = e
	aa = e
	goto k
ab:
	a5 = int64(uint64(d)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	br = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = br
	a6 = a5
	e = br
	goto ac
ad:
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		L = K
		q = 4
		t = e
		goto l
	}
	p = K
	y = 4
	C = e
	aa = base.F64_add(e, float64(-2.251799813685248e+15))
	goto k
a:
	P = c
	goto n
m:
	bS = *(*int32)(unsafe.Add(a, _consts[14]))
	O = bS + int32(uint32(f)>>5)&134217696
	cp = *(*int64)(unsafe.Add(a, uint32(O)))
	ay = int32(uint32(f) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(ay)) % 64)
	if cp&bc == 0 {
		c = 0
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[69]))
	if bU == bT {
		goto v
	}
	cq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(cq&bc == 0) == 0 {
		goto v
	}
	P = 1
	goto n
O:
	ax = (aw + 1) & au
	bb = *(*int64)(unsafe.Add(a, uint32(at+ax<<3)))
	if base.B2i32(bb == 0) == 0 {
		aw = ax
		ba = bb
		goto N
	}
	c = as
	goto a
v:
	cr = *(*int64)(unsafe.Add(a, uint32(O)+8))
	c = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ay&63))%64))) & 1
	goto a
b:
	S = h
	goto p
o:
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	R = bW + int32(uint32(g)>>5)&134217696
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	aH = int32(uint32(g) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aH)) % 64)
	if cs&bi == 0 {
		h = 0
		goto b
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[69]))
	if bY == bX {
		goto w
	}
	ct = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(ct&bi == 0) == 0 {
		goto w
	}
	S = 1
	goto p
Q:
	aG = (aF + 1) & aD
	bh = *(*int64)(unsafe.Add(a, uint32(aC+aG<<3)))
	if base.B2i32(bh == 0) == 0 {
		aF = aG
		bg = bh
		goto P
	}
	h = aB
	goto b
w:
	cu = *(*int64)(unsafe.Add(a, uint32(R)+8))
	h = base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(aH&63))%64))) & 1
	goto b
c:
	V = j
	goto s
r:
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
	U = cb + int32(uint32(i)>>5)&134217696
	cy = *(*int64)(unsafe.Add(a, uint32(U)))
	aV = int32(uint32(i) >> 4)
	bp = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	if cy&bp == 0 {
		j = 0
		goto c
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[69]))
	if cd == cc {
		goto x
	}
	cz = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(cz&bp == 0) == 0 {
		goto x
	}
	V = 1
	goto s
V:
	aU = (aT + 1) & aR
	bo = *(*int64)(unsafe.Add(a, uint32(aQ+aU<<3)))
	if base.B2i32(bo == 0) == 0 {
		aT = aU
		bn = bo
		goto U
	}
	j = aP
	goto c
x:
	cA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	j = base.I32_wrap_i64(int64(uint64(cA)>>(uint(base.I64_extend_i32_u(aV&63))%64))) & 1
	goto c
W:
	aW = aM
	goto X
Y:
	a1 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a1 == 0 {
		al = 1
		goto I
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = (a2 + 1) & 15
	a3 = a2 << 4
	cD = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[81])))
	cj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82])))
	Fn2577(m, cD, cj)
	a = m.M
	goto t
}
