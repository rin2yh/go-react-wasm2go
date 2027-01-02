package p138

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p137"
	"unsafe"
)

func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) {
	a := m.M
	var bY, b, bZ, b0, al, d, t, b1, am, b2, b3, b4, y, z, A, an int32
	var b5, b6, u, B, ao, b7, b8, b9, ca, cb, cc, cd, ap, ce, cf, cg int32
	var ch, aq, ci, cj, ck, cl, R, C, v, ar, cm, cn, co, cp, w, D int32
	var as, cq, at, cr, cs, j, ct, cu, cv, cw, au, f, av, S, cx, cy int32
	var cz, aw, cA, cB, cC, cD, ax, ay, T, E, cE, cF, cG, cH, k, az int32
	var cI, F, aA, aB, cJ, aC, g, aD, U, cK, cL, cM, aE, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, aF, aG, V, G, cV, cW, cX, cY, l, aH, cZ int32
	var H, aI, aJ, c0, c1, c2, c3, c4, c5, aK, aL, W, I, c6, c7, c8 int32
	var c9, n, aM, da, J, db, dc, aN, dd, de, df, dg, aO, X, dh, di int32
	var dj, aP, aQ, Y, K, dk, dl, dm, dn, o, aR, do, L, dp, dq, aS int32
	var dr, aT, ds, dt, du, aU, aV, Z, N, dv, dw, dx, dy, p, aW, dz int32
	var O, aX, dA, dB, aY, e, aZ, dC, dD int32
	var c, a0, dE, dF, dG, dH, dI, dJ, dK, dL, dM, a1, dN, dO, dP, a2 int64
	var a3, dQ, dR, dS, dT, dU, dV, dW, dX, a4, dY, dZ, d0, aa, d1, d2 int64
	var d3, d4, d5, a5, d6, d7, P, a6, a7, ab, d8, d9, Q, a8, a9, ac int64
	var ea, eb, ad, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ba, bb, ep, eq, ae, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, bc, bd, eE, eF, be, bf, eG, eH, af, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, bg, eT, eU, ag, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, bh, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, ah, bi, bj, bk, bl, fm, fn, bm, bn, fo int64
	var fp, fq, fr, h, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, bo, fQ, fR, fS int64
	var fT, fU, i, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, bp, bq, gd, br, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, bs, gu, gv, gw, gx, gy, bt, bu int64
	var gz, bv, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, bw int64
	var gN, gO, bx, gP, gQ, gR, gS, gT, gU, gV, gW, by, gX, bz, gY, gZ int64
	var bA, g0, g1, g2, g3, g4, g5, g6, g7, bB, bC, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, bD, bE, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, bF, hC, hD, hE, hF int64
	var hG, hH, bG, hI, hJ, hK, hL, hM, bH, bI, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, bJ, hZ, h0, h1 int64
	var h2, bK, bL, h3, h4, h5, h6, h7, h8, h9, bM, ai, ia, ib, ic, id float64
	var ie, ig, bN, ih, ii, aj, bO, ij, x, bP, q, ak, bQ, bR, r, ik float64
	var s, il, im, in, io, ip, bS, iq, ir, bT, bU, bV, is, it, bW, bX float64
	var iu, iv, iw float64
	_, _ = ct, cu
	bY = m.G0
	b = bY - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2064) {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bZ-(b+2064)) < 131073 {
		goto n
	}
	Fn8678(m, b+2064)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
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
	al = 2
	Fn9120(m, b+2032, al)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	t = d + base.I32_trunc_sat_f64_u(h2)
	b1 = 257
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = c
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if am != 0 {
		goto B
	}
	b2 = Fn10115(m, 316096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(b2)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a0
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dG
	Fn9394(m, b+1808, b+1584, 2226768, b+1568)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
C:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dK
	Fn10157(m, b+2000, b+1552, 128016, 3657408)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	z = Fn10049(m, y, 72)
	a = m.M
	A = d + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dM
	Fn10109(m, z, an, b+1536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(z)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a1
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dP
	Fn9309(m, b+2048, b+1520, b+1504)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn9120(m, b+1808, 2)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a2
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dT
	Fn10157(m, l0, b+1488, 128040, 3657480)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	u = Fn10049(m, y, 72)
	a = m.M
	B = d + u
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dV
	Fn10109(m, u, ao, b+1472)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dX
	Fn10109(m, u, 1, b+1456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(u)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a4
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d0
	Fn9309(m, b+1984, b+1440, b+1424)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aa
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d1
	if 1 < uint64(aa+-1) {
		goto D
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto e
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if a5 == 0 {
		goto p
	}
	if a5 != 7 {
		goto E
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(h3) == 0 {
		goto p
	}
E:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d7
	Fn10157(m, b+1808, b+1392, 316128, 3657552)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a6
	if P != 0 {
		ab = P
		goto q
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(h4) != 0 {
		ab = 0
		goto q
	}
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4611686018427387904
	ab = a7
q:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d9
	Fn10157(m, b+1808, b+1376, 316144, 3657624)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a8
	if Q != 0 {
		ac = Q
		goto r
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(h5) != 0 {
		ac = 0
		goto r
	}
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4613937818241073152
	ac = a9
r:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eb
	Fn10157(m, b+1808, b+1360, 222232, 3657696)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ad
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = l4
	if base.I32_wrap_i64(ad) != 4 {
		goto F
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eg
	Fn9070(m, b+1808, 1, b+1328, b+1312)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ei
G:
	el = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eo
	Fn10157(m, b+1808, b+1296, 222240, 3657768)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ba
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eq
	Fn10157(m, b+1808, b+1280, 222232, 3657840)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ae
	er = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = l4
	if base.I32_wrap_i64(ae) != 4 {
		goto H
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ev
	Fn9070(m, b+1808, 1, b+1248, b+1232)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ex
I:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eD
	Fn10157(m, b+1808, b+1216, 222240, 3657912)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bd
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eF
	if ab != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_add(h8, float64(1))
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	R = b + 2016
	ai = h9
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	ia = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_sub(ai, ia)
K:
	C = Fn10049(m, y, 72)
	a = m.M
	v = d + C
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = C + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eS
	Fn10109(m, C, ar, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(C)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bg
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eT
	Fn8761(m, b+1808, b+1104)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ag != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	ic = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ic))))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(cn)
M:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if e1 != 1 {
		goto t
	}
	if ac != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	id = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(id, ie)
N:
	w = Fn10049(m, y, 72)
	a = m.M
	D = d + w
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = as
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e9
	Fn10109(m, w, as, b+1040)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fb
	Fn10109(m, w, 1, b+1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(w)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bh
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fc
	Fn8762(m, b+1872, b+1008)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fd
	ig = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ff
	bN = float64(-1)
	at = base.F64_eq(ig, bN)
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.F64_ne(ih, bN) != 0 {
		goto O
	}
	if ag != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	ii = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ii))))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cr)
Q:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fl
O:
	if at != 0 {
		goto R
	}
	aj = ib
S:
	if at != 0 {
		goto T
	}
	ah = eU
U:
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	ij = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	Fn9120(m, b+1808, 2)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bi
	x = base.F64_sub(ij, bO)
	bP = float64(0)
	if base.F64_gt(x, bP)|base.F64_lt(x, bP) != 1 {
		goto V
	}
	if base.F64_ge(x, float64(0)) == 0 {
		goto c
	}
	j = base.I32_wrap_i64(ag)
	ct = base.B2i32(j != 72)
	cu = base.B2i32(j&-129 != 67)
	q = float64(0)
W:
	ak = base.F64_add(q, bO)
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ak
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bl
	if uint64(bl) < uint64(bk+-1) {
		goto X
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) != 1 {
		goto f
	}
Y:
	if base.F64_ne(q, float64(0)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	r = base.F64_add(ak, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = r
	if j != 72 {
		goto aa
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto u
	}
	f = base.I32_trunc_sat_f64_u(r)
ab:
	if 2147483646 < uint32(f) {
		goto v
	}
	if base.F64_ne(r, base.F64_convert_i32_u(f)) != 0 {
		goto v
	}
	ik = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = base.I32_trunc_sat_f64_u(ik)
	S = d + av
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cx) <= uint32(f) {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cy) <= uint32(f) {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+cz+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bu
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gz
	if base.I32_wrap_i64(bu) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(av)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gA
	Fn9424(m, b+1808, b+608, f)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gC
ad:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gE
i:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if c2 != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	in = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	c3 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(in))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(c3)
af:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gM
	io = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	c5 = 2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[4]))))
	W = aK * 12
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	if uint32(c6) <= uint32(I) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5]))) = I + aL
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	c8 = 72
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(I)>>4)))) = uint8(c8)
	n = I
ah:
	aM = 0
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	J = da + n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gO
	Fn10109(m, n, 0, b+576)
	a = m.M
	if base.I32_wrap_i64(bw) == 4 {
		goto w
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if bx&4294967295 == 4 {
		goto w
	}
	if bw == 1 {
		bS = io
		goto ai
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gQ
	Fn9067(m, b+1808, b+560)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bS = ip
ai:
	if bx == 1 {
		aN = b + 1920
		goto aj
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gS
	Fn9067(m, b+1680, b+544)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aN = b + 1680
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	iq = *(*float64)(unsafe.Add(a, uint32(aN)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_sub(bS, iq)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_add(ir, float64(1))
al:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g1
	Fn10112(m, n, 1, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g7
	Fn9292(m, b+1808, b+448, b+432, b+416)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
j:
	bT = base.F64_add(q, float64(1))
	if base.F64_le(bT, x) != 0 {
		q = bT
		goto W
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aj
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hU
	aY = 3
	Fn9120(m, b+1808, aY)
	a = m.M
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hW
	iu = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = d + base.I32_trunc_sat_f64_u(iu)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aj
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = iv
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(hX)
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = iw
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(hY)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if aZ != 0 {
		goto am
	}
	dC = Fn10115(m, 316176)
	a = m.M
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(dC)
	hZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b))) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	Fn9394(m, b+1808, b+16, 2226840, b)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
an:
	m.G0 = b + 4112
	return
a:
	return
B:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(am)
	goto C
e:
	Fn9120(m, b+2016, 2)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d5
	goto o
D:
	if aa == 0 {
		goto e
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d3
	b8 = Fn10003(m, b+1408)
	a = m.M
	if b8 != 0 {
		goto o
	}
	goto e
V:
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if bC != 1 {
		goto ao
	}
	if bB != 1 {
		goto b
	}
	if base.F64_eq(bU, bV) != 0 {
		goto d
	}
b:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hh
	dj = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[4]))))
	Y = aP * 12
	K = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	if uint32(dk) <= uint32(K) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = K + aQ
	dl = *(*int32)(unsafe.Add(a, _consts[7]))
	dm = 72
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(K)>>4)))) = uint8(dm)
	o = K
aq:
	aR = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	L = do + o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hj
	Fn10109(m, o, 0, b+160)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if base.I32_wrap_i64(bD) == 4 {
		goto ar
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if bE&4294967295 != 4 {
		goto as
	}
ar:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hn
	Fn9070(m, b+1808, 1, b+112, b+96)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hp
at:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hv
	Fn10112(m, o, 1, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hB
	Fn9292(m, b+1808, b+64, b+48, b+32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
p:
	Fn10017(m, 42, 96968)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if ad == 1 {
		ap = b + 2032
		goto au
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ek
	Fn9067(m, b+1808, b+1344)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ap = b + 1808
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	h6 = *(*float64)(unsafe.Add(a, uint32(ap)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_sub(h6, l4)
	goto G
H:
	if ae == 1 {
		aq = b + 2032
		goto av
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
	Fn9067(m, b+1808, b+1264)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aq = b + 1808
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	h7 = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_sub(h7, l4)
	goto I
J:
	be = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bf
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	Fn9558(m, b+1808, b+1200, b+1184)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = af
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eI
	if base.I32_wrap_i64(af) != 4 {
		goto aw
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eM
	Fn9070(m, b+1808, 1, b+1152, b+1136)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eO
	goto K
aw:
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if af == 1 {
		R = b + 2016
		ai = bM
		goto s
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eQ
	Fn9067(m, b+1808, b+1168)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	R = b + 1808
	ai = bM
	goto s
L:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eW
	Fn9872(m, b+1808, b+1088)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eY
	goto M
t:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e5
	Fn9558(m, b+1808, b+1072, b+1056)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e7
	goto N
P:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fh
	Fn9872(m, b+1808, b+992)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fj
	goto Q
R:
	aj = float64(0)
	goto S
T:
	ah = 1
	goto U
f:
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bm
	bn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	Fn9292(m, b+1808, b+400, b+384, b+368)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto j
X:
	if bk == 0 {
		goto f
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fn
	cv = Fn10003(m, b+976)
	a = m.M
	if cv != 0 {
		goto Y
	}
	goto f
g:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bt
	goto h
Z:
	if base.F64_ne(q, x) != 0 {
		goto ax
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fN
	cD = 2
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[4]))))
	T = ax * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	if uint32(cE) <= uint32(E) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))) = E + ay
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	cG = 72
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(E)>>4)))) = uint8(cG)
	k = E
az:
	az = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	F = cI + k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = az
	aA = d + k
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = -2243003720663040
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fP
	Fn10109(m, k, aB, b+768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(k)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fU
	Fn9292(m, b+1808, b+752, b+736, b+720)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto j
aa:
	if j&-129 != 67 {
		goto aA
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fB
	Fn9060(m, b+1808, b+672, b+656)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fD
	goto i
u:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aB
	}
	au = 0
aC:
	f = au
	goto ab
aB:
	au = -1
	goto aC
v:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fv
	Fn9878(m, b+1808, b+640, b+624)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fx
	goto i
ac:
	if h&4398046511104 != 0 {
		aw = b + 1808
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
aA:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fH
	Fn9878(m, b+1808, b+704, b+688)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fJ
	goto i
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	s = base.F64_sub(ak, q)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = s
	if j != 72 {
		goto aD
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto x
	}
	g = base.I32_trunc_sat_f64_u(s)
aE:
	if 2147483646 < uint32(g) {
		goto y
	}
	if base.F64_ne(s, base.F64_convert_i32_u(g)) != 0 {
		goto y
	}
	il = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = base.I32_trunc_sat_f64_u(il)
	U = d + aD
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cK) <= uint32(g) {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cL) <= uint32(g) {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cM+g<<3)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i
l:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bq
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gd
	if base.I32_wrap_i64(bq) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(aD)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = br
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ge
	Fn9424(m, b+1808, b+864, g)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gg
aG:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gi
m:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if cR != 72 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	im = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cS = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(im))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(cS)
aI:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gr
	cU = 2
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[4]))))
	V = aF * 12
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	cV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	if uint32(cV) <= uint32(G) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))) = G + aG
	cW = *(*int32)(unsafe.Add(a, _consts[7]))
	cX = 72
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(G)>>4)))) = uint8(cX)
	l = G
aK:
	aH = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	H = cZ + l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	aI = d + l
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = -2243003720663040
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gt
	Fn10109(m, l, aJ, b+832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(l)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gy
	Fn9292(m, b+1808, b+816, b+800, b+784)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto j
ay:
	cH = Fn10019(m, ay, 72)
	a = m.M
	k = cH
	goto az
k:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bp
	goto l
aD:
	if j&-129 != 67 {
		goto aL
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f4
	Fn9060(m, b+1808, b+928, b+912)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f6
	goto m
x:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aM
	}
	aC = 0
aN:
	g = aC
	goto aE
aM:
	aC = -1
	goto aN
y:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fY
	Fn9878(m, b+1808, b+896, b+880)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f0
	goto m
aF:
	if i&4398046511104 != 0 {
		aE = b + 1808
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
aL:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ga
	Fn9878(m, b+1808, b+960, b+944)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gc
	goto m
aH:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gk
	Fn9872(m, b+1808, b+848)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gm
	goto aI
aJ:
	cY = Fn10019(m, aG, 72)
	a = m.M
	l = cY
	goto aK
ae:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gG
	Fn9872(m, b+1808, b+592)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gI
	goto af
ag:
	c9 = Fn10019(m, aL, 72)
	a = m.M
	n = c9
	goto ah
aO:
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bz
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gZ
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	Fn9558(m, b+1664, b+496, b+480)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto al
w:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gW
	Fn9070(m, b+1808, 1, b+528, b+512)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = by
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gX
	if by != 1 {
		goto aO
	}
	goto ak
d:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bF+-1) {
		goto aP
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto z
	}
A:
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bH
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bI
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	Fn9292(m, b+1808, b+208, b+192, b+176)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto c
ao:
	aO = base.I32_wrap_i64(bB)
	X = base.I32_wrap_i64(bC)
	if X&-129 != 67 {
		goto aQ
	}
	if aO&-129 == 67 {
		goto aR
	}
aQ:
	if X != aO {
		goto b
	}
	if X != 4 {
		goto aS
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hb
	dh = Fn10146(m, b+352, b+336)
	a = m.M
	if dh == 0 {
		goto d
	}
	goto b
aS:
	if base.I32_trunc_sat_f64_u(bU) == base.I32_trunc_sat_f64_u(bV) {
		goto d
	}
	goto b
aR:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hf
	di = Fn10130(m, b+320, b+304)
	a = m.M
	if di == 0 {
		goto b
	}
	goto d
ap:
	dn = Fn10019(m, aQ, 72)
	a = m.M
	o = dn
	goto aq
as:
	if bD == 1 {
		aS = b + 1888
		goto aT
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hr
	Fn9067(m, b+1808, b+144)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aS = b + 1808
aT:
	is = *(*float64)(unsafe.Add(a, uint32(aS)))
	if bE == 1 {
		aT = b + 1920
		goto aU
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ht
	Fn9067(m, b+1680, b+128)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aT = b + 1680
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	it = *(*float64)(unsafe.Add(a, uint32(aT)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_sub(is, it)
	goto at
z:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hF
	du = 2
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[4]))))
	Z = aU * 12
	N = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(dv) <= uint32(N) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = N + aV
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = 72
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(N)>>4)))) = uint8(dx)
	p = N
aW:
	aW = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	O = dz + p
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hH
	Fn10109(m, p, 0, b+272)
	a = m.M
	aX = d + p
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = -2243003720663040
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(p)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hM
	Fn9292(m, b+1808, b+256, b+240, b+224)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto c
aP:
	if bF == 0 {
		goto A
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hD
	dt = Fn10003(m, b+288)
	a = m.M
	if dt == 0 {
		goto A
	}
	goto z
aV:
	dy = Fn10019(m, aV, 72)
	a = m.M
	p = dy
	goto aW
am:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aZ)
	goto an
}
func Fn2929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, c, h, k, l, n, C, D, E, F, G, H int32
	var i, I, o, J, K, L, N, d, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, j int32
	var f, p, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr int32
	var g, q, r, s, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, t, cY, cZ, c0, u, v, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, w, hD, hE, hF, x, y, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie float64
	z = m.G0
	b = z - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+1648)) < 131073 {
		goto b
	}
	Fn8678(m, b+1648)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	h = e + c
	h8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = h8
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(q)
	k = base.I32_wrap_i64(q)
	if uint32(k) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	h9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = h9
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(l)
	n = e + l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))))
	ia = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = s
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cs
	Fn10157(m, b+1600, b+1504, 127168, 5807688)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cA
	Fn9876(m, b+1584, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cE
	Fn9166(m, b+1584, b+1424, 722080, b+1408, 5807760, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cI
	Fn10157(m, b+1584, b+1392, 97528, 5807832)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cK
	G = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if G == 0 {
		goto f
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cO
	Fn9166(m, b+1584, b+1376, 97528, b+1360, 5807904, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cU
	Fn9120(m, b+1584, 2)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cW
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	i = e + base.I32_trunc_sat_f64_u(ib)
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ic
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cX)
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if o != 0 {
		goto g
	}
	J = Fn10115(m, 838496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(J)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = t
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c0
	Fn9394(m, b+1584, b+1344, 2535000, b+1328)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = u
	v = 4694759344586096640
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = v
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c4
	Fn9304(m, b+1584, b+1312, b+1296, b+1280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c6
	N = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn10113(m, d+6874, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if P == N {
		goto i
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = da
	Fn9166(m, b+1584, b+1264, 721656, b+1248, 5808264, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = de
	R = Fn10113(m, d+6876, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(R)
	S = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if S == 0 {
		goto j
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = di
	Fn9166(m, b+1584, b+1232, 216864, b+1216, 5808336, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dm
	U = Fn10113(m, d+6877, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(U)
	V = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if V == 0 {
		goto k
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dq
	Fn9166(m, b+1584, b+1200, 838632, b+1184, 5808408, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = du
	X = Fn10113(m, d+6878, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if Y == 0 {
		goto l
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dy
	Fn9166(m, b+1584, b+1168, 838648, b+1152, 5808480, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dC
	aa = Fn10113(m, d+6879, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if ab == 0 {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	Fn9166(m, b+1584, b+1136, 244040, b+1120, 5808624, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dK
	ad = Fn10113(m, d+6880, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if ae == 0 {
		goto n
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dO
	Fn9166(m, b+1584, b+1104, 710216, b+1088, 5808696, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dS
	ag = Fn10113(m, d+6881, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if ah == 0 {
		goto o
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dW
	Fn9166(m, b+1584, b+1072, 538280, b+1056, 5808840, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d0
	aj = Fn10113(m, d+6883, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if ak == 0 {
		goto p
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d4
	Fn9166(m, b+1584, b+1040, 729464, b+1024, 5808912, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ea
	Fn10157(m, b+1584, b+1008, 729464, 5808984)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ec
	an = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if an == 0 {
		goto q
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eg
	Fn9166(m, b+1584, b+992, 838712, b+976, 5809056, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ek
	ap = Fn10113(m, d+6885, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aq == 0 {
		goto r
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eo
	Fn9166(m, b+1584, b+960, 436208, b+944, 5809128, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = es
	as = Fn10113(m, d+6886, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if at == 0 {
		goto s
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ew
	Fn9166(m, b+1584, b+928, 436112, b+912, 5809200, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eA
	av = Fn10113(m, d+6887, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(av)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aw == 0 {
		goto t
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eE
	Fn9166(m, b+1584, b+896, 728952, b+880, 5809272, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eI
	ay = Fn10113(m, d+6889, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ay)
	az = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if az == 0 {
		goto u
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eM
	Fn9166(m, b+1584, b+864, 728912, b+848, 5809344, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eQ
	aB = Fn10113(m, d+6891, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aC == 0 {
		goto v
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	Fn9166(m, b+1584, b+832, 729424, b+816, 5809416, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eY
	aE = Fn10113(m, d+6892, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aF == 0 {
		goto w
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e2
	Fn9166(m, b+1584, b+800, 729384, b+784, 5809488, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e6
	aH = Fn10113(m, d+6893, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aI == 0 {
		goto x
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fa
	Fn9166(m, b+1584, b+768, 729440, b+752, 5809560, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fe
	aK = Fn10113(m, d+6895, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aL == 0 {
		goto y
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fi
	Fn9166(m, b+1584, b+736, 729400, b+720, 5809632, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fm
	aN = Fn10113(m, d+6897, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aO == 0 {
		goto z
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fq
	Fn9166(m, b+1584, b+704, 729352, b+688, 5809776, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fu
	aQ = Fn10113(m, d+6898, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aR == 0 {
		goto A
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fy
	Fn9166(m, b+1584, b+672, 729568, b+656, 5809920, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fC
	aT = Fn10113(m, d+6899, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aU == 0 {
		goto B
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fG
	Fn9166(m, b+1584, b+640, 725504, b+624, 5810064, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fK
	aW = Fn10113(m, d+6900, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aX == 0 {
		goto C
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fO
	Fn9166(m, b+1584, b+608, 128088, b+592, 5810136, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fS
	aZ = Fn10113(m, d+6901, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if a0 == 0 {
		goto D
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fW
	Fn9166(m, b+1584, b+576, 725560, b+560, 5810208, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f0
	a2 = Fn10113(m, d+6902, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if a3 == 0 {
		goto E
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f4
	Fn9166(m, b+1584, b+544, 729256, b+528, 5810280, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f8
	a5 = Fn10113(m, d+6903, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if a6 == 0 {
		goto F
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gc
	Fn9166(m, b+1584, b+512, 725456, b+496, 5810352, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gg
	a8 = Fn10113(m, d+6904, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if a9 == 0 {
		goto G
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gk
	Fn9166(m, b+1584, b+480, 128576, b+464, 5810424, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gp
	bb = Fn10113(m, d+6905, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bc == 0 {
		goto H
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gt
	Fn9166(m, b+1584, b+448, 287368, b+432, 5810496, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gx
	be = Fn10113(m, d+6906, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bf == 0 {
		goto I
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gB
	Fn9166(m, b+1584, b+416, 287352, b+400, 5810568, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gF
	bh = Fn10113(m, d+6907, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bi == 0 {
		goto J
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gJ
	Fn9166(m, b+1584, b+384, 523112, b+368, 5810640, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gN
	bk = Fn10113(m, d+6908, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bl == 0 {
		goto K
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gR
	Fn9166(m, b+1584, b+352, 6328, b+336, 5810712, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gV
	bn = Fn10113(m, d+6909, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bo == 0 {
		goto L
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gZ
	Fn9166(m, b+1584, b+320, 725752, b+304, 5810784, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g3
	bq = Fn10113(m, d+6910, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bq)
	br = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if br == 0 {
		goto M
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g7
	Fn9166(m, b+1584, b+288, 123640, b+272, 5810856, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hb
	bt = Fn10113(m, d+6911, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bu == 0 {
		goto N
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hf
	Fn9166(m, b+1584, b+256, 722088, b+240, 5810928, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hj
	bw = Fn10113(m, d+6912, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bx == 0 {
		goto O
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hn
	Fn9166(m, b+1584, b+224, 153848, b+208, 5811000, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hr
	bz = Fn10113(m, d+6913, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bA == 0 {
		goto P
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hv
	Fn9166(m, b+1584, b+192, 838720, b+176, 5811144, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hz
	bC = Fn10113(m, d+6914, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bC)
	j = 2
	Fn9120(m, b+1584, j)
	a = m.M
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hB
	id = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	f = e + base.I32_trunc_sat_f64_u(id)
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ie
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(hC)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if p != 0 {
		goto Q
	}
	bD = Fn10115(m, 838760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bD)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hF
	Fn9394(m, b+1584, b+160, 2535576, b+144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
R:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = x
	y = 4693335408308649984
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = y
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	Fn9304(m, b+1584, b+128, b+112, b+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hL
	bG = Fn10113(m, d+6915, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bH == 0 {
		goto S
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	Fn9166(m, b+1584, b+80, 111672, b+64, 5811360, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hT
	bJ = Fn10113(m, d+6916, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bK == 0 {
		goto T
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hX
	Fn9166(m, b+1584, b+48, 838792, b+32, 5811576, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h1
	bM = Fn10113(m, d+6917, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bN == 0 {
		goto U
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h5
	Fn9166(m, b+1584, b+16, 838808, b, 5811792, 1)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h6
		h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h7
		m.G0 = b + 3696
		return
	}
a:
	return
U:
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
	Fn10017(m, 42, 96824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto h
Q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto R
}
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bY, a, bZ, b0, S, e, T, q, U, b1, b2, b3, V, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, W, J, X, Y, Z, aa, ab int32
	var ac, n, d, ad, cg, ch, ae, ci, K, cj, ck, cl, af, ag, cm, cn int32
	var co, cp, cq, cr, cs, ct, r, f, cu, cv, cw, cx, cy, ah, s, t int32
	var ai, cz, cA, cB, u, v, aj, cC, cD, cE, cF, w, x, ak, cG, cH int32
	var cI, al, y, z, am, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, an, A, B, ao, cX, cY, cZ, c0, c1, L, C, c2, c3 int32
	var c4, c5, D, E, ap, aq, c6 int32
	var c, F, c7, c8, c9, da, db, ar, as, dc, dd, de, df, G, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, at, dq, dr, ds, dt, du, dv, N int64
	var O, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, au, av, dG, dH, dI int64
	var dJ, H, dK, dL, dM, dN, dO, dP, dQ, dR, aw, dS, ax, ay, dT, dU int64
	var dV, dW, o, dX, dY, p, az, aA, dZ, d0, d1, d2, d3, aB, aC, aD int64
	var aE, aF, aG, aH, aI, d4, d5, aJ, d6, d7, aK, d8, d9, ea, eb, ec int64
	var ed, aL, aM, ee, aN, ef, P, aO, aP, aQ, aR, aS, eg, eh, ei, ej int64
	var ek, el, em, aT, aU, aV, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, aW, aX, aY, eA, eB, eC, eD, aZ, eE, eF, eG, eH, eI int64
	var eJ, eK, a0, a1, a2, a3, eL, eM, g, a4, eN, eO, eP, h, eQ, eR int64
	var eS, eT, eU, eV, eW, a5, a6, a7, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, i, a8, e7, e8, e9, a9, ba, j, bb, fa, fb, fc, fd, fe int64
	var bc, bd, be, ff, fg, fh, fi, bf, fj, fk, fl, fm, fn, bg, I, bh int64
	var bi, bj, bk, fo, fp, bl, bm, Q, R, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, bn, fC, fD, fE, fF, bo, bp, bq, br, k, fG int64
	var fH, fI, fJ, fK, fL, fM, bs, bt, bu, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, l, fV, fW, bv, fX, fY, fZ, f0, f1, bw, bx, by, f2, f3, f4 int64
	var f5, bz, f6, f7, f8, f9, ga, bA, bB, bC, bD, bE, bF, bG, bH, gb int64
	var gc, gd, ge, bI, gf, gg, gh, gi, gj, bJ, bK, bL, bM, bN, bO, gk int64
	var gl, gm, gn, gp, gq, gr, gs, bP, gt, gu, gv, gw, gx int64
	var gy, bQ, bR, gz, gA, bS, bT, gB, gC, bU, bV, bW, bX, gD float64
	bY = m.G0
	a = bY - 4912
	m.G0 = a
	if 33030144 <= uint32(a+2864) {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bZ-(a+2864)) < 131073 {
		goto j
	}
	Fn8678(m, a+2864)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	S = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	T = Fn10106(m, S, 2)
	b = m.M
	q = e + T
	*(*int32)(unsafe.Add(b, uint32(q))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(T)
	F = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = F
	c7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c7
	if F == c {
		goto k
	}
	gy = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	U = base.I32_trunc_sat_f64_u(gy)
	if F != 7 {
		goto t
	}
	if U == 0 {
		goto k
	}
t:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(b, _consts[12]))
	b3 = Fn10113(m, b2+5979, b1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(b3)
	V = base.I32_wrap_i64(F)
	if V == 81 {
		goto u
	}
	if V != 72 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(e+U)+12))
	if b4 == 0 {
		goto w
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = da
	db = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = db
	Fn10157(m, a+2752, a+1616, 97256, 5495496)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = as
	dc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	dd = *(*int64)(unsafe.Add(b, uint32(l3)))
	de = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dc
	Fn9870(m, a+2784, a+1600, a+1584, a+1568)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
x:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = dn
l:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aw
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = dS
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ax
	ay = aw & 4294967295
	if ay == 72 {
		goto y
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dU
	Fn9115(m, a+2816, a+1440)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dW
	Fn10116(m, a+1424)
	b = m.M
y:
	gz = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	W = base.I32_trunc_sat_f64_u(gz)
	J = e + W
	X = a + 1936
	Y = a + 2016
	Z = a + 2432
	aa = a + 2480
	ab = a + 2160
	ac = a + 2288
	n = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	d = 0
b:
	if ay != 72 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(b, uint32(J)))
	if ad <= d {
		goto c
	}
	if uint32(ad) <= uint32(d) {
		goto d
	}
	cg = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(cg) <= uint32(d) {
		goto d
	}
	ch = *(*int32)(unsafe.Add(b, uint32(J)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+ch+d<<3)))
	if o == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = o
e:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aM
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ee
	if base.I32_wrap_i64(aM) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(W)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aN
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ef
	Fn9424(m, a+2768, a+1216, d)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
B:
	r = a + 2768
	f = d + 1
f:
	P = *(*int64)(unsafe.Add(b, uint32(r)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = P
	aO = *(*int64)(unsafe.Add(b, uint32(r)))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = P
	switch base.I32_wrap_i64(P) + -1 {
	case 0:
		goto C
	default:
	case 4:
		goto D
	}
	bg = 4694482336375373824
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bg
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = I
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = I
	Fn9329(m, a+2608, a+640, a+624)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bi
	Fn8778(m, a+2080, a+608)
	b = m.M
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(bk+-1) {
		goto E
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto m
	}
n:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fz
	Fn8800(m, a+2608, a+512, a+496)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fB
F:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if 1 < uint64(bn+-1) {
		goto G
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto o
	}
p:
	cY = *(*int32)(unsafe.Add(b, uint32(q)))
	if cY == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if cZ == 0 {
		goto H
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bB
	bC = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bD
	Fn9303(m, a+2608, a+224, a+208, -378767545)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bF
	bG = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bG
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bE
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gc
	Fn9870(m, a+2608, a+192, a+176, a+160)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ge
q:
	c3 = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if c3 == 0 {
		goto I
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bK
	bL = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bM
	Fn9303(m, a+2608, a+112, a+96, -378767545)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bN
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gn
	Fn9870(m, a+2608, a+80, a+64, a+48)
	b = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		gp = *(*int64)(unsafe.Add(b, uint32(a)+2616))
		*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gp
		gq = *(*int64)(unsafe.Add(b, uint32(a)+2608))
		*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gq
		d = f
		goto b
	}
a:
	return
r:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = dR
	goto l
g:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = H
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = H
	Fn9106(m, a+2608, a+1664, a+1648, a+1632)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = dP
	goto r
k:
	Fn10017(m, 42, 97192)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dF
	Fn10157(m, a+2720, a+1504, 97256, 6291672)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = av
	dG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	dH = *(*int64)(unsafe.Add(b, uint32(l3)))
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dG
	Fn9870(m, a+2800, a+1488, a+1472, a+1456)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto l
u:
	do = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dp
	Fn8778(m, a+2576, a+1760)
	b = m.M
	at = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(at+-1) {
		goto J
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto s
	}
	goto g
w:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = G
	dg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = G
	Fn8733(m, a+2608, a+1552, a+1536, a+1520)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = dl
	goto x
s:
	ds = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dv
	Fn10157(m, a+2608, a+1728, 97256, 5495568)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = N
	dw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dz
	Fn9870(m, a+2608, a+1712, a+1696, a+1680)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = dB
	goto r
J:
	if at == 0 {
		goto g
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dr
	b8 = Fn10003(m, a+1744)
	b = m.M
	if b8 == 0 {
		goto g
	}
	goto s
d:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aL
	goto e
c:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if d1 != 0 {
		goto K
	}
	gB = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	if base.I32_trunc_sat_f64_u(gB) == 0 {
		goto L
	}
K:
	Fn10117(m)
	b = m.M
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = d3
	Fn9116(m, a+2608, a+1376)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
L:
	co = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if co == 0 {
		goto M
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aC
	aD = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aE
	Fn9303(m, a+2608, a+1360, a+1344, -2121884290)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aG
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aF
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = d5
	Fn9870(m, a+2832, a+1328, a+1312, a+1296)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
N:
	cs = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if cs == 0 {
		goto O
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eb
	Fn10004(m, l0, a+1248, a+1232)
	b = m.M
P:
	m.G0 = a + 4912
	return
z:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dY
	Fn9207(m, a+2736, a+1408)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	gA = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	K = e + base.I32_trunc_sat_f64_u(gA)
	cj = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(cj) < 3 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(ck) <= 2 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+cl)+16))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = p
i:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if 1 < uint64(aA+-1) {
		goto R
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		r = a + 2736
		f = d
		goto f
	}
	goto c
A:
	if o&4398046511104 != 0 {
		ae = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
h:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = az
	goto i
Q:
	if p&4398046511104 != 0 {
		af = a + 2528
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
R:
	ag = a + 2736
	if aA == 0 {
		r = ag
		f = d
		goto f
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d0
	cm = Fn10003(m, a+1392)
	b = m.M
	if cm == 0 {
		r = ag
		f = d
		goto f
	}
	goto c
M:
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aJ
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d7
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aJ
	Fn9192(m, a+2832, a+1280, a+1264)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto N
O:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ed
	goto P
D:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = eK
	gC = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	cA = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(gC))+12))
	if cA == 0 {
		goto S
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = a0
	Fn10157(m, a+2608, a+1200, 111680, 5495640)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = a2
	u = Fn10049(m, n, 72)
	b = m.M
	v = e + u
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = u + 16
	aj = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = aj
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eM
	Fn10109(m, u, aj, a+1184)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v))) = 1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = g
	a4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = g
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eP
	Fn9185(m, a+2688, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = h
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eR
	Fn8818(m, a+2672, a+1104, a+1088, a+1072)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if eS&4294967167 != 67 {
		goto T
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eU
U:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = a6
	*(*int64)(unsafe.Add(b, uint32(ac))) = a6
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = a5
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4672774884466622464
	Fn10143(m, a+2640, 3, a+2272)
	b = m.M
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e2
	Fn9870(m, a+2608, a+1040, a+1024, a+1008)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = e4
	d = f
	goto b
C:
	cu = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if cu == 0 {
		goto V
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aQ
	aR = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aS
	Fn9303(m, a+2608, a+800, a+784, -378767545)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if ei&4294967167 != 67 {
		goto W
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ek
X:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = aU
	*(*int64)(unsafe.Add(b, uint32(aa))) = aU
	*(*int64)(unsafe.Add(b, uint32(aa)+8)) = aT
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4672774884466622464
	Fn10143(m, a+2704, 3, a+2464)
	b = m.M
	en = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = es
	Fn9870(m, a+2608, a+752, a+736, a+720)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = eu
	d = f
	goto b
V:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if ev&4294967167 != 67 {
		goto Y
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ex
Z:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aX
	*(*int64)(unsafe.Add(b, uint32(Z))) = aX
	*(*int64)(unsafe.Add(b, uint32(Z)+8)) = aW
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4672774884466622464
	ah = a + 2608
	Fn10143(m, ah, 3, a+2416)
	b = m.M
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = eB
	s = Fn10049(m, n, 72)
	b = m.M
	t = e + s
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = s + 16
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(t))) = ai
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eD
	Fn10109(m, s, ai, a+688)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(t))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(s)
	aZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aZ
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eG
	Fn9301(m, ah, a+672, a+656)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = eI
	d = f
	goto b
W:
	el = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = em
	Fn9072(m, a+2608, a+768)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto X
Y:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ez
	Fn9072(m, a+2608, a+704)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto Z
S:
	w = Fn10049(m, n, 72)
	b = m.M
	x = e + w
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = w + 16
	ak = 0
	*(*int32)(unsafe.Add(b, uint32(x))) = ak
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e6
	Fn10109(m, w, ak, a+992)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(x))) = 1
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(w)
	a8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = i
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e9
	Fn9185(m, a+2608, a+976, a+960, a+944, a+928)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ba
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a9
	Fn8818(m, a+2608, a+912, a+896, a+880)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bb
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fa
	if bb&4294967167 != 67 {
		goto aa
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fc
ab:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bd
	*(*int64)(unsafe.Add(b, uint32(ab))) = bd
	*(*int64)(unsafe.Add(b, uint32(ab)+8)) = bc
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 4672774884466622464
	al = a + 2608
	Fn10143(m, al, 3, a+2144)
	b = m.M
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = fg
	y = Fn10049(m, n, 72)
	b = m.M
	z = e + y
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = y + 16
	am = 0
	*(*int32)(unsafe.Add(b, uint32(z))) = am
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fi
	Fn10109(m, y, am, a+848)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(z))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(y)
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bf
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fl
	Fn9301(m, al, a+832, a+816)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fn
	d = f
	goto b
T:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eW
	Fn9072(m, a+2608, a+1056)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto U
aa:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fe
	Fn9072(m, a+2608, a+864)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ab
m:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bl
	Fn10157(m, a+2608, a+576, 97168, 5495712)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = Q
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ft
	Fn9870(m, a+2608, a+560, a+544, a+528)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fv
	goto F
E:
	if bk == 0 {
		goto n
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fp
	cL = Fn10003(m, a+592)
	b = m.M
	if cL == 0 {
		goto n
	}
	goto m
o:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = fF
	gD = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	cQ = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(gD))+12))
	if cQ == 0 {
		goto ac
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bo
	Fn10157(m, a+2608, a+464, 111680, 5495784)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = br
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bq
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fH
	Fn8818(m, a+2656, a+448, a+432, a+416)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if fI&4294967167 != 67 {
		goto ad
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fK
ae:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bt
	*(*int64)(unsafe.Add(b, uint32(Y))) = bt
	*(*int64)(unsafe.Add(b, uint32(Y)+8)) = bs
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 4672774884466622464
	Fn10143(m, a+2624, 3, a+2000)
	b = m.M
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fS
	Fn9870(m, a+2608, a+384, a+368, a+352)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fU
	d = f
	goto b
G:
	if bn == 0 {
		goto p
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fD
	cP = Fn10003(m, a+480)
	b = m.M
	if cP == 0 {
		goto p
	}
	goto o
ac:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = l
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	Fn8818(m, a+2608, a+336, a+320, a+304)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bv
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = fX
	if bv&4294967167 != 67 {
		goto af
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fZ
ag:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	*(*int64)(unsafe.Add(b, uint32(X))) = bx
	*(*int64)(unsafe.Add(b, uint32(X)+8)) = bw
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4672774884466622464
	an = a + 2608
	Fn10143(m, an, 3, a+1920)
	b = m.M
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = f3
	A = Fn10049(m, n, 72)
	b = m.M
	B = e + A
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(B)+4)) = A + 16
	ao = 0
	*(*int32)(unsafe.Add(b, uint32(B))) = ao
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f5
	Fn10109(m, A, ao, a+272)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(B))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(A)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bz
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f8
	Fn9301(m, an, a+256, a+240)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ga
	d = f
	goto b
ad:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fM
	Fn9072(m, a+2608, a+400)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto ae
af:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f1
	Fn9072(m, a+2608, a+288)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto ag
H:
	L = Fn10049(m, n, 72)
	b = m.M
	C = e + L
	*(*int64)(unsafe.Add(b, uint32(C)+16)) = -536561674243040
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = L + 16
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(L)
	bI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bI
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gh
	Fn9301(m, a+2608, a+144, a+128)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gj
	goto q
I:
	D = Fn10049(m, n, 72)
	b = m.M
	E = e + D
	*(*int64)(unsafe.Add(b, uint32(E)+8)) = 2
	ap = 16
	*(*int32)(unsafe.Add(b, uint32(E)+4)) = D + ap
	aq = 0
	*(*int32)(unsafe.Add(b, uint32(E))) = aq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gs
	Fn10109(m, D, aq, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(E))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(D)
	bP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bP
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a))) = gv
	Fn9301(m, a+2608, a+ap, a)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gx
	d = f
	goto b
}
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bN, a, bO, bP, bQ, d, h, k, l, bR, bS, ac, bT, bU, bV, n int32
	var bW, bX, ad, bY, bZ, b0, b1, ae, b2, o, b3, af, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, ag, ah, ai, cf, aj, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, ak, cv, al, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, am, cH, an, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, ao, G, H, ap, cU, e, aq, cV int32
	var cW, ar, cX, I, cY, cZ, c0, as, at, c1, c2, c3, i, j, c4, p int32
	var J, c5, au, av, aw, c6, c7, c8, c9, q, r, ax, da, db, dc int32
	var c, ay, az, dd, de, aA, df, dg, dh, s, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, aB, ds, dt, du, t, dv, dw, dx, dy, dz, dA, aC int64
	var aD, dB, dC, K, aE, aF, aG, aH, dD, dE, dF, dG, u, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, aI, dR, dS, aJ, aK, L, N, dT, dU int64
	var dV, dW, dX, dY, aL, aM, aN, aO, dZ, d0, d1, d2, v, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, w, ed, aP, aQ, aR, aS, ee, ef, eg int64
	var eh, x, ei, ej, ek, el, em, en, eo, ep, eq, er, aT, es, et, aU int64
	var aV, O, P, eu, ev, ew, ex, ey, ez, aW, aX, aY, aZ, eA, eB, eC int64
	var eD, eE, eF, y, eG, eH, eI, eJ, eK, eL, eM, eN, a0, eO, eP, eQ int64
	var a1, z, a2, eR, eS, eT, eU, a3, A, eV, a4, a5, Q, R, eW, eX int64
	var eY, eZ, e0, e1, B, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, a6 int64
	var fc, fd, a7, a8, S, T, fe, ff, fg, fh, fi, fj, a9, ba, U, V int64
	var fk, fl, fm, fn, fo, fp, C, fq, fr, fs, ft, fu, fv, fw, fx, D int64
	var fy, bb, bc, W, X, fz, fA, fB, fC, fD, fE, E, fF, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, bd, fP, fQ, be, bf, Y, Z, fR, fS, fT int64
	var fU, fV, fW, bg, bh, fX, fY, fZ, f0, f1, f2, f3, f4, F, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, bi, gd, bj, bk, ge, gf, gg, gh, gi, f int64
	var gj, gk, g, bl, bm, gl, gm, gn, gp, gq, bn, bo, gr, bp, gs, gt int64
	var gu, bq, br, gv, gw, gx, bs, gy, bt, bu, aa, ab, gz, gA, gB, gC int64
	var gD, gE, gF, gG, bv, gH, gI, gJ, gK, gL, gM, gN, bw, bx, by, bz int64
	var gO, gP, gQ, gR, gS, gT, bA int64
	var gU, bB, gV, gW, gX, bC, bD, gY, bE, bF, bG, gZ, g0, bH, bI, g1 float64
	var bJ, bK, g2, g3, g4, bL, bM, g5, g6, g7 float64
	bN = m.G0
	a = bN - 4528
	m.G0 = a
	if 33030144 <= uint32(a+2480) {
		goto l
	}
	bO = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bO-(a+2480)) < 131073 {
		goto l
	}
	Fn8678(m, a+2480)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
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
	bQ = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	h = Fn10114(m, bQ, 2)
	b = m.M
	k = d + h
	gU = *(*float64)(unsafe.Add(b, uint32(l1)))
	*(*float64)(unsafe.Add(b, uint32(k)+24)) = gU
	ay = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*uint8)(unsafe.Add(b, uint32(k)+32)) = uint8(ay)
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto F
	}
	Fn10056(m, h)
	b = m.M
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 2
	az = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if az == 6 {
		goto G
	}
	bB = float64(0)
H:
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = bB
	if az != 6 {
		goto I
	}
	dd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = de
	Fn9120(m, a+2416, 2)
	b = m.M
	gV = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	l = d + base.I32_trunc_sat_f64_u(gV)
	bR = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(bR)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4692043550865489920
	bS = 1
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bS)
	ac = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[14])))
	if ac != 0 {
		goto J
	}
	bT = Fn10115(m, 750992)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(bT)
	aA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aA
	df = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dh
	Fn9394(m, a+2256, a+176, 2495400, a+160)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
K:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = s
	di = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	dk = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dn
	Fn9876(m, a+2256, a+144, a+128, a+112, a+96)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dp
	Fn9120(m, a+2256, 2)
	b = m.M
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dr
	gW = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	n = d + base.I32_trunc_sat_f64_u(gW)
	bW = 195
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(bW)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4683885724343205888
	bX = 1
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(bX)
	ad = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[15])))
	if ad != 0 {
		goto L
	}
	bY = Fn10115(m, 751016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(bY)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = du
	Fn9394(m, a+2256, a+80, 2495472, a+64)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
M:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = t
	dv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	dx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a))) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dA
	Fn9876(m, a+2256, a+48, a+32, a+16, a)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
m:
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(b, uint32(l0))) = bA
	m.G0 = a + 4528
	return
a:
	return
G:
	bB = float64(1)
	goto H
I:
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aC
	aD = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aD
	dB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aC
	Fn9888(m, a+2464, a+1872, a+1856)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if K == 0 {
		goto n
	}
	gX = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	ae = base.I32_trunc_sat_f64_u(gX)
	if K != 7 {
		goto N
	}
	if ae == 0 {
		goto n
	}
N:
	b2 = 0
	o = *(*int32)(unsafe.Add(b, _consts[12]))
	b3 = Fn10113(m, o+6150, b2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(b3)
	af = base.I32_wrap_i64(K)
	if af == 81 {
		goto O
	}
	if af != 72 {
		goto P
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(d+ae)+12))
	if b4 == 0 {
		goto Q
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aE
	Fn10157(m, a+2368, a+1696, 129848, 5558712)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aG
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dG
	Fn9870(m, a+2416, a+1680, a+1664, a+1648)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
R:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dO
o:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4680865091023798272
	ag = 0
	ah = Fn10106(m, ag, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ah))) = ag
	w = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = w
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ed
	if w == 0 {
		goto p
	}
	gY = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	ai = base.I32_trunc_sat_f64_u(gY)
	if w != 7 {
		goto S
	}
	if ai == 0 {
		goto p
	}
S:
	cf = Fn10113(m, o+6151, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(cf)
	aj = base.I32_wrap_i64(w)
	if aj == 81 {
		goto T
	}
	if aj != 72 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(b, uint32(d+ai)+12))
	if cg == 0 {
		goto V
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aP
	Fn10157(m, a+2352, a+1376, 97256, 5558856)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aR
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eh
	Fn9870(m, a+2384, a+1360, a+1344, a+1328)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
W:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ep
q:
	bG = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = bG
	a0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = a0
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eQ
	Fn9212(m, a+2256, a+1200, a+1184)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn9360(m)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = bG
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(cs)
	a1 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a1
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = z
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a2
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eU
	Fn9894(m, a+2256, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	gZ = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(a3)
	*(*float64)(unsafe.Add(b, uint32(k)+8)) = gZ
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto X
	}
	Fn10056(m, h)
	b = m.M
X:
	A = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = A
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = eV
	if A == 0 {
		goto r
	}
	g0 = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	ak = base.I32_trunc_sat_f64_u(g0)
	if A != 7 {
		goto Y
	}
	if ak == 0 {
		goto r
	}
Y:
	cv = Fn10113(m, o+6152, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(cv)
	al = base.I32_wrap_i64(A)
	if al == 81 {
		goto Z
	}
	if al != 72 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(b, uint32(d+ak)+12))
	if cw == 0 {
		goto ab
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a4
	Fn10157(m, a+2256, a+960, 97256, 5559000)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = Q
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eZ
	Fn9870(m, a+2256, a+944, a+928, a+912)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = e1
ac:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = e9
s:
	D = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = D
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fy
	if D == 0 {
		goto t
	}
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	am = base.I32_trunc_sat_f64_u(g1)
	if D != 7 {
		goto ad
	}
	if am == 0 {
		goto t
	}
ad:
	cH = Fn10113(m, o+6153, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(cH)
	an = base.I32_wrap_i64(D)
	if an == 81 {
		goto ae
	}
	if an != 72 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(b, uint32(d+am)+12))
	if cI == 0 {
		goto ag
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bb
	Fn10157(m, a+2256, a+640, 97256, 5559216)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = W
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fC
	Fn9870(m, a+2256, a+624, a+608, a+592)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fE
ah:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fM
u:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bi
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gd
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bj
	bk = bi & 4294967295
	if bk == 72 {
		goto ai
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gf
	Fn9115(m, a+2448, a+464)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gh
	Fn10116(m, a+448)
	b = m.M
ai:
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	ao = base.I32_trunc_sat_f64_u(g2)
	G = d + ao
	g3 = *(*float64)(unsafe.Add(b, uint32(l1)))
	gi = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if gi == 7 {
		goto aj
	}
	H = 0
ak:
	ap = d + H
	cU = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	e = 0
v:
	if bk != 72 {
		goto al
	}
	aq = *(*int32)(unsafe.Add(b, uint32(G)))
	if aq <= e {
		goto b
	}
	if uint32(aq) <= uint32(e) {
		goto c
	}
	cV = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(cV) <= uint32(e) {
		goto c
	}
	cW = *(*int32)(unsafe.Add(b, uint32(G)+4))
	f = *(*int64)(unsafe.Add(b, uint32(d+cW+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = f
d:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bo
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gr
	if base.I32_wrap_i64(bo) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(ao)
	bp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bp
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gs
	Fn9424(m, a+2256, a+384, e)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gu
an:
	i = a + 2384
	j = e + 1
e:
	bq = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bq
	if H != 0 {
		goto ao
	}
	p = 0
ap:
	if p == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(b, uint32(d+5559360+p<<2&28)))
	if int32(uint32(J)>>16) != p {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(ap)+12))
	au = d + c5
	av = J & 65535
	aw = av << 3
	gv = int64(*(*uint8)(unsafe.Add(b, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gv
	g6 = *(*float64)(unsafe.Add(b, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = g6
aq:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bs
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gy
	if base.I32_wrap_i64(bs) != 72 {
		goto ar
	}
	g7 = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	c7 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(g7))+12))
	if c7 == 0 {
		goto as
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bt
	Fn10157(m, a+2256, a+288, 111680, 5559432)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aa
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gC
	Fn9870(m, a+2256, a+272, a+256, a+240)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gE
at:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gN
	e = j
	goto v
J:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(ac)
	goto K
L:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(ad)
	goto M
x:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ea
	goto o
f:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = v
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = v
	Fn9052(m, a+2256, a+1744, a+1728, a+1712)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d8
	goto x
n:
	Fn10017(m, 42, 97192)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aL
	Fn10157(m, a+2336, a+1584, 129848, 6299592)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aN
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d2
	Fn9870(m, a+2432, a+1568, a+1552, a+1536)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto o
O:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dQ
	Fn8778(m, a+2160, a+1840)
	b = m.M
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if 1 < uint64(aI+-1) {
		goto au
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto y
	}
	goto f
Q:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = u
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = u
	Fn8724(m, a+2256, a+1632, a+1616, a+1600)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dM
	goto R
y:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aJ
	Fn10157(m, a+2256, a+1808, 129848, 5558784)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = L
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dW
	Fn9870(m, a+2256, a+1792, a+1776, a+1760)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dY
	goto x
au:
	if aI == 0 {
		goto f
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dS
	b8 = Fn10003(m, a+1824)
	b = m.M
	if b8 == 0 {
		goto f
	}
	goto y
z:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = eN
	goto q
g:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = y
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = y
	Fn9106(m, a+2256, a+1424, a+1408, a+1392)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eL
	goto z
p:
	Fn10017(m, 42, 97192)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aW
	Fn10157(m, a+2320, a+1264, 97256, 6299664)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aY
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eD
	Fn9870(m, a+2256, a+1248, a+1232, a+1216)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = eF
	goto q
T:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = er
	Fn8778(m, a+2112, a+1520)
	b = m.M
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if 1 < uint64(aT+-1) {
		goto av
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto A
	}
	goto g
V:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = x
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = x
	Fn8733(m, a+2256, a+1312, a+1296, a+1280)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = en
	goto W
A:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aU
	Fn10157(m, a+2256, a+1488, 97256, 5558928)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = O
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ex
	Fn9870(m, a+2256, a+1472, a+1456, a+1440)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ez
	goto z
av:
	if aT == 0 {
		goto g
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = et
	ck = Fn10003(m, a+1504)
	b = m.M
	if ck == 0 {
		goto g
	}
	goto A
B:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fx
	goto s
h:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = C
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = C
	Fn9106(m, a+2256, a+1008, a+992, a+976)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fv
	goto B
r:
	Fn10017(m, 42, 97192)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a9
	Fn10157(m, a+2256, a+848, 97256, 6299736)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = U
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fn
	Fn9870(m, a+2256, a+832, a+816, a+800)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fp
	goto s
Z:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fb
	Fn8778(m, a+2000, a+1104)
	b = m.M
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if 1 < uint64(a6+-1) {
		goto aw
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto C
	}
	goto h
ab:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = B
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = B
	Fn8733(m, a+2256, a+896, a+880, a+864)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = e7
	goto ac
C:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a7
	Fn10157(m, a+2256, a+1072, 97256, 5559072)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = S
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fh
	Fn9870(m, a+2256, a+1056, a+1040, a+1024)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fj
	goto B
aw:
	if a6 == 0 {
		goto h
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fd
	cA = Fn10003(m, a+1088)
	b = m.M
	if cA == 0 {
		goto h
	}
	goto C
D:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gc
	goto u
i:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = F
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = F
	Fn9106(m, a+2256, a+688, a+672, a+656)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ga
	goto D
t:
	Fn10017(m, 42, 97192)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bg
	Fn10157(m, a+2288, a+528, 97256, 6299808)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f2
	Fn9870(m, a+2256, a+512, a+496, a+480)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = f4
	goto u
ae:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fO
	Fn8778(m, a+1952, a+784)
	b = m.M
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(bd+-1) {
		goto ax
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto E
	}
	goto i
ag:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = E
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = E
	Fn8733(m, a+2256, a+576, a+560, a+544)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fK
	goto ah
E:
	be = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = be
	Fn10157(m, a+2256, a+752, 97256, 5559288)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Y
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fU
	Fn9870(m, a+2256, a+736, a+720, a+704)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fW
	goto D
ax:
	if bd == 0 {
		goto i
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fQ
	cM = Fn10003(m, a+768)
	b = m.M
	if cM == 0 {
		goto i
	}
	goto E
aj:
	H = base.I32_trunc_sat_f64_u(g3)
	goto ak
c:
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bn
	goto d
b:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	if gn != 0 {
		goto ay
	}
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	if base.I32_trunc_sat_f64_u(g5) == 0 {
		goto m
	}
ay:
	Fn10117(m)
	b = m.M
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gq
	Fn9116(m, a+2256, a+400)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto m
al:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gk
	Fn9207(m, a+2304, a+432)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g4 = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	I = d + base.I32_trunc_sat_f64_u(g4)
	cY = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(cY) < 3 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(cZ) <= 2 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(I)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+c0)+16))
	if g == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(g) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = g
k:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if 1 < uint64(bm+-1) {
		goto aA
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		i = a + 2304
		j = e
		goto e
	}
	goto b
am:
	if f&4398046511104 != 0 {
		ar = a + 2256
		*(*int64)(unsafe.Add(b, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
j:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bl
	goto k
az:
	if g&4398046511104 != 0 {
		as = a + 1904
		*(*int64)(unsafe.Add(b, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto k
aA:
	at = a + 2304
	if bm == 0 {
		i = at
		j = e
		goto e
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gm
	c1 = Fn10003(m, a+416)
	b = m.M
	if c1 == 0 {
		i = at
		j = e
		goto e
	}
	goto b
ao:
	c4 = int32(*(*uint16)(unsafe.Add(b, uint32(ap)+6)))
	p = c4
	goto ap
w:
	gw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gx
	Fn9162(m, a+2256, a+368, 439728, 5559360)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aq
ar:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bw
	Fn10157(m, a+2256, a+352, 111680, 6299880)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = by
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gR
	Fn9870(m, a+2256, a+336, a+320, a+304)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gT
	e = j
	goto v
as:
	q = Fn10049(m, cU, 72)
	b = m.M
	r = d + q
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = q + 16
	ax = 0
	*(*int32)(unsafe.Add(b, uint32(r))) = ax
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gG
	Fn10109(m, q, ax, a+224)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(q)
	bv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bv
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gJ
	Fn9301(m, a+2256, a+208, a+192)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gL
	goto at
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, bG, bH, bI, X, c, e, bJ, f, D, bK, Y, Z, aa, bL int32
	var bM, bN, ab, g, bO, h, E, bP, ac, ad, ae, bQ, bR, bS, bT, af int32
	var i, bU, j, F, bV, ag, ah, ai, bW, bX, bY, bZ, b0, b1, aj, k int32
	var b2, l, G, b3, ak, al, am, b4, b5, b6, an, n, b7, o, H, b8 int32
	var ao, ap, aq, b9, ar, p, ca, q, I, cb, as, at, au, cc, cd, av int32
	var r, ce, s, J, cf, aw, ax, ay, cg, ch, ci, az, t, cj, u, K int32
	var ck, aA, aB, aC, cl, cm, cn, aD, v, co, w, L, cp, aE, aF, aG int32
	var cq, cr, aH, x, cs, y, N, ct, aI, aJ, aK, cu, aL, cv, cw, cx int32
	var aM, z, cy, A, O, cz, aN, aO, aP, cA, cB, aQ, B, cC, C, P int32
	var cD, aR, aS, aT, cE, cF, cG int32
	var d, cH, cI, cJ, cK, cL, cM, aU, aV, aW, aX, cN, cO, aY, cP, cQ int64
	var cR, cS, cT, cU, Q, R, aZ, a0, cV, cW, a1, cX, cY, a2, a3, cZ int64
	var c0, c1, c2, c3, c4, a4, a5, a6, c5, c6, a7, c7, c8, c9, da, db int64
	var dc, dd, de, a8, df, dg, dh, di, dj, dk, dl, dm, dn, do, S, T int64
	var dp, dq, dr, ds, dt, du, dv, dw, a9, ba, dx, dy, dz, dA, dB, dC int64
	var U, V, dD, dE, dF, dG, dH, dI, dJ, dK, bb, bc, bd, be, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, bf, bg, bh, bi, dX, dY int64
	var bj, dZ, d0, d1, d2, d3, d4, W, d5, d6, d7, d8, d9, ea, eb, bk int64
	var bl, bm, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, bn, bo, bp, bq, eu, ev, ew, ex, ey, ez int64
	var eA, eB, br, bs, eC, eD, bt, bu, eE, eF, bv, bw, bx, by, bz, bA float64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bB, bC, eQ, eR, bD, bE float64
	var eS, eT, eU, eV, eW, eX float64
	bF = m.G0
	b = bF - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bG-(b+1280)) < 131073 {
		goto i
	}
	Fn8678(m, b+1280)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
i:
	d = 0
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
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cI
	Fn9907(m, b+3344, b+928)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto y
	}
	e = X
z:
	if e == 0 {
		f = X
		goto A
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bJ
A:
	if f == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(D)>>16) != f {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Y = c + bK
	Z = D & 65535
	aa = Z << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cK
	eB = *(*float64)(unsafe.Add(a, uint32(Y+aa+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eB
B:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aW
	aX = 4637159503819702272
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cN
	Fn9870(m, b+1072, b+896, b+880, b+864)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aY+-1) {
		goto C
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto c
	}
d:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	a3 = 4637159503819702272
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a3
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	Fn9906(m, b+1216, b+752, b+736)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto D
	}
	i = af
E:
	if i == 0 {
		j = af
		goto F
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bU
F:
	if j == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(F)>>16) != j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bV
	ah = F & 65535
	ai = ah << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c2
	eF = *(*float64)(unsafe.Add(a, uint32(ag+ai+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eF
G:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a4
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a6+-1) {
		goto H
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto e
	}
I:
	bx = float64(291776)
J:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bx
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c9
	Fn9870(m, b+3344, b+688, b+672, b+656)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dd
	Fn9907(m, b+3344, b+640)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	de = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a8+-1) {
		goto K
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto f
	}
L:
	bA = float64(46288)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bA
	if de == 0 {
		goto N
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dk
	Fn9166(m, b+1232, b+608, 148520, b+592, 3326424, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dl == 7 {
		goto O
	}
	k = aj
P:
	if k == 0 {
		l = aj
		goto Q
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = b2
Q:
	if l == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[18])))
	if int32(uint32(G)>>16) != l {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ak = c + b3
	al = G & 65535
	am = al << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dm
	eH = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eH
R:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	Fn9870(m, l0, b+560, b+544, b+528)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
S:
	m.G0 = b + 3360
	return
a:
	return
y:
	e = base.I32_trunc_sat_f64_u(eA)
	goto z
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cM
	Fn9162(m, b+3344, b+912, 267832, 3326208)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto B
T:
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto U
	}
	n = an
V:
	if n == 0 {
		o = an
		goto W
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b7
W:
	if o == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[19])))
	if int32(uint32(H)>>16) != o {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ao = c + b8
	ap = H & 65535
	aq = ap << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = du
	eJ = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eJ
X:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a9
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dy
	ar = 0
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto Y
	}
	p = ar
Z:
	if p == 0 {
		q = ar
		goto aa
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = ca
aa:
	if q == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[20])))
	if int32(uint32(I)>>16) != q {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	as = c + cb
	at = I & 65535
	au = at << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dA
	eL = *(*float64)(unsafe.Add(a, uint32(as+au+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eL
ab:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	Fn9870(m, b+1136, b+480, b+464, b+448)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	av = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dH == 7 {
		goto ac
	}
	r = av
ad:
	if r == 0 {
		s = av
		goto ae
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ce
ae:
	if s == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(J)>>16) != s {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aw = c + cf
	ax = J & 65535
	ay = ax << 3
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dI
	eN = *(*float64)(unsafe.Add(a, uint32(aw+ay+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eN
af:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	Fn10157(m, b+1104, b+416, 245552, 3326784)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bd
	be = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = be
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dN
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	Fn9933(m, b+1184, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	az = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dT == 7 {
		goto ag
	}
	t = az
ah:
	if t == 0 {
		u = az
		goto ai
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cj
ai:
	if u == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[22])))
	if int32(uint32(K)>>16) != u {
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aA = c + ck
	aB = K & 65535
	aC = aB << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dU
	eP = *(*float64)(unsafe.Add(a, uint32(aA+aC+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eP
aj:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bh
	bi = 4636878028842991616
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dX
	Fn9870(m, b+976, b+304, b+288, b+272)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(bj+-1) {
		goto ak
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto q
	}
b:
	aQ = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eq == 7 {
		goto al
	}
	B = aQ
am:
	if B == 0 {
		C = aQ
		goto an
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cC
an:
	if C == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[23])))
	if int32(uint32(P)>>16) != C {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aR = c + cD
	aS = P & 65535
	aT = aS << 3
	er = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = er
	eX = *(*float64)(unsafe.Add(a, uint32(aR+aT+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eX
s:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bp
	bq = 4682410454616637440
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bq
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto S
c:
	ab = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto ao
	}
	g = ab
ap:
	if g == 0 {
		h = ab
		goto aq
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bO
aq:
	if h == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(E)>>16) != h {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + bP
	ad = E & 65535
	ae = ad << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cS
	eD = *(*float64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eD
ar:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Q
	aZ = 4636596553866280960
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cV
	Fn9870(m, b+1040, b+816, b+800, b+784)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(a1+-1) {
		goto as
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto d
	}
	goto g
C:
	if aY == 0 {
		goto c
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cQ
	bN = Fn10003(m, b+848)
	a = m.M
	if bN != 0 {
		goto d
	}
	goto c
ao:
	g = base.I32_trunc_sat_f64_u(eC)
	goto ap
t:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
	Fn9162(m, b+3344, b+832, 267832, 3326280)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ar
as:
	if a1 == 0 {
		goto g
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	bS = Fn10003(m, b+768)
	a = m.M
	if bS == 0 {
		goto g
	}
	goto d
D:
	i = base.I32_trunc_sat_f64_u(eE)
	goto E
k:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c4
	Fn9162(m, b+3344, b+720, 265360, 3326352)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto G
e:
	bx = float64(291800)
	goto J
H:
	if a6 == 0 {
		goto e
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c6
	bX = Fn10003(m, b+704)
	a = m.M
	if bX != 0 {
		goto I
	}
	goto e
f:
	bA = float64(148416)
	goto M
K:
	if a8 == 0 {
		goto f
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dg
	b0 = Fn10003(m, b+624)
	a = m.M
	if b0 != 0 {
		goto L
	}
	goto f
N:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	k = base.I32_trunc_sat_f64_u(eG)
	goto P
l:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = do
	Fn9162(m, b+3344, b+576, 291040, 3326496)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto R
U:
	n = base.I32_trunc_sat_f64_u(eI)
	goto V
m:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dw
	Fn9162(m, b+3344, b+512, 291832, 3326568)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto X
Y:
	p = base.I32_trunc_sat_f64_u(eK)
	goto Z
n:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dC
	Fn9162(m, b+3344, b+496, 244376, 3326640)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ab
ac:
	r = base.I32_trunc_sat_f64_u(eM)
	goto ad
o:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dK
	Fn9162(m, b+3344, b+432, 245536, 3326712)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto af
ag:
	t = base.I32_trunc_sat_f64_u(eO)
	goto ah
p:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	Fn9162(m, b+3344, b+320, 267832, 3326856)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto aj
q:
	aD = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 7 {
		goto at
	}
	v = aD
au:
	if v == 0 {
		w = aD
		goto av
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = co
av:
	if w == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[25])))
	if int32(uint32(L)>>16) != w {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aE = c + cp
	aF = L & 65535
	aG = aF << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d2
	eR = *(*float64)(unsafe.Add(a, uint32(aE+aG+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eR
aw:
	W = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = W
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d5
	if 1 < uint64(W+-1) {
		goto ax
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto h
	}
v:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cx == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 4607182418800017408
	aM = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if el == 7 {
		goto ay
	}
	z = aM
az:
	if z == 0 {
		A = aM
		goto aA
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cy
aA:
	if A == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[26])))
	if int32(uint32(O)>>16) != A {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aN = c + cz
	aO = O & 65535
	aP = aO << 3
	*(*int64)(unsafe.Add(a, uint32(aN+aP+O&65528)+8)) = 4607182418800017408
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))) = uint8(cA)
	goto b
ak:
	if bj == 0 {
		goto b
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d0
	cn = Fn10003(m, b+256)
	a = m.M
	if cn == 0 {
		goto b
	}
	goto q
at:
	v = base.I32_trunc_sat_f64_u(eQ)
	goto au
u:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d4
	Fn9162(m, b+3344, b+240, 261352, 3326928)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto aw
h:
	aH = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto aB
	}
	x = aH
aC:
	if x == 0 {
		y = aH
		goto aD
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cs
aD:
	if y == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[27])))
	if int32(uint32(N)>>16) != y {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aI = c + ct
	aJ = N & 65535
	aK = aJ << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d9
	eT = *(*float64)(unsafe.Add(a, uint32(aI+aK+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eT
aE:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bk
	aL = c + l1
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+144)))
	eU = *(*float64)(unsafe.Add(a, uint32(aL)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bm
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ec
	Fn10157(m, b+1088, b+192, 222648, 3327072)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	Fn9876(m, b+3344, b+176, b+160, b+144, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto v
ax:
	if W == 0 {
		goto h
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	cr = Fn10003(m, b+224)
	a = m.M
	if cr != 0 {
		goto v
	}
	goto h
aB:
	x = base.I32_trunc_sat_f64_u(eS)
	goto aC
x:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eb
	Fn9162(m, b+3344, b+208, 245448, 3327000)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aE
ay:
	z = base.I32_trunc_sat_f64_u(eV)
	goto az
w:
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ep
	Fn9166(m, b+3344, b+112, 262192, b+96, 3327144, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
al:
	B = base.I32_trunc_sat_f64_u(eW)
	goto am
r:
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = et
	Fn9162(m, b+3344, b+80, 291696, 3327216)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn7356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bs, b, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, F int32
	var bG, bH, bI, bJ, G, bK, H, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, I, b4, t, d, J, u int32
	var v, e, K, b5, b6, b7, b8, b9, ca, L, cb, cc, cd, ce, cf, cg int32
	var ch, p, ci, N, cj, ck, cl, cm, O, g, P, w, cn, co, cp, cq int32
	var cr, cs, ct, q, Q, n, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, R, x, cJ, cK, cL, cM, cN, cO, cP, S, cQ int32
	var cR, cS, cT, T, cU, U, cV, cW, cX, cY, cZ, c0, c1, r, c2, c3 int32
	var c, c4, c5, c6, c7, V, W, c8, c9, X, Y, Z, da, db, aa, ab int64
	var dc, dd, ac, ad, de, df, ae, af, dg, dh, di, dj, dk, dl, ag, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, ah, ai, aj, dv, dw, dx, dy, dz int64
	var ak, al, dA, dB, dC, dD, am, an, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, ao, ap, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aq, ec, ed, y int64
	var ee, ar, ef, eg, eh, as, at, ei, ej, ek, el, z, em, en, eo, au int64
	var av, ep, eq, aw, ax, er, es, et, eu, ay, ev, az, aA, ew, ex, aB int64
	var aC, h, ey, ez, eA, eB, i, aD, aE, eC, eD, eE, eF, eG, aF, eH int64
	var eI, eJ, eK, eL, aG, eM, eN, aH, aI, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, aJ, j, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aK int64
	var aL, fo, aM, fp, fq, fr, fs, ft, s, fu, k, aN, aO, fv, fw, aP int64
	var aQ, aR, aS, fx, fy, fz, fA, aT, aU, fB, fC, aV, aW, aX, aY, fD int64
	var fE, fF, fG, aZ, a0, fH, a1, fI, fJ, fK, a2, a3, l, a4, a5, fL int64
	var a6, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, a7, a8, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, f, gd int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, A, B, a9 int64
	var gs, gt, gu, gv, gw, gx, gy, ba, bb, gz, gA, C, gB, bc, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bd, be int64
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, bf, bg, ha, bh, hb, D, E, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, bi, bj, bk, ho, bl, bm, bn, hp, hq, bo float64
	var bp, hr, hs, ht, hu, o, hv, hw, hx, hy, bq, br, hz, hA, hB, hC float64
	var hD float64
	_, _ = ci, cN
	bs = m.G0
	b = bs - 4560
	m.G0 = b
	if 33030144 <= uint32(b+2496) {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bt-(b+2496)) < 131073 {
		goto u
	}
	Fn8678(m, b+2496)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c7
	Fn9878(m, b+2480, b+1840, b+1824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if V == 0 {
		goto v
	}
	if V != 7 {
		goto H
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(hi) == 0 {
		goto v
	}
H:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = W
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c9
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = W
	Fn9878(m, b+2464, b+1808, b+1792)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Y
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Y
	da = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = db
	Fn9878(m, b+2448, b+1776, b+1760)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aa
	ab = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aa
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dd
	Fn9878(m, b+2432, b+1744, b+1728)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ac
	ad = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ac
	de = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = df
	Fn9878(m, b+2416, b+1712, b+1696)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ae
	af = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ae
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dh
	Fn9878(m, b+2400, b+1680, b+1664)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dj
	Fn10157(m, b+2368, b+1648, 435976, 3748128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dl
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
	dm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if dm != ag {
		goto I
	}
	hj = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(hj, float64(0)) != 0 {
		goto w
	}
x:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dz
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = al
	dA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dC
	Fn9878(m, b+2336, b+1536, b+1520)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if base.I32_wrap_i64(am) == 4 {
		goto J
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if an&4294967295 != 4 {
		goto K
	}
J:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dH
	Fn9070(m, b+2320, 1, b+1472, b+1456)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
L:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dN
	Fn7354(m, b+2304, b+1440)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dR
	Fn7353(m, b+4544, l2, b+1424, b+1408)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ap
	dS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ap
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dV
	Fn9873(m, b+4544, b+1392, b+1376, b+1360)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dZ
	Fn7354(m, b+2352, b+1344)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d3
	Fn7353(m, b+4544, l2, b+1328, b+1312)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d7
	Fn7354(m, b+2352, b+1296)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eb
	Fn7353(m, b+4544, l2, b+1280, b+1264)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2488)))
	if aq != 72 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	hn = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+base.I32_trunc_sat_f64_u(hn))))
	bj = base.F64_convert_i32_u(bT)
N:
	if base.F64_ne(bj, float64(6)) != 0 {
		goto e
	}
O:
	bk = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bk
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ar
	ef = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ar
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eh
	Fn7354(m, b+4544, b+1232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = at
	ei = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = as
	Fn7353(m, b+4544, l2, b+1216, b+1200)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aq != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+base.I32_trunc_sat_f64_u(ho))))
	bl = base.F64_convert_i32_u(bZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = bl
	bn = bl
R:
	if base.F64_eq(bn, float64(6)) != 0 {
		goto y
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ev
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = az
	I = 0
	aA = ay & 4294967295
	if aA == 72 {
		t = I
		goto S
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ex
	Fn9115(m, b+4544, b+1088)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aB
	Fn10116(m, b+1072)
	a = m.M
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	t = base.I32_trunc_sat_f64_u(hp)
S:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	J = base.I32_trunc_sat_f64_u(hq)
	u = d + J
	v = d + t
	e = I
T:
	if aA != 72 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K <= e {
		goto g
	}
	if uint32(K) <= uint32(e) {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(b5) <= uint32(e) {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+b6+e<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bg
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ha
	if base.I32_wrap_i64(bg) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(J)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hb
	Fn9424(m, b+2304, b+48, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
W:
	r = e + 1
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = D
	hc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hc
	Fn7354(m, b+2288, b+32)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hh
	Fn7353(m, b+4544, l2, b+16, b)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		e = r
		goto T
	}
a:
	return
v:
	Fn10017(m, 42, 96968)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = du
	Fn10157(m, b+2352, b+1600, 435984, 3748200)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(l2)
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ai
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bF + l2
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(F)+256)))
	hk = *(*float64)(unsafe.Add(a, uint32(F)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ah
	dv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aj
	Fn9870(m, b+4544, b+1584, b+1568, b+1552)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto x
I:
	dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dq
	bC = Fn10149(m, b+1632, b+1616)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 1 {
		goto x
	}
	goto w
K:
	if am == 1 {
		G = b + 2352
		goto X
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dJ
	Fn9067(m, b+4544, b+1504)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	G = b + 4544
X:
	hl = *(*float64)(unsafe.Add(a, uint32(G)))
	if an == 1 {
		H = b + 2336
		goto Y
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dL
	Fn9067(m, b+2128, b+1488)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	H = b + 2128
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	hm = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_sub(hl, hm)
	goto L
e:
	bk = float64(0)
	goto P
Z:
	if base.I32_wrap_i64(y) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bi) == 6 {
		goto O
	}
	goto e
M:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ed
	Fn9872(m, b+4544, b+1248)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = y
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ee
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if y != 1 {
		goto Z
	}
	bj = bi
	goto N
y:
	en = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eo
	au = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = av
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	Fn9878(m, b+4544, b+1168, b+1152)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	Fn7354(m, b+2320, b+1136)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eu
	Fn7353(m, b+4544, l2, b+1120, b+1104)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto f
aa:
	if base.I32_wrap_i64(z) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bm) != 6 {
		goto f
	}
	goto y
Q:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = el
	Fn9872(m, b+4544, b+1184)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = z
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = em
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if z != 1 {
		goto aa
	}
	bn = bm
	goto R
h:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	goto i
g:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if eE != 0 {
		goto ab
	}
	if t == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eG
	Fn9116(m, b+4544, b+1024)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ac:
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aF == 1 {
		aG = aF
		goto ad
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eI
	Fn9067(m, b+4544, b+1008)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eK
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	aG = eL
ad:
	eM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eN
	if base.I32_wrap_i64(aG) != 4 {
		goto ae
	}
	aH = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	Fn9085(m, b+2048, b+992)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eR
	Fn9070(m, b+4544, 0, b+976, b+960)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eT
af:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ci = base.B2i32(p != 72)
	N = cg
ag:
	eU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eV
	if p != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	hs = *(*float64)(unsafe.Add(a, uint32(l5)))
	cj = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hs))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(cj)
ai:
	e0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if e0 != 1 {
		goto z
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if e1 != 1 {
		goto z
	}
	ht = *(*float64)(unsafe.Add(a, uint32(l6)))
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_lt(ht, hu) != 0 {
		goto A
	}
c:
	gn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gr
	Fn10157(m, b+4544, b+384, 435984, 3748272)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = B
	S = d + l2
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(S)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a9
	hB = *(*float64)(unsafe.Add(a, uint32(S)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	gs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	Fn9870(m, b+4544, b+368, b+352, b+336)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gy
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bb
	gz = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	Fn9878(m, b+4544, b+320, b+304)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = C
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gB
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if base.I32_wrap_i64(bc) == 4 {
		goto aj
	}
	if C&4294967295 != 4 {
		goto ak
	}
aj:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gF
	Fn9070(m, b+4544, 1, b+256, b+240)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gH
al:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gN
	Fn7354(m, b+2304, b+224)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gR
	Fn7353(m, b+4544, l2, b+208, b+192)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = be
	gS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gV
	Fn9873(m, b+4544, b+176, b+160, b+144)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gZ
	Fn7354(m, b+2352, b+128)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g3
	Fn7353(m, b+4544, l2, b+112, b+96)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 == 0 {
		goto am
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g7
	Fn10004(m, l0, b+80, b+64)
	a = m.M
an:
	m.G0 = b + 4560
	return
U:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ez
	Fn9207(m, b+4544, b+1056)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eB
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b8) < 3 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(b9) <= 2 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+ca)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(aE+-1) {
		goto ap
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		r = e
		goto j
	}
	goto g
V:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
k:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aD
	goto l
ao:
	if i&4398046511104 != 0 {
		L = b + 2064
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
ap:
	if aE == 0 {
		r = e
		goto j
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eD
	cb = Fn10003(m, b+1040)
	a = m.M
	if cb == 0 {
		r = e
		goto j
	}
	goto g
ae:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hr, float64(1))
	goto af
ah:
	eW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eX
	Fn9872(m, b+4544, b+944)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eZ
	goto ai
A:
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if p != 72 {
		goto aq
	}
	if aJ != 1 {
		goto m
	}
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto B
	}
	g = base.I32_trunc_sat_f64_u(o)
ar:
	if 2147483646 < uint32(g) {
		goto C
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto C
	}
	hv = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = base.I32_trunc_sat_f64_u(hv)
	w = d + P
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(cn) <= uint32(g) {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(co) <= uint32(g) {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cp+g<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = j
o:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aL
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fo
	if base.I32_wrap_i64(aL) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(P)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aM
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fp
	Fn9424(m, b+4544, b+800, g)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fr
at:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ft
p:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = s
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fu
	if s == 0 {
		goto D
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	q = base.I32_trunc_sat_f64_u(hw)
	if s != 7 {
		goto au
	}
	if q == 0 {
		goto D
	}
au:
	Q = base.I32_wrap_i64(s)
	if Q != 72 {
		goto av
	}
	n = d + q
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if cu == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cv == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cw)))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = k
r:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a0
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fH
	if base.I32_wrap_i64(a0) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(q)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fI
	Fn9424(m, b+4544, b+656, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fK
ax:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a2
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(cD) < 2 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cE) <= 1 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cF)+8))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a5
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fL
	if base.I32_wrap_i64(a5) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(q)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fM
	Fn9424(m, b+4544, b+640, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fO
az:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fQ
E:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if fR != 1 {
		goto F
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if fS != 1 {
		goto F
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_gt(hx, hy) != 0 {
		goto c
	}
aA:
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	br = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if a8 != 1 {
		goto aB
	}
	if a7 != 1 {
		goto b
	}
	if base.F64_eq(bq, br) != 0 {
		goto d
	}
b:
	if N&1 != 0 {
		goto aC
	}
	cN = Fn10113(m, ch+2763, l2)
	a = m.M
aC:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gc
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gk
	Fn7356(m, b+4544, b+496, l2, b+480, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = gm
	N = 1
	goto ag
z:
	e2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e5
	cl = Fn10149(m, b+928, b+912)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != -1 {
		goto c
	}
	goto A
n:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aK
	goto o
m:
	fi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fl
	Fn9878(m, b+4544, b+864, b+848)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fn
	goto p
aq:
	if p&-129 != 67 {
		goto m
	}
	if aJ != 1 {
		goto m
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ff
	Fn9060(m, b+4544, b+896, b+880)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fh
	goto p
B:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aD
	}
	O = 0
aE:
	g = O
	goto ar
aD:
	O = -1
	goto aE
C:
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e9
	Fn9878(m, b+4544, b+832, b+816)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fb
	goto p
as:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
q:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	goto r
aF:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aU
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	Fn9060(m, b+4544, b+720, b+704)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aV
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fE
	Fn9060(m, b+4544, b+688, b+672)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fG
	goto E
D:
	Fn10017(m, 42, 96968)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if Q&-129 == 67 {
		goto aF
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aO
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	Fn9878(m, b+4544, b+784, b+768)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aP
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aS
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fy
	Fn9878(m, b+4544, b+752, b+736)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fA
	goto E
aw:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
s:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a4
	goto t
ay:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
F:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fW
	cH = Fn10149(m, b+624, b+608)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 1 {
		goto c
	}
	goto aA
d:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if f5 != 1 {
		goto G
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if f6 != 1 {
		goto G
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_ge(hz, hA) != 0 {
		goto c
	}
	goto b
aB:
	R = base.I32_wrap_i64(a7)
	x = base.I32_wrap_i64(a8)
	if x&-129 != 67 {
		goto aG
	}
	if R&-129 == 67 {
		goto aH
	}
aG:
	if x != R {
		goto b
	}
	if x != 4 {
		goto aI
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f0
	cJ = Fn10146(m, b+592, b+576)
	a = m.M
	if cJ == 0 {
		goto d
	}
	goto b
aH:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f4
	cK = Fn10130(m, b+560, b+544)
	a = m.M
	if cK == 0 {
		goto b
	}
	goto d
aI:
	if base.I32_trunc_sat_f64_u(bq) == base.I32_trunc_sat_f64_u(br) {
		goto d
	}
	goto b
G:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ga
	cL = Fn10149(m, b+528, b+512)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if uint32(cL) < 2 {
		goto c
	}
	goto b
ak:
	if bc == 1 {
		T = b + 2352
		goto aJ
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gJ
	Fn9067(m, b+4544, b+288)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	T = b + 4544
aJ:
	hC = *(*float64)(unsafe.Add(a, uint32(T)))
	if C == 1 {
		U = b + 2336
		goto aK
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gL
	Fn9067(m, b+2128, b+272)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	U = b + 2128
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	hD = *(*float64)(unsafe.Add(a, uint32(U)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_sub(hC, hD)
	goto al
am:
	g8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g9
	goto an
}
func Fn7735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cN, b, cO, cP, cQ, cR, aH, g, t, cS, u, R, cT, aI, aJ, aK int32
	var cU, cV, aL, v, cW, w, S, cX, aM, aN, aO, cY, cZ, c0, c1, c2 int32
	var j, c3, x, c4, y, T, c5, aP, aQ, aR, aS, f, z, c6, A, U int32
	var c7, aT, aU, aV, c8, c9, aW, B, da, C, V, db, aX, aY, aZ, dc int32
	var dd, k, a0, D, de, E, W, df, a1, a2, a3, dg, dh, di, dj, c int32
	var a4, F, dk, G, X, dl, a5, a6, a7, dm, dn, do, dp, dq, dr, a8 int32
	var Y, ds, dt, du, dv, a9, dw, dx, dy, dz, ba, bb, bc, dA, bd, be int32
	var bf, bg, q, dB, H, Z, dC, bh, bi, bj, bk, dD, I, dE, dF, dG int32
	var bl, dH, aa, ab, bm, ac, e, bn, dI, dJ, bo, dK, dL, dM, dN, bp int32
	var dO, dP, l, dQ, dR, dS, dT, dU, bq, J, dV, K, ad, dW, br, bs int32
	var bt, dX, dY, dZ, d0, d1, d2, d3, d4, ae, d5, d6, d7, d8, d9, ea int32
	var eb, bu, af, ec, ed, bv, ag, ee, ef, eg, bw, L, eh, N, ah, ei int32
	var bx, by, bz, ej, ek, el, em int32
	var d, en, eo, bA, ep, eq, er, es, et, eu, ev, ew, ai, aj, bB, bC int64
	var ex, ey, ez, eA, eB, eC, bD, bE, eD, eE, bF, eF, eG, ak, al, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, am, an, bG, bH, bI int64
	var bJ, eT, eU, eV, eW, eX, eY, bK, bL, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, ao, ap, bM, bN, bO, bP, e7, e8, e9, fa, aq, ar, fb, fc, fd int64
	var fe, ff, fg, fh, fi, bQ, bR, fj, fk, fl, fm, bS, bT, fn, fo, fp int64
	var fq, fr, fs, ft, fu, as, fv, bU, fw, fx, fy, fz, fA, fB, fC, fD int64
	var bV, bW, fE, fF, bX, fG, fH, fI, bY, bZ, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, O, fS, fT, fU, fV, fW, b0, P, fX, fY, fZ, b1, f0 int64
	var f1, f2, f3, b2, b3, f4, b4, f5, f6, f7, f8, h, f9, ga, gb, gc int64
	var i, b5, b6, gd, ge, b7, b8, gf, b9, gg, gh, gi, at, au, av, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, ca, cb, gw, gx, cc int64
	var cd, gy, gz, gA, gB, gC, gD, ce, gE, gF, gG, gH, gI, gJ, aw, cf int64
	var cg, ch, ci, cj, gK, ax, ck, cl, cm, gL, ay, gM, gN, gO, gP, gQ int64
	var gR, cn, gS, gT, co, cp, gU, gV, gW, gX, gY, gZ, az, g0, cq, g1 int64
	var g2, aA, g3, cr, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, cs, hm, hn, ho, hp, ct, cu, hq, hr, hs int64
	var ht, cv, hu, hv, cw int64
	var cx, cy, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ float64
	var hK, hL, cz, cA, hM, hN, n, cB, aB, cC, o, cD, aC, cE, aD, hO float64
	var hP, aE, cF, hQ, hR, aF, cG, cH, cI, Q, r, hS, hT, hU, hV, aG float64
	var hW, p, s, hX, cJ, cK, cL, cM, hY, hZ float64
	cN = m.G0
	b = cN - 3872
	m.G0 = b
	if 33030144 <= uint32(b+1792) {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cO-(b+1792)) < 131073 {
		goto s
	}
	Fn8678(m, b+1792)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
s:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eo
	Fn10157(m, b+1776, b+1416, 135424, 3829632)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(bA+-1) {
		goto K
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto t
	}
h:
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bF == 0 {
		goto u
	}
	if bF != 7 {
		goto L
	}
	hA = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hA) == 0 {
		goto u
	}
L:
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eG
	Fn10157(m, b+3856, b+1272, 139696, 3829848)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ak
	c1 = Fn10129(m, b+1256, 143568, 11)
	a = m.M
	if c1 != 0 {
		goto M
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eI
	c2 = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = Fn10129(m, b+1112, 143552, 5)
	a = m.M
	if c3 != 0 {
		k = j
		goto v
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eK
	hB = *(*float64)(unsafe.Add(a, uint32(l3)))
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eL == 7 {
		goto N
	}
	x = 0
O:
	if x == 0 {
		y = c2
		goto P
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(j+x)+6)))
	y = c4
P:
	if y == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j+y<<2&28)+uint32(_consts[30])))
	if int32(uint32(T)>>16) != y {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j+x)+12))
	aP = j + c5
	aQ = T & 65535
	aR = aQ << 3
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eM
	hC = *(*float64)(unsafe.Add(a, uint32(aP+aR+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hC
Q:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aq
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fe
	Fn9870(m, b+3856, b+1000, b+984, b+968)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	c = j
R:
	a4 = 0
	hJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ff == 7 {
		goto S
	}
	F = a4
T:
	if F == 0 {
		G = a4
		goto U
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dk
U:
	if G == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[31])))
	if int32(uint32(X)>>16) != G {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a5 = c + dl
	a6 = X & 65535
	a7 = a6 << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = fg
	hK = *(*float64)(unsafe.Add(a, uint32(a5+a7+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hK
V:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bQ
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fk
	Fn9881(m, b+3856, b+936, b+920)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fm
	do = Fn10129(m, b+904, 143552, 5)
	a = m.M
	if do == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bS == 0 {
		goto W
	}
	if bS != 7 {
		goto y
	}
	hL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hL) != 0 {
		goto y
	}
W:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bT
X:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fs
	dq = Fn10129(m, b+872, 98400, 14)
	a = m.M
	if dq == 0 {
		goto c
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fu
	Fn10157(m, b+3856, b+856, 127160, 3830352)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = as
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fv
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if as != 1 {
		goto Y
	}
	if bU != 1 {
		goto c
	}
	if base.F64_eq(cA, cz) != 0 {
		goto e
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(l1)
	I = c + l1
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(I)+80)))
	hP = *(*float64)(unsafe.Add(a, uint32(I)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fZ
	Fn9870(m, b+1536, b+616, b+600, b+584)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(b1+-1) {
		goto Z
	}
	aE = float64(0)
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.F64_gt(cF, aE)|base.F64_lt(cF, aE) != 1 {
		goto i
	}
	r = aE
j:
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gr
	bq = 0
	hS = *(*float64)(unsafe.Add(a, uint32(l3)))
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gs == 7 {
		goto aa
	}
	J = bq
ab:
	if J == 0 {
		K = bq
		goto ac
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = dV
ac:
	if K == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[32])))
	if int32(uint32(ad)>>16) != K {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	br = c + dW
	bs = ad & 65535
	bt = bs << 3
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = gt
	hT = *(*float64)(unsafe.Add(a, uint32(br+bt+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hT
ad:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ca
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gx
	Fn10157(m, b+3856, b+392, 143416, 3830712)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cc
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gz
	Fn10157(m, b+1680, b+376, 143416, 3830784)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if d0 != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	hU = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	d1 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hU))))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(d1)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 4607182418800017408
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ce
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if gE != ce {
		goto ag
	}
	hV = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ae = base.F64_gt(hV, float64(1))
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ae)
	aG = float64(0)
	if base.F64_gt(r, aG)|base.F64_lt(r, aG) != 1 {
		aw = 0
		p = aG
		goto ai
	}
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(I)+96)))
	hW = *(*float64)(unsafe.Add(a, uint32(I)+88))
	aw = gJ
	p = hW
ai:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cf
	s = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	ch = cg + -1
	if 3 < uint64(ch) {
		goto k
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aj
	}
	ci = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(ci) {
		goto ak
	}
	cj = ci
al:
	ax = cj
A:
	ck = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = base.I64_extend_i32_u(ae) | -2234207627640832
	switch base.I32_wrap_i64(aw) + -1 {
	case 0:
		goto am
	default:
	case 3:
		goto an
	}
ao:
	ay = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ay
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gO
	Fn9895(m, b+3856, b+312, b+296, b+280, 5, b+1432)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cn == 0 {
		goto b
	}
	if cn != 7 {
		goto ap
	}
	hX = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hX) == 0 {
		goto b
	}
ap:
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gT
	Fn10157(m, b+3856, b+264, 97528, 3831000)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	d7 = Fn10129(m, b+248, 98496, 12)
	a = m.M
	if d7 != 0 {
		goto aq
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gV
	d8 = Fn10129(m, b+152, 98352, 14)
	a = m.M
	if d8 != 0 {
		goto ar
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gX
	d9 = Fn10129(m, b+136, 98400, 14)
	a = m.M
	if d9 == 0 {
		goto b
	}
ar:
	gY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gZ
	Fn10157(m, b+3856, b+120, 127160, 3831144)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = az
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g0
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if az != 1 {
		goto as
	}
	if cq != 1 {
		goto b
	}
	if base.F64_eq(cK, cJ) != 0 {
		goto f
	}
b:
	bw = 0
	hY = *(*float64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm == 7 {
		goto at
	}
	L = bw
au:
	if L == 0 {
		N = bw
		goto av
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eh
av:
	if N == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[33])))
	if int32(uint32(ah)>>16) != N {
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bx = c + ei
	by = ah & 65535
	bz = by << 3
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = hn
	hZ = *(*float64)(unsafe.Add(a, uint32(bx+bz+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hZ
aw:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hr
	Fn9881(m, b+3856, b+24, b+8)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if el == 0 {
		goto ax
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ht
d:
	m.G0 = b + 3872
	return
a:
	return
t:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = es
	aH = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	hw = *(*float64)(unsafe.Add(a, uint32(l3)))
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if et == 7 {
		goto ay
	}
	t = aH
az:
	if t == 0 {
		u = aH
		goto aA
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(g+t)+6)))
	u = cS
aA:
	if u == 0 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+u<<2&28)+uint32(_consts[34])))
	if int32(uint32(R)>>16) != u {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g+t)+12))
	aI = g + cT
	aJ = R & 65535
	aK = aJ << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eu
	hx = *(*float64)(unsafe.Add(a, uint32(aI+aK+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hx
aB:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ai
	bB = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aj
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bB
	Fn9870(m, b+3856, b+1368, b+1352, b+1336)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aL = 0
	hy = *(*float64)(unsafe.Add(a, uint32(l3)))
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ez == 7 {
		goto aC
	}
	v = aL
aD:
	if v == 0 {
		w = aL
		goto aE
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(g+v)+6)))
	w = cW
aE:
	if w == 0 {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+w<<2&28)+uint32(_consts[35])))
	if int32(uint32(S)>>16) != w {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g+v)+12))
	aM = g + cX
	aN = S & 65535
	aO = aN << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eA
	hz = *(*float64)(unsafe.Add(a, uint32(aM+aO+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hz
aF:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bD
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eE
	Fn9881(m, b+3856, b+1304, b+1288)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto h
K:
	if bA == 0 {
		goto h
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eq
	cR = Fn10003(m, b+1400)
	a = m.M
	if cR == 0 {
		goto h
	}
	goto t
ay:
	t = base.I32_trunc_sat_f64_u(hw)
	goto az
D:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ew
	Fn9162(m, b+3856, b+1384, 444072, 3829704)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aB
aC:
	v = base.I32_trunc_sat_f64_u(hy)
	goto aD
E:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	Fn9162(m, b+3856, b+1320, 444040, 3829776)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto aF
l:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if gm != 0 {
		goto aG
	}
	if aa == 0 {
		r = Q
		goto j
	}
aG:
	Fn10117(m)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gp
	Fn9116(m, b+3856, b+424)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	r = Q
	goto j
F:
	Q = float64(0)
	goto l
u:
	Fn10017(m, 42, 96968)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fa
	Fn9162(m, b+3856, b+1016, 444072, 3830136)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto Q
v:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e2
	a0 = 0
	hH = *(*float64)(unsafe.Add(a, uint32(l3)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e3 == 7 {
		goto aH
	}
	D = a0
aI:
	if D == 0 {
		E = a0
		goto aJ
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(k+D)+6)))
	E = de
aJ:
	if E == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(k+E<<2&28)+uint32(_consts[36])))
	if int32(uint32(W)>>16) != E {
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(k+D)+12))
	a1 = k + df
	a2 = W & 65535
	a3 = a2 << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = e4
	hI = *(*float64)(unsafe.Add(a, uint32(a1+a3+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hI
aK:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ao
	bM = 4684172422000148480
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bN
	bO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bO
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ap
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bO
	Fn9876(m, b+3856, b+1080, b+1064, b+1048, b+1032)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	c = k
	goto R
M:
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eO
	aS = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	hD = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eP == 7 {
		goto aL
	}
	z = aS
aM:
	if z == 0 {
		A = aS
		goto aN
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(f+z)+6)))
	A = c6
aN:
	if A == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+A<<2&28)+uint32(_consts[37])))
	if int32(uint32(U)>>16) != A {
		goto H
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f+z)+12))
	aT = f + c7
	aU = U & 65535
	aV = aU << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eQ
	hE = *(*float64)(unsafe.Add(a, uint32(aT+aV+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hE
aO:
	am = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = am
	bG = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bH
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bI
	bJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = an
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bI
	Fn9876(m, b+3856, b+1224, b+1208, b+1192, b+1176)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aW = 0
	hF = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eV == 7 {
		goto aP
	}
	B = aW
aQ:
	if B == 0 {
		C = aW
		goto aR
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(f+B)+6)))
	C = da
aR:
	if C == 0 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+C<<2&28)+uint32(_consts[38])))
	if int32(uint32(V)>>16) != C {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(f+B)+12))
	aX = f + db
	aY = V & 65535
	aZ = aY << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eW
	hG = *(*float64)(unsafe.Add(a, uint32(aX+aZ+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hG
aS:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bK
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e0
	Fn9881(m, b+3856, b+1144, b+1128)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	k = f
	goto v
N:
	x = base.I32_trunc_sat_f64_u(hB)
	goto O
aL:
	z = base.I32_trunc_sat_f64_u(hD)
	goto aM
H:
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eS
	Fn9162(m, b+3856, b+1240, 444072, 3829920)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aO
aP:
	B = base.I32_trunc_sat_f64_u(hF)
	goto aQ
I:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eY
	Fn9162(m, b+3856, b+1160, 444040, 3829992)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aS
aH:
	D = base.I32_trunc_sat_f64_u(hH)
	goto aI
G:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e6
	Fn9162(m, b+3856, b+1096, 444072, 3830064)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aK
S:
	F = base.I32_trunc_sat_f64_u(hJ)
	goto T
x:
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fi
	Fn9162(m, b+3856, b+952, 444040, 3830208)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto V
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fo
	Fn10157(m, b+1760, b+888, 97528, 3830280)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fq
	goto X
e:
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du == 0 {
		goto aT
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bV
	bW = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bW
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bV
	Fn9303(m, b+1728, b+776, b+760, 1230706525)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(l1)
	a9 = c + l1
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+64)))
	hM = *(*float64)(unsafe.Add(a, uint32(a9)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bX
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fG
	Fn10157(m, b+1664, b+744, 442360, 6218664)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fI
	Fn10157(m, b+1648, b+728, 447696, 6218736)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if base.I32_wrap_i64(bY) == 4 {
		goto aU
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if bZ&4294967295 != 4 {
		goto aV
	}
aU:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fM
	Fn9070(m, b+3856, 7, b+680, b+664)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	hN = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	O = fN
	aD = hN
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = aD
	bg = 0
	hO = *(*float64)(unsafe.Add(a, uint32(l3)))
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fS == 7 {
		goto aX
	}
	q = bg
aY:
	if q == 0 {
		H = bg
		goto aZ
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	H = dB
aZ:
	if H == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[39])))
	if int32(uint32(Z)>>16) != H {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bh = c + dC
	bi = Z & 65535
	bj = 3
	bk = bi << (uint(bj) % 32)
	*(*float64)(unsafe.Add(a, uint32(bh+bk+Z&65528)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(bh+bi+bk&524224))) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < uint32(bj) {
		goto c
	}
	Fn10056(m, q)
	a = m.M
	goto c
Y:
	a8 = base.I32_wrap_i64(bU)
	Y = base.I32_wrap_i64(as)
	if Y&-129 != 67 {
		goto a0
	}
	if a8&-129 == 67 {
		goto a1
	}
a0:
	if Y != a8 {
		goto c
	}
	if Y != 4 {
		goto a2
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fz
	ds = Fn10146(m, b+840, b+824)
	a = m.M
	if ds == 0 {
		goto e
	}
	goto c
a1:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fD
	dt = Fn10130(m, b+808, b+792)
	a = m.M
	if dt == 0 {
		goto c
	}
	goto e
a2:
	if base.I32_trunc_sat_f64_u(cA) == base.I32_trunc_sat_f64_u(cz) {
		goto e
	}
	goto c
aV:
	if bY == 1 {
		ba = b + 1728
		goto a3
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fP
	Fn9067(m, b+3856, b+712)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ba = b + 3856
a3:
	n = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
a5:
	if bZ == 1 {
		bd = b + 1648
		goto a6
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fR
	Fn9067(m, b+3840, b+696)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bd = b + 3840
a6:
	o = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
a8:
	O = 1
	aD = base.F64_convert_i32_s(bf | bc)
	goto aW
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bb = 0
		goto a9
	}
	cB = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cB)), n)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto ba
	}
	cC = aB
bb:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
a9:
	bc = bb
	goto a5
ba:
	cC = base.F64_add(aB, cB)
	goto bb
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		be = 0
		goto bc
	}
	cD = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cD)), o)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bd
	}
	cE = aC
be:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
bc:
	bf = be
	goto a8
bd:
	cE = base.F64_add(aC, cD)
	goto be
aX:
	q = base.I32_trunc_sat_f64_u(hO)
	goto aY
J:
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fW
	Fn9166(m, b+3856, b+648, 444232, b+632, 3830424, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto c
i:
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f3
	Fn10157(m, b+1744, b+552, 143416, 3830496)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f4
	bl = 0
	b4 = b3 & 4294967295
	if b4 == 72 {
		aa = bl
		goto bf
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f6
	Fn9115(m, b+1696, b+536)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f8
	Fn10116(m, b+520)
	a = m.M
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aa = base.I32_trunc_sat_f64_u(hQ)
bf:
	ab = c + aa
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bm = base.I32_trunc_sat_f64_u(hR)
	ac = c + bm
	e = bl
m:
	if b4 != 72 {
		goto bg
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bn <= e {
		goto F
	}
	if uint32(bn) <= uint32(e) {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dI) <= uint32(e) {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+dJ+e<<3)))
	if h == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(h) {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = h
o:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b8
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gf
	if base.I32_wrap_i64(b8) != 0 {
		goto bi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bm)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gg
	Fn9424(m, b+3856, b+472, e)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gi
bi:
	l = e + 1
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	Fn10157(m, b+3856, b+456, 127168, 3830568)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = av
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gj
	if 1 < uint64(av+-1) {
		goto bj
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		e = l
		goto m
	}
bk:
	Q = float64(1)
	goto l
Z:
	if b1 == 0 {
		goto i
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f1
	dF = Fn10003(m, b+568)
	a = m.M
	if dF != 0 {
		r = float64(0)
		goto j
	}
	goto i
n:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b7
	goto o
bg:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ga
	Fn9207(m, b+3856, b+504)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gc
	dL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(dL) < 3 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dM) <= 2 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+dN)+16))
	if i == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(i) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(b6+-1) {
		goto bm
	}
	aF = float64(0)
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.F64_gt(cG, aF)|base.F64_lt(cG, aF) != 1 {
		l = e
		goto p
	}
	Q = aF
	goto l
bh:
	if h&4398046511104 != 0 {
		bo = b + 3856
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto o
q:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b5
	goto r
bl:
	if i&4398046511104 != 0 {
		bp = b + 1488
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto r
bm:
	if b6 == 0 {
		l = e
		goto p
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ge
	dO = Fn10003(m, b+488)
	a = m.M
	if dO != 0 {
		goto F
	}
	l = e
	goto p
bj:
	if av == 0 {
		e = l
		goto m
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gl
	dR = Fn10003(m, b+440)
	a = m.M
	if dR == 0 {
		e = l
		goto m
	}
	goto bk
aa:
	J = base.I32_trunc_sat_f64_u(hS)
	goto ab
z:
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gv
	Fn9162(m, b+3856, b+408, 444120, 3830640)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto ad
ae:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gB
	Fn9872(m, b+3856, b+360)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gD
	goto af
ag:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gI
	d3 = Fn10149(m, b+344, b+328)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ae = base.B2i32(d3 == 1)
	goto ah
k:
	ax = cg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto A
aj:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto k
	}
bn:
	gK = Fn9997(m, s)
	a = m.M
	ax = gK
	goto A
ak:
	cj = 9221120237041090560
	goto al
an:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto ao
	}
bo:
	gL = Fn9997(m, p)
	a = m.M
	ay = gL
	goto B
am:
	cl = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cl) {
		goto bp
	}
	cm = cl
bq:
	ay = cm
	goto B
bp:
	cm = 9221120237041090560
	goto bq
g:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if em == 0 {
		goto br
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hv
	goto d
bs:
	if base.I32_trunc_sat_f64_u(cM) == base.I32_trunc_sat_f64_u(cL) {
		goto g
	}
	goto b
f:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eg == 0 {
		goto bt
	}
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hl
	goto d
as:
	bv = base.I32_wrap_i64(cq)
	ag = base.I32_wrap_i64(az)
	if ag&-129 != 67 {
		goto bu
	}
	if bv&-129 == 67 {
		goto bv
	}
bu:
	if ag != bv {
		goto b
	}
	if ag != 4 {
		goto bw
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	ee = Fn10146(m, b+104, b+88)
	a = m.M
	if ee == 0 {
		goto f
	}
	goto b
aq:
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g2
	Fn10157(m, b+3856, b+232, 127168, 3831072)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aA
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g3
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(l4)))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if aA != 1 {
		goto bx
	}
	if cr != 1 {
		goto b
	}
	if base.F64_eq(cM, cL) != 0 {
		goto g
	}
	goto b
bx:
	bu = base.I32_wrap_i64(cr)
	af = base.I32_wrap_i64(aA)
	if af&-129 != 67 {
		goto by
	}
	if bu&-129 == 67 {
		goto bz
	}
by:
	if af != bu {
		goto b
	}
	if af != 4 {
		goto bs
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g7
	ec = Fn10146(m, b+216, b+200)
	a = m.M
	if ec == 0 {
		goto g
	}
	goto b
bz:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hb
	ed = Fn10130(m, b+184, b+168)
	a = m.M
	if ed == 0 {
		goto b
	}
	goto g
bv:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hj
	ef = Fn10130(m, b+72, b+56)
	a = m.M
	if ef == 0 {
		goto b
	}
	goto f
bw:
	if base.I32_trunc_sat_f64_u(cK) == base.I32_trunc_sat_f64_u(cJ) {
		goto f
	}
	goto b
bt:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto d
at:
	L = base.I32_trunc_sat_f64_u(hY)
	goto au
C:
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hp
	Fn9162(m, b+3856, b+40, 268064, 3831216)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aw
ax:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto d
br:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto d
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var cf, a, cg, ch, ci, cj, ck, d, k, c, cl, cm, cn, l, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, n, h, cx, cy, cz, cA, cB, cC, cD int32
	var cE, o, p, cF, cG, cH, cI, q, cJ, cK, cL, r, cM, cN, cO, cP int32
	var s, cQ, cR, cS, cT, cU, cV, cW, t, cX, cY, cZ, u, c0, c1, c2 int32
	var c3, c4, c5, c6, v, w, c7, c8, c9, da, x, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, y, i, dl, dm, dn, do, dp, z, j, dq, dr int32
	var ds, dt, du, A, B, dv, dw, dx, dy, dz, dA, C, D, dB, dC, dD int32
	var dE, E, F, dF, dG, dH, dI, G, H, dJ, dK, dL, dM, dN, dO, I int32
	var dP, dQ, dR, J, dS, dT, dU, K, L, dV, dW, dX, dY, dZ, d0, N int32
	var d1, d2, O, d3, d4, d5, d6 int32
	var e, P, d7, d8, Q, R, d9, ea, eb, ec, S, ed, ee, T, U, ef int64
	var eg, V, W, eh, ei, X, Y, ej, ek, Z, aa, el, em, ab, ac, en int64
	var eo, ad, ae, ep, eq, af, ag, er, es, ah, ai, et, eu, aj, ak, ev int64
	var ew, al, am, ex, ey, an, ao, ez, eA, ap, aq, eB, eC, ar, as, eD int64
	var eE, at, au, eF, eG, av, aw, eH, eI, ax, ay, eJ, eK, az, aA, eL int64
	var eM, aB, aC, eN, eO, aD, aE, eP, eQ, aF, aG, eR, eS, aH, aI, eT int64
	var eU, aJ, aK, eV, eW, aL, aM, eX, eY, aN, aO, eZ, e0, aP, aQ, e1 int64
	var e2, aR, aS, e3, e4, aT, aU, e5, e6, aV, aW, e7, e8, aX, aY, e9 int64
	var fa, aZ, a0, fb, fc, a1, a2, fd, fe, a3, a4, ff, fg, a5, a6, fh int64
	var fi, a7, a8, fj, fk, a9, ba, fl, fm, bb, bc, fn, fo, bd, be, fp int64
	var fq, bf, bg, fr, fs, bh, bi, ft, fu, bj, bk, fv, fw, bl, bm, fx int64
	var fy, bn, bo, fz, fA, bp, bq, fB, fC, br, bs, fD, fE, bt, bu, fF int64
	var fG, bv, bw, fH, fI, bx, by, fJ, fK, bz, bA, fL, fM, bB, bC, fN int64
	var fO, bD, bE, fP, fQ, bF, bG, fR, fS, bH, bI, fT, fU, bJ, bK, fV int64
	var fW, bL, bM, fX, fY, bN, bO, fZ, f0, bP, bQ, f1, f2, bR, bS, f3 int64
	var f4, bT, bU, f5, f6, bV, bW, f7, f8, bX, bY, f9, ga, bZ, b0, gb int64
	var gc, b1, b2, gd, ge, b3, b4, gf, gg, b5, b6, gh, gi, b7, b8, b9 int64
	var gj, f, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var ca, cb, gz, gA int64
	var cc, cd, gB, gC, g, ce, gD float64
	cf = m.G0
	a = cf - 5488
	m.G0 = a
	if 33030144 <= uint32(a+3440) {
		goto f
	}
	cg = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cg-(a+3440)) < 131073 {
		goto f
	}
	Fn8678(m, a+3440)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = e
	P = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(P+-1) {
		goto g
	}
	cc = *(*float64)(unsafe.Add(b, uint32(l4)))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto e
	}
h:
	eb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ec
	Fn10157(m, a+3424, a+2256, 97528, 2640624)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+3432))
	if d|128 != 195 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	gB = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	c = k + base.I32_trunc_sat_f64_u(gB)
	cl = *(*int32)(unsafe.Add(b, uint32(c)))
	switch cl + -8 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 4:
		goto l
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
	}
a:
	d6 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d6 == 0 {
		goto C
	}
	ca = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ca
	cb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ca
	gz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gA
	Fn10004(m, l0, a+48, a+32)
	b = m.M
c:
	m.G0 = a + 5488
	return
d:
	return
e:
	cj = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cj == 0 {
		goto D
	}
	Q = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = Q
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	d9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ea
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto c
g:
	if P == 0 {
		goto e
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d8
	ci = Fn10003(m, a+2272)
	b = m.M
	if ci != 0 {
		goto h
	}
	goto e
D:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
b:
	b8 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if base.B2i32(b8 == 0) == 0 {
		goto E
	}
	g = float64(1)
F:
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = g
	ce = float64(0)
	if base.F64_gt(g, ce)|base.F64_lt(g, ce) != 0 {
		goto G
	}
	O = k + l1
	gD = *(*float64)(unsafe.Add(b, uint32(O)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = gD
	b9 = int64(*(*uint8)(unsafe.Add(b, uint32(O)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b9
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gj
	Fn10157(m, a+3392, a+160, 6328, 2640696)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gq
	Fn9876(m, a+2304, a+144, a+128, a+112, a+96)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto d
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gs
G:
	d5 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d5 == 0 {
		goto H
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gw
	Fn10004(m, l0, a+80, a+64)
	b = m.M
	goto c
I:
	b6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = b6
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gi
	b7 = 4681442884384194560
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b6
	d2 = Fn10130(m, a+192, a+176)
	b = m.M
	if d2 == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto J
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	N = dZ
K:
	if N != 86 {
		goto a
	}
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = b4
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gg
	b5 = 4681862348070191104
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = b4
	d1 = Fn10130(m, a+2240, a+2224)
	b = m.M
	if d1 != 0 {
		goto b
	}
	goto a
n:
	if d != 195 {
		goto L
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	K = dT
M:
	L = K & 65535
	if L == 69 {
		goto N
	}
	if L != 84 {
		goto a
	}
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bW
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = f8
	bX = 4681860698802749440
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bW
	dV = Fn10130(m, a+2112, a+2096)
	b = m.M
	if dV == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto O
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	J = dQ
P:
	if J != 84 {
		goto a
	}
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bU
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = f6
	bV = 4681626502826033152
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bU
	dS = Fn10130(m, a+2080, a+2064)
	b = m.M
	if dS == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto Q
	}
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	I = dN
R:
	if I != 79 {
		goto a
	}
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bS
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = f4
	bT = 4681625403314405376
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bS
	dP = Fn10130(m, a+2048, a+2032)
	b = m.M
	if dP == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto S
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	G = dH
T:
	H = G & 65535
	switch H + -84 {
	case 0:
		goto U
	case 1:
		goto a
	case 2:
		goto V
	default:
	}
	if H != 79 {
		goto a
	}
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bK
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fW
	bL = 4681855751000424448
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bK
	dJ = Fn10130(m, a+1920, a+1904)
	b = m.M
	if dJ == 0 {
		goto a
	}
	goto b
z:
	if d != 195 {
		goto W
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	E = dD
X:
	F = E & 65535
	if F == 84 {
		goto Y
	}
	if F != 73 {
		goto a
	}
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bG
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fS
	bH = 4681851352953913344
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bG
	dF = Fn10130(m, a+1856, a+1840)
	b = m.M
	if dF == 0 {
		goto a
	}
	goto b
w:
	if d != 195 {
		goto Z
	}
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	C = dz
aa:
	D = C & 65535
	if D == 81 {
		goto ab
	}
	if D != 73 {
		goto a
	}
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bC
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fO
	bD = 4681846954907402240
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bC
	dB = Fn10130(m, a+1792, a+1776)
	b = m.M
	if dB == 0 {
		goto a
	}
	goto b
v:
	if d != 195 {
		goto ac
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	A = dt
ad:
	B = A & 65535
	switch B + -78 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	if B != 70 {
		goto a
	}
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bu
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fG
	bv = 4681838158814380032
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bu
	dv = Fn10130(m, a+1664, a+1648)
	b = m.M
	if dv == 0 {
		goto a
	}
	goto b
A:
	if d != 195 {
		goto ag
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	z = do
ah:
	j = z & 65535
	if j == 83 {
		goto ai
	}
	if j == 78 {
		goto aj
	}
	if j != 68 {
		goto a
	}
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bo
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fA
	bp = 4681623204291149824
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bo
	dq = Fn10130(m, a+1568, a+1552)
	b = m.M
	if dq == 0 {
		goto a
	}
	goto b
x:
	if d != 195 {
		goto ak
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	y = dj
al:
	i = y & 65535
	if i == 84 {
		goto am
	}
	if i == 79 {
		goto an
	}
	if i != 68 {
		goto a
	}
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bi
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fu
	bj = 4681600114546966528
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bi
	dl = Fn10130(m, a+1472, a+1456)
	b = m.M
	if dl == 0 {
		goto a
	}
	goto b
t:
	if d != 195 {
		goto ao
	}
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	x = c9
ap:
	switch x&65535 + -68 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		goto a
	case 5:
		goto as
	case 10:
		goto at
	case 11:
		goto au
	case 15:
		goto av
	case 16:
		goto aw
	}
m:
	if d != 195 {
		goto ax
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	v = c5
ay:
	w = v & 65535
	if w == 84 {
		goto az
	}
	if w != 68 {
		goto a
	}
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aY
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fa
	aZ = 4681621555023708160
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aY
	c7 = Fn10130(m, a+1152, a+1136)
	b = m.M
	if c7 == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto aA
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	u = cY
aB:
	switch u&65535 + -68 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
		goto a
	case 5:
		goto aE
	}
l:
	if d != 195 {
		goto aF
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	t = cV
aG:
	if t != 68 {
		goto a
	}
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aM
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eY
	aN = 4681615507709755392
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aM
	cX = Fn10130(m, a+960, a+944)
	b = m.M
	if cX == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto aH
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	s = cO
aI:
	switch s&65535 + -67 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	default:
		goto a
	}
y:
	if d != 195 {
		goto aM
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	r = cK
aN:
	switch r&65535 + -78 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		goto a
	}
B:
	if d != 195 {
		goto aQ
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	q = cH
aR:
	if q != 66 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aw
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eI
	ax = 4681521499465580544
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aw
	cJ = Fn10130(m, a+704, a+688)
	b = m.M
	if cJ == 0 {
		goto a
	}
	goto b
u:
	if d != 195 {
		goto aS
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	o = cD
aT:
	p = o & 65535
	if p == 71 {
		goto aU
	}
	if p != 66 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = as
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eE
	at = 4681525897512091648
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = as
	cF = Fn10130(m, a+640, a+624)
	b = m.M
	if cF == 0 {
		goto a
	}
	goto b
s:
	if d != 195 {
		goto aV
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	n = cv
aW:
	h = n & 65535
	switch h + -65 {
	case 0:
		goto aX
	case 1, 2, 3:
		goto a
	case 4:
		goto aY
	default:
	}
	switch h + -84 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	if h != 77 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ai
	et = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eu
	aj = 4681806272977174528
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ai
	cy = Fn10130(m, a+480, a+464)
	b = m.M
	if cy == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto a1
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	l = cm
a2:
	switch l&65535 + -65 {
	case 0:
		goto I
	default:
		goto a
	case 3:
		goto a3
	case 4:
		goto a4
	case 5:
		goto a5
	case 8:
		goto a6
	case 14:
		goto a7
	}
a1:
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	l = cn
	goto a2
a6:
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ac
	en = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eo
	ad = 4681801325174849536
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ac
	ct = Fn10130(m, a+352, a+336)
	b = m.M
	if ct != 0 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ae
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eq
	af = 4681804623709732864
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ae
	cu = Fn10130(m, a+320, a+304)
	b = m.M
	if cu == 0 {
		goto a
	}
	goto b
a4:
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aa
	el = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = em
	ab = 4681683127674863616
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aa
	cs = Fn10130(m, a+416, a+400)
	b = m.M
	if cs == 0 {
		goto a
	}
	goto b
a7:
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = Y
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ek
	Z = 4681802974442291200
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Y
	cr = Fn10130(m, a+384, a+368)
	b = m.M
	if cr == 0 {
		goto a
	}
	goto b
a5:
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = W
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ei
	X = 4681799675907407872
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = W
	cq = Fn10130(m, a+288, a+272)
	b = m.M
	if cq == 0 {
		goto a
	}
	goto b
a3:
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = S
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ee
	T = 4681610559907430400
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = S
	co = Fn10130(m, a+256, a+240)
	b = m.M
	if co != 0 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = U
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eg
	V = 4681651241837658112
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = U
	cp = Fn10130(m, a+224, a+208)
	b = m.M
	if cp == 0 {
		goto a
	}
	goto b
aV:
	cw = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	n = cw
	goto aW
aY:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ao
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eA
	ap = 4681670483291144192
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ao
	cB = Fn10130(m, a+544, a+528)
	b = m.M
	if cB != 0 {
		goto b
	}
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aq
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eC
	ar = 4681688625233002496
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aq
	cC = Fn10130(m, a+512, a+496)
	b = m.M
	if cC == 0 {
		goto a
	}
	goto b
a0:
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = am
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ey
	an = 4681809571512057856
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = am
	cA = Fn10130(m, a+608, a+592)
	b = m.M
	if cA == 0 {
		goto a
	}
	goto b
aZ:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ak
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ew
	al = 4681807922244616192
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ak
	cz = Fn10130(m, a+576, a+560)
	b = m.M
	if cz == 0 {
		goto a
	}
	goto b
aX:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ag
	er = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = es
	ah = 4681456628279541760
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ag
	cx = Fn10130(m, a+448, a+432)
	b = m.M
	if cx == 0 {
		goto a
	}
	goto b
aS:
	cE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	o = cE
	goto aT
aU:
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = au
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eG
	av = 4681811220779499520
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = au
	cG = Fn10130(m, a+672, a+656)
	b = m.M
	if cG == 0 {
		goto a
	}
	goto b
aQ:
	cI = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	q = cI
	goto aR
aM:
	cL = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	r = cL
	goto aN
aP:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aA
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eM
	aB = 4681815618826010624
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aA
	cN = Fn10130(m, a+768, a+752)
	b = m.M
	if cN == 0 {
		goto a
	}
	goto b
aO:
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ay
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eK
	az = 4681813419802755072
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ay
	cM = Fn10130(m, a+736, a+720)
	b = m.M
	if cM == 0 {
		goto a
	}
	goto b
aH:
	cP = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	s = cP
	goto aI
aL:
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aI
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eU
	aJ = 4681619905756266496
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aI
	cT = Fn10130(m, a+928, a+912)
	b = m.M
	if cT != 0 {
		goto b
	}
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aK
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eW
	aL = 4681673232070213632
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aK
	cU = Fn10130(m, a+896, a+880)
	b = m.M
	if cU == 0 {
		goto a
	}
	goto b
aK:
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aE
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eQ
	aF = 4681616607221383168
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aE
	cR = Fn10130(m, a+864, a+848)
	b = m.M
	if cR != 0 {
		goto b
	}
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aG
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eS
	aH = 4681618256488824832
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aG
	cS = Fn10130(m, a+832, a+816)
	b = m.M
	if cS == 0 {
		goto a
	}
	goto b
aJ:
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aC
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eO
	aD = 4681550086767902720
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aC
	cQ = Fn10130(m, a+800, a+784)
	b = m.M
	if cQ == 0 {
		goto a
	}
	goto b
aF:
	cW = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	t = cW
	goto aG
aA:
	cZ = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	u = cZ
	goto aB
aD:
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aU
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e6
	aV = 4681691374012071936
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aU
	c3 = Fn10130(m, a+1120, a+1104)
	b = m.M
	if c3 != 0 {
		goto b
	}
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aW
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = e8
	aX = 4681693023279513600
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aW
	c4 = Fn10130(m, a+1088, a+1072)
	b = m.M
	if c4 == 0 {
		goto a
	}
	goto b
aE:
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aS
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = e4
	aT = 4681817817849266176
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aS
	c2 = Fn10130(m, a+1056, a+1040)
	b = m.M
	if c2 == 0 {
		goto a
	}
	goto b
aC:
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aO
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e0
	aP = 4681589669186502656
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aO
	c0 = Fn10130(m, a+1024, a+1008)
	b = m.M
	if c0 != 0 {
		goto b
	}
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aQ
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e2
	aR = 4681591318453944320
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aQ
	c1 = Fn10130(m, a+992, a+976)
	b = m.M
	if c1 == 0 {
		goto a
	}
	goto b
ax:
	c6 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	v = c6
	goto ay
az:
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a0
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fc
	a1 = 4681819467116707840
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a0
	c8 = Fn10130(m, a+1184, a+1168)
	b = m.M
	if c8 == 0 {
		goto a
	}
	goto b
ao:
	da = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	x = da
	goto ap
aw:
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bg
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fs
	bh = 4681827713453916160
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bg
	di = Fn10130(m, a+1440, a+1424)
	b = m.M
	if di == 0 {
		goto a
	}
	goto b
av:
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bc
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fo
	bd = 4681824414919032832
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bc
	dg = Fn10130(m, a+1408, a+1392)
	b = m.M
	if dg != 0 {
		goto b
	}
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = be
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fq
	bf = 4681826064186474496
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = be
	dh = Fn10130(m, a+1376, a+1360)
	b = m.M
	if dh == 0 {
		goto a
	}
	goto b
au:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ba
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fm
	bb = 4681822765651591168
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ba
	df = Fn10130(m, a+1344, a+1328)
	b = m.M
	if df == 0 {
		goto a
	}
	goto b
at:
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a8
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fk
	a9 = 4681821116384149504
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a8
	de = Fn10130(m, a+1312, a+1296)
	b = m.M
	if de == 0 {
		goto a
	}
	goto b
as:
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a6
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fi
	a7 = 4681596266256269312
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a6
	dd = Fn10130(m, a+1280, a+1264)
	b = m.M
	if dd == 0 {
		goto a
	}
	goto b
ar:
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a4
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fg
	a5 = 4681705117907419136
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a4
	dc = Fn10130(m, a+1248, a+1232)
	b = m.M
	if dc == 0 {
		goto a
	}
	goto b
aq:
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a2
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fe
	a3 = 4681594616988827648
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = a2
	db = Fn10130(m, a+1216, a+1200)
	b = m.M
	if db == 0 {
		goto a
	}
	goto b
ak:
	dk = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	y = dk
	goto al
am:
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bm
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fy
	bn = 4681831561744613376
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bm
	dn = Fn10130(m, a+1536, a+1520)
	b = m.M
	if dn == 0 {
		goto a
	}
	goto b
an:
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bk
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fw
	bl = 4681829362721357824
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bk
	dm = Fn10130(m, a+1504, a+1488)
	b = m.M
	if dm == 0 {
		goto a
	}
	goto b
ag:
	dp = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	z = dp
	goto ah
ai:
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bs
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fE
	bt = 4681835959791124480
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bs
	ds = Fn10130(m, a+1632, a+1616)
	b = m.M
	if ds == 0 {
		goto a
	}
	goto b
aj:
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bq
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = fC
	br = 4681833760767868928
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bq
	dr = Fn10130(m, a+1600, a+1584)
	b = m.M
	if dr == 0 {
		goto a
	}
	goto b
ac:
	du = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	A = du
	goto ad
af:
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = by
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fK
	bz = 4681842556860891136
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = by
	dx = Fn10130(m, a+1760, a+1744)
	b = m.M
	if dx != 0 {
		goto b
	}
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bA
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fM
	bB = 4681844755884146688
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bA
	dy = Fn10130(m, a+1728, a+1712)
	b = m.M
	if dy == 0 {
		goto a
	}
	goto b
ae:
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bw
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fI
	bx = 4681840357837635584
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bw
	dw = Fn10130(m, a+1696, a+1680)
	b = m.M
	if dw == 0 {
		goto a
	}
	goto b
Z:
	dA = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	C = dA
	goto aa
ab:
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bE
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fQ
	bF = 4681849153930657792
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bE
	dC = Fn10130(m, a+1824, a+1808)
	b = m.M
	if dC == 0 {
		goto a
	}
	goto b
W:
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	E = dE
	goto X
Y:
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bI
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fU
	bJ = 4681853551977168896
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bI
	dG = Fn10130(m, a+1888, a+1872)
	b = m.M
	if dG == 0 {
		goto a
	}
	goto b
S:
	dI = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	G = dI
	goto T
V:
	bQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bQ
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = f2
	bR = 4681859049535307776
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bQ
	dM = Fn10130(m, a+2016, a+2000)
	b = m.M
	if dM == 0 {
		goto a
	}
	goto b
U:
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bM
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fY
	bN = 4681857400267866112
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bM
	dK = Fn10130(m, a+1984, a+1968)
	b = m.M
	if dK != 0 {
		goto b
	}
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bO
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = f0
	bP = 4681758444221366272
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bO
	dL = Fn10130(m, a+1952, a+1936)
	b = m.M
	if dL == 0 {
		goto a
	}
	goto b
Q:
	dO = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	I = dO
	goto R
O:
	dR = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	J = dR
	goto P
L:
	dU = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	K = dU
	goto M
N:
	bY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bY
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ga
	bZ = 4681674881337655296
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bY
	dW = Fn10130(m, a+2208, a+2192)
	b = m.M
	if dW != 0 {
		goto b
	}
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = b0
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gc
	b1 = 4681676530605096960
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = b0
	dX = Fn10130(m, a+2176, a+2160)
	b = m.M
	if dX != 0 {
		goto b
	}
	b2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = b2
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ge
	b3 = 4681678179872538624
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = b2
	dY = Fn10130(m, a+2144, a+2128)
	b = m.M
	if dY == 0 {
		goto a
	}
	goto b
J:
	d0 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	N = d0
	goto K
E:
	gC = *(*float64)(unsafe.Add(b, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(b8 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(gC) == 0))
	goto F
H:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gy
	goto c
C:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
}
func Fn9510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a int32
	Fn10017(m, 44, 49880)
	a = m.ExcPending
	if a != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
