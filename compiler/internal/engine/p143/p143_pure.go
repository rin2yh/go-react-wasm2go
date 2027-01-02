package p143

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p142"
	"unsafe"
)

func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bq, a, br, bs, e, f, d, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, w, bD, bE, I, J, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, h, i, K, bQ, bR, bS, bT, L, N, bU, bV, O, P, bW, bX int32
	var Q, bY, bZ, R, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, S int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy int32
	var c, T, U, cz, x, cA, cB, j, V, cC, cD, W, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, k, X, cQ, cR, Y, Z, cS, cT int64
	var aa, cU, cV, cW, l, cX, cY, n, ab, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, ac, c8, c9, o, ad, da, db, dc, dd, de, df, y, dg, dh int64
	var di, p, ae, dj, dk, dl, dm, af, ag, ah, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, g, ai, dz, dA, dB, aj, dC, dD, dE, dF int64
	var dG, dH, q, ak, dI, dJ, al, r, dK, dL, dM, dN, dO, dP, dQ, am int64
	var an, ao, dR, dS, dT, ap, aq, dU, dV, dW, dX, s, dY, ar, as, at int64
	var au, dZ, d0, d1, d2, t, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var av, ed, ee, aw, ax, ay, az, ef, eg, eh, ei, aA, aB, aC, aD, ej int64
	var ek, el, em, u, en, eo, ep, eq, er, es, et, eu, aE, aF, z, A int64
	var aG, aH, ev, ew, aI, aJ, ex, ey, ez, eA, eB, eC, eD, eE, aK, eF int64
	var eG, aL, aM, aN, aO, eH, eI, eJ, eK, eL, eM, aP, aQ, B, C, aR int64
	var aS, eN, eO, eP, eQ, aT, aU, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, D, e1, e2, e3, aV, e4, e5, aW, aX, e6, e7, e8, e9, fa, fb int64
	var fc, fd, aY, fe, ff, fg, fh, fi, fj, fk, fl, fm, aZ, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, a0, a1, v, E, fz, fA, fB int64
	var fC, a2, fD, fE, fF, F, G, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, a3, a4, a5, a6, a7, a8, fZ, H, a9, f0, f1, f2, f3, ba, bb float64
	var bc, f4, f5, bd, be, bf, f6, f7, f8, bg, bh, f9, bi, bj, bk, bl float64
	var bm, bn, bo, bp float64
	bq = m.G0
	a = bq - 4352
	m.G0 = a
	if 33030144 <= uint32(a+2304) {
		goto l
	}
	br = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(br-(a+2304)) < 131073 {
		goto l
	}
	Fn8678(m, a+2304)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	e = Fn10114(m, l1, 6)
	b = m.M
	T = int64(*(*uint32)(unsafe.Add(b, uint32(l6)+8)))
	if T != c {
		x = T
		goto D
	}
	Fn9120(m, a+2288, 2)
	b = m.M
	U = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(l6)+8)) = U
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(l6))) = cz
	x = U
D:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + e
	*(*uint8)(unsafe.Add(b, uint32(d)+96)) = uint8(x)
	fY = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(d)+88)) = fY
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto E
	}
	Fn10056(m, e)
	b = m.M
E:
	cA = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cB
	Fn10157(m, a+1920, a+1552, 316016, 3656616)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = j
	V = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = j
	if 1 < uint64(j+-1) {
		goto F
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto c
	}
m:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cP
	Fn10157(m, a+1920, a+1488, 263336, 3657336)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = k
	X = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = k
	if 1 < uint64(k+-1) {
		goto G
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto d
	}
H:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if base.I32_wrap_i64(Y) != 4 {
		goto I
	}
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = Z
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cT
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = Z
	Fn9070(m, a+2240, 1, a+1440, a+1424)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
J:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	l = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(l)
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cW
	H = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = l
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto K
	}
	Fn10056(m, e)
	b = m.M
K:
	bD = *(*int32)(unsafe.Add(b, uint32(d)))
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cY
	Fn1391(m, a+1920, bD, a+1408)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	n = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*uint8)(unsafe.Add(b, uint32(d)+80)) = uint8(n)
	*(*float64)(unsafe.Add(b, uint32(d)+72)) = a9
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto L
	}
	Fn10056(m, e)
	b = m.M
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 37
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(I)
	J = f + I
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(J)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ab
	f0 = *(*float64)(unsafe.Add(b, uint32(J)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = f0
	cZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	c0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cZ
	Fn9888(m, a+2192, a+1392, a+1376)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(l5)))
	c3 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c2
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c7
	Fn1393(m, a+2176, a+1360, a+1344, a+1328, H)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	if ac == 0 {
		goto n
	}
	if ac != 7 {
		goto M
	}
	f1 = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	if base.I32_trunc_sat_f64_u(f1) == 0 {
		goto n
	}
M:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c9
	Fn10157(m, a+1920, a+1312, 128016, 3657984)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = o
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ad
	f2 = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = f2
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(o)
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = o
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto N
	}
	Fn10056(m, e)
	b = m.M
N:
	da = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = db
	Fn10157(m, a+2256, a+1296, 128040, 3658056)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = df
	Fn10157(m, a+1920, a+1280, 316160, 3658128)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = y
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dg
	f3 = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	*(*uint8)(unsafe.Add(b, uint32(d)+64)) = uint8(y)
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = f3
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto O
	}
	Fn10056(m, e)
	b = m.M
O:
	dh = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = di
	Fn10157(m, a+1920, a+1264, 128016, 3658200)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = p
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = p
	if 1 < uint64(p+-1) {
		goto P
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto o
	}
e:
	do = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if dq != 1 {
		goto p
	}
	if l != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 1
	f4 = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_add(f4, H)
Q:
	bP = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	h = Fn10049(m, bP, 72)
	b = m.M
	i = f + h
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = h + 16
	K = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = K
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dy
	Fn10109(m, h, K, a+1168)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(h)
	ai = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = g
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ai
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dB
	Fn9185(m, a+1920, a+1152, a+1136, a+1120, a+1104)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aj
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dC
	if base.I32_wrap_i64(aj) != 72 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	f5 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	bR = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(f5))))
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(bR)
S:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	q = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(q)
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dH
	bd = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = q
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto T
	}
	Fn10056(m, e)
	b = m.M
T:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(ak+-1) {
		goto U
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto q
	}
r:
	dP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dQ
V:
	am = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 37
	an = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	O = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(O)
	P = f + O
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(P)+208)))
	f7 = *(*float64)(unsafe.Add(b, uint32(P)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dT
	Fn9910(m, a+1920, a+1008, a+992, a+976)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ap
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dX
	Fn9874(m, a+1920, a+960, a+944, a+928)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = s
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dY
	if s == 0 {
		goto s
	}
	f8 = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	Q = base.I32_trunc_sat_f64_u(f8)
	if s != 7 {
		goto W
	}
	if Q == 0 {
		goto s
	}
W:
	bY = *(*int32)(unsafe.Add(b, _consts[3]))
	bZ = Fn10113(m, bY+2521, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(bZ)
	R = base.I32_wrap_i64(s)
	if R == 81 {
		goto X
	}
	if R != 72 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f+Q)+12))
	if b0 == 0 {
		goto Z
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ar
	Fn10157(m, a+2000, a+768, 97256, 3659424)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = at
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d2
	Fn9870(m, a+2032, a+752, a+736, a+720)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aa:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ea
t:
	S = *(*int32)(unsafe.Add(b, uint32(a)+2056))
	if S == 81 {
		goto ab
	}
	if S != 72 {
		goto ac
	}
	f9 = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	cb = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(f9))+12))
	if cb == 0 {
		goto ad
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aE
	Fn10157(m, a+1920, a+464, 97264, 3659496)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = A
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aG
	aH = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ew
	Fn9870(m, a+2016, a+448, a+432, a+416)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
ae:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eC
u:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e0
	Fn10157(m, a+1920, a+304, 392, 3659568)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = D
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e1
	if 1 < uint64(D+-1) {
		goto af
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto v
	}
b:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(a2+-1) {
		goto ag
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto w
	}
x:
	cy = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cy == 0 {
		goto ah
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fV
	Fn10004(m, l0, a+16, a)
	b = m.M
f:
	m.G0 = a + 4352
	return
a:
	return
c:
	bv = *(*int32)(unsafe.Add(b, uint32(d)))
	Fn1390(m, a+2240, bv)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if 1 < uint64(W+-1) {
		goto ai
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto y
	}
g:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cL
	goto m
F:
	if j == 0 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cD
	bu = Fn10003(m, a+1536)
	b = m.M
	if bu != 0 {
		goto m
	}
	goto c
y:
	cG = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cH
	Fn10157(m, a+2224, a+1504, 316072, 3657264)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cJ
	goto g
ai:
	if W == 0 {
		goto g
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cF
	bx = Fn10003(m, a+1520)
	b = m.M
	if bx == 0 {
		goto g
	}
	goto y
h:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	fZ = *(*float64)(unsafe.Add(b, uint32(w)))
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_add(fZ, float64(-1))
	goto J
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4607182418800017408
	w = a + 2256
	goto h
G:
	if k == 0 {
		goto d
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cR
	bA = Fn10003(m, a+1472)
	b = m.M
	if bA != 0 {
		goto H
	}
	goto d
I:
	if Y == 1 {
		w = a + 2256
		goto h
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cV
	Fn9067(m, a+1920, a+1456)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	w = a + 1920
	goto h
n:
	Fn10017(m, 42, 96968)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dl = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dm
	Fn10157(m, a+1920, a+1232, 128016, 3658272)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = af
	Fn10157(m, a+1920, a+1216, 222240, 3658344)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ah
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 2
	if base.I32_wrap_i64(ah) == 1 {
		goto aj
	}
	bc = float64(0)
ak:
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = bc
	goto e
P:
	if p == 0 {
		goto e
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dk
	bL = Fn10003(m, a+1248)
	b = m.M
	if bL == 0 {
		goto e
	}
	goto o
aj:
	bc = float64(1)
	goto ak
p:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = du
	Fn9558(m, a+1920, a+1200, a+1184)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dw
	goto Q
R:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dE
	Fn9872(m, a+1920, a+1088)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dG
	goto S
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 37
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(L)
	N = f + L
	al = int64(*(*uint8)(unsafe.Add(b, uint32(N)+224)))
	f6 = *(*float64)(unsafe.Add(b, uint32(N)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = al
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = al
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dM
	Fn9870(m, a+1920, a+1056, a+1040, a+1024)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dO
	goto V
U:
	if ak == 0 {
		goto r
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dJ
	bT = Fn10003(m, a+1072)
	b = m.M
	if bT == 0 {
		goto r
	}
	goto q
z:
	et = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eu
	goto t
i:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = u
	en = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = u
	Fn9106(m, a+1920, a+816, a+800, a+784)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = es
	goto z
s:
	Fn10017(m, 42, 97192)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aA
	Fn10157(m, a+1968, a+656, 97256, 6210816)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aC
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = em
	Fn9870(m, a+2048, a+640, a+624, a+608)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto t
X:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ec
	Fn8778(m, a+1808, a+912)
	b = m.M
	av = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	if 1 < uint64(av+-1) {
		goto al
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto A
	}
	goto i
Z:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = t
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = t
	Fn8733(m, a+1920, a+704, a+688, a+672)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d8
	goto aa
A:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aw
	Fn10157(m, a+1952, a+880, 97256, 6210744)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ay
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ei
	Fn9870(m, a+1984, a+864, a+848, a+832)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto z
al:
	if av == 0 {
		goto i
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ee
	b4 = Fn10003(m, a+896)
	b = m.M
	if b4 == 0 {
		goto i
	}
	goto A
B:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eW
	goto u
j:
	aT = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aU
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aU
	Fn9179(m, a+1920, a+496, a+480)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eU
	goto B
ac:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aP
	Fn10157(m, a+1920, a+368, 97264, 6210960)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = B
	aR = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eO
	Fn9870(m, a+1920, a+352, a+336, a+320)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eQ
	goto u
ab:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eE
	Fn8778(m, a+1744, a+592)
	b = m.M
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if 1 < uint64(aK+-1) {
		goto am
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto C
	}
	goto j
ad:
	aI = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aJ
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aJ
	Fn9192(m, a+1920, a+400, a+384)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = eA
	goto ae
C:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aL
	Fn10157(m, a+1936, a+560, 97264, 6210888)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aN = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aO
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eK
	Fn9870(m, a+1920, a+544, a+528, a+512)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eM
	goto B
am:
	if aK == 0 {
		goto j
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eG
	cf = Fn10003(m, a+576)
	b = m.M
	if cf == 0 {
		goto j
	}
	goto C
v:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	if 1 < uint64(aV+-1) {
		goto an
	}
	bm = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto k
	}
	goto b
af:
	if D == 0 {
		goto b
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e3
	cm = Fn10003(m, a+288)
	b = m.M
	if cm == 0 {
		goto b
	}
	goto v
k:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4676634170280116224
	if q != 1 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_add(bd, float64(1))
ap:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fd
	Fn8883(m, a+1920, a+224, a+208)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aY
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fe
	if aY&4294967167 != 67 {
		goto aq
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fg
ar:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fm
	Fn10157(m, a+1920, a+176, 392, 3659640)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aZ
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fn
	if aZ&4294967167 != 67 {
		goto as
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fp
at:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if fu&4294967167 != 67 {
		goto au
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fw
av:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a1
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = v
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = E
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = E
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fC
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = E
	Fn10143(m, a+2080, 7, a+1568)
	b = m.M
	goto b
an:
	if aV == 0 {
		goto k
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e5
	cn = Fn10003(m, a+272)
	b = m.M
	if cn != 0 {
		goto b
	}
	goto k
ao:
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aW
	aX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aX
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aX
	Fn9558(m, a+1920, a+256, a+240)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = e9
	goto ap
aq:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fi
	Fn9072(m, a+1920, a+192)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ar
as:
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fr
	Fn9072(m, a+1920, a+160)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto at
au:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fy
	Fn9072(m, a+1920, a+144)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto av
w:
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fF
	Fn10157(m, a+1920, a+112, 313664, 3659712)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fJ
	Fn9870(m, a+1920, a+96, a+80, a+64)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fL
	cx = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cx == 0 {
		goto aw
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fP
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto f
ag:
	if a2 == 0 {
		goto x
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fE
	cu = Fn10003(m, a+128)
	b = m.M
	if cu == 0 {
		goto x
	}
	goto w
aw:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fR
	goto f
ah:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fX
	goto f
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bM, a, bN, bO, bP, bQ, bR, bS, bT, bU, l, d, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, H, n, I, q, j, J, b5, b6, K, b7 int32
	var b8, b9, ca, cb, L, r, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, N, O, P, co, s, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var t, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c, Q, c1, c2, i, c3, c4, R, c5, c6, c7, S, c8, c9, da, db int64
	var dc, T, U, dd, de, V, df, dg, dh, W, X, di, dj, dk, dl, dm int64
	var dn, Y, do, dp, Z, aa, ab, dq, dr, ds, dt, ac, du, dv, dw, ad int64
	var ae, af, ag, dx, dy, dz, dA, dB, dC, h, dD, u, ah, dE, dF, o int64
	var ai, aj, dG, ak, al, dH, dI, dJ, dK, dL, am, an, dM, dN, dO, dP int64
	var ao, ap, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aq, d2 int64
	var d3, ar, as, at, au, d4, d5, d6, d7, av, d8, d9, ea, eb, aw, ax int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ay, ek, el, az, em, en, eo, ep int64
	var aA, eq, er, es, et, aB, aC, eu, ev, aD, aE, ew, ex, ey, v, w int64
	var ez, eA, eB, eC, aF, aG, eD, eE, aH, aI, aJ, aK, aL, eF, aM, aN int64
	var eG, aO, eH, x, y, aP, aQ, aR, eI, aS, aT, eJ, eK, eL, eM, eN int64
	var eO, aU, aV, eP, eQ, eR, eS, eT, eU, aW, aX, aY, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, aZ, a0, a1, a2, e7, e8, e9, fa int64
	var fb, fc, fd, fe, a3, a4, a5, a6, a7, ff, z, A, fg, a8, fh, B int64
	var C, a9, ba, bb, bc, fi, fj, fk, fl, fm, fn, bd, be, fo, fp, fq int64
	var fr, bf, bg, fs, ft, fu, fv, fw, fx, bh, fy, fz, bi, bj, bk, bl int64
	var bm, fA, D, E, fB, bn, p, fC, fD, fE, bo, bp, fF, fG, fH, fI int64
	var bq, br, fJ, fK, fL, fM, fN, fO, bs int64
	var fP, F, fQ, fR, fS, fT, fU, bt, bu, k, fV, fW, g, fX, bv, fY float64
	var G, bw, bx, by, bz, bA, bB, bC, f, bD, bE, bF, bG, e, bH, bI float64
	var bJ, fZ, f0, f1, f2, f3, f4, f5, bK, bL, f6, f7, f8 float64
	bM = m.G0
	a = bM - 4768
	m.G0 = a
	if 33030144 <= uint32(a+2720) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bN-(a+2720)) < 131073 {
		goto j
	}
	Fn8678(m, a+2720)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if Q == c {
		goto k
	}
	if Q != 7 {
		goto t
	}
	fP = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fP) == 0 {
		goto k
	}
t:
	c1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c2
	Fn10157(m, a+2176, a+1904, 268120, 4282872)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	F = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	c3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c4
	Fn10157(m, a+2704, a+1888, 214592, 4282944)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if R == 0 {
		goto l
	}
	if R != 7 {
		goto u
	}
	fQ = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	if base.I32_trunc_sat_f64_u(fQ) == 0 {
		goto l
	}
u:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c6
	Fn10157(m, a+2176, a+1872, 127160, 4283016)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c7
	fR = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = fR
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if S == 0 {
		goto m
	}
	if S != 7 {
		goto v
	}
	fS = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(fS) == 0 {
		goto m
	}
v:
	c8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c9
	Fn10157(m, a+2176, a+1856, 136600, 4283088)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = da
	fT = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = fT
	db = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dc
	Fn10157(m, a+2176, a+1840, 136616, 4283160)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = T
	dd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = de
	Fn10157(m, a+2624, a+1824, 268120, 4283232)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	V = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	fU = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = fU
	df = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = V
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dh
	Fn10157(m, a+2176, a+1808, 128816, 4283304)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = W
	Fn10157(m, a+2608, a+1792, 111328, 4283376)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dn
	Fn9870(m, a+2160, a+1776, a+1760, a+1744)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if 1 < uint64(Y+-1) {
		goto w
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto g
	}
c:
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bs
	*(*int64)(unsafe.Add(b, uint32(l0))) = bs
	m.G0 = a + 4768
	return
a:
	return
m:
	Fn10017(m, 42, 96968)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96968)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96968)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = Z
	aa = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ab
	dq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ab
	Fn9900(m, a+2560, a+1712, a+1696)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dt
	Fn10157(m, a+2544, a+1680, 268120, 4283448)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = 37
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = k
	ac = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	du = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	fV = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = fV
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ac
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dw
	Fn10157(m, a+2528, a+1664, 128816, 4283520)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ad
	Fn10157(m, a+2496, a+1648, 217480, 4283592)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = af
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dA
	Fn9870(m, a+2464, a+1632, a+1616, a+1600)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dC
	Fn9551(m, a+2176, a+1584)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	fW = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	H = base.I32_trunc_sat_f64_u(fW)
	n = l + H
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	if I < 1 {
		goto n
	}
	q = l
	j = 0
	J = I
	g = float64(0)
x:
	if uint32(J) <= uint32(j) {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(b5) <= uint32(j) {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(n)+4))
	h = *(*int64)(unsafe.Add(b, uint32(q+b6)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	o = 1
	G = base.F64_reinterpret_i64(h)
o:
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = o
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aj
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dG
	Fn10157(m, a+2400, a+1552, 433120, 4283664)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ak
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dK
	Fn9870(m, a+2368, a+1536, a+1520, a+1504)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = i
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dL
	Fn10157(m, a+2336, a+1488, 433120, 4283736)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = am
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dP
	Fn9870(m, a+2112, a+1472, a+1456, a+1440)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if ap != 1 {
		goto z
	}
	if ao != 1 {
		e = g
		goto b
	}
	if base.F64_eq(bw, bx) != 0 {
		goto f
	}
	e = g
b:
	N = j + 1
	O = *(*int32)(unsafe.Add(b, uint32(n)))
	if N < O {
		q = q + 8
		j = N
		J = O
		g = e
		goto x
	}
	bH = float64(0)
	if base.F64_gt(e, bH)|base.F64_lt(e, bH) == 0 {
		goto n
	}
	s = 0
p:
	es = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = et
	Fn10157(m, a+2176, a+1088, 217112, 4283952)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aB
	eu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ev
	Fn9881(m, a+2176, a+1072, a+1056)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aD
	aE = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aE
	ew = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ex = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aE
	Fn9900(m, a+2224, a+1040, a+1024)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = i
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ey
	Fn10157(m, a+2176, a+1008, 433976, 4284024)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = v
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eC
	Fn9870(m, a+2208, a+992, a+976, a+960)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aF
	aG = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aG
	eD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	eE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aG
	Fn9900(m, a+2176, a+944, a+928)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aH
	Fn10157(m, a+2176, a+912, 435256, 4284096)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aK
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	fZ = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aL
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eF
	Fn10157(m, a+2480, a+896, 128816, 4284168)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aM
	Fn10157(m, a+2176, a+880, 195976, 4284240)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eG
	f0 = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = f0
	t = Fn10106(m, 0, 2)
	b = m.M
	f1 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = f1
	aO = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aO
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eH
	Fn10157(m, a+2176, a+864, 128816, 4284312)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = x
	Fn10157(m, a+2176, a+848, 196040, 4284384)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = k
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	f2 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aR
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eI
	Fn10157(m, a+2304, a+832, 128816, 4284456)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aS
	Fn10157(m, a+2272, a+816, 216848, 4284528)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eO
	Fn9870(m, a+2176, a+800, a+784, a+768)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aV
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aU
	Fn9870(m, a+2016, a+752, a+736, a+720)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eU
	Fn10112(m, t, 0, a+704)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l+t))) = 1
	aW = 4683277419535138816
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aW
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(t)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aX
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aW
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eZ
	Fn9876(m, a+2192, a+688, a+672, a+656, a+640)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e5
	Fn9870(m, a+2176, a+624, a+608, a+592)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e6
	Fn10157(m, a+2176, a+576, 433072, 4284600)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a0
	a1 = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aZ
	e7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	e8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e7
	Fn9900(m, a+2512, a+560, a+544)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fe
	Fn9870(m, a+2176, a+528, a+512, a+496)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if s != 0 {
		goto A
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a3
	Fn10157(m, a+2176, a+480, 434816, 4284672)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = a6
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	f3 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a7
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ff
	Fn10157(m, a+2176, a+464, 128816, 4284744)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	Fn10157(m, a+2176, a+448, 182800, 4284816)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	f4 = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	f5 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fg
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = f4
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a8
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fh
	Fn10157(m, a+2176, a+432, 128816, 4284888)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = B
	Fn10157(m, a+2176, a+416, 178848, 4284960)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ba
	bb = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a9
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fn
	Fn9933(m, a+2176, a+400, a+384, a+368, a+352, a+336)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = be
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bd
	Fn9870(m, a+2320, a+320, a+304, a+288)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bf
	bg = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bf
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fx
	Fn9876(m, a+2176, a+272, a+256, a+240, a+224)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
A:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if 1 < uint64(bh+-1) {
		goto B
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto h
	}
	goto c
w:
	if Y == 0 {
		goto g
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dp
	bY = Fn10003(m, a+1728)
	b = m.M
	if bY != 0 {
		goto c
	}
	goto g
n:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if 1 < uint64(aA+-1) {
		goto C
	}
	P = 1
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == P {
		s = P
		goto p
	}
	goto c
e:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(H)
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ah
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dE
	Fn9424(m, a+2176, a+1568, j)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	fY = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	o = dF
	G = fY
	goto o
y:
	if h&4398046511104 == 0 {
		goto D
	}
	K = a + 2176
	*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	fX = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	u = dD
	bv = fX
E:
	if base.I32_wrap_i64(u) != 0 {
		o = u
		G = bv
		goto o
	}
	goto e
D:
	u = int64(uint64(h)>>43) & 255
	bv = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto E
f:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = d1
	Fn9886(m, a+2096, a+1360, a+1344)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if 1 < uint64(aq+-1) {
		goto F
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto q
	}
	f = g
d:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ej
	Fn9886(m, a+2064, a+1168, a+1152)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(ay+-1) {
		goto G
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto r
	}
	e = f
	goto b
z:
	L = base.I32_wrap_i64(ao)
	r = base.I32_wrap_i64(ap)
	if r&-129 != 67 {
		goto H
	}
	if L&-129 == 67 {
		goto I
	}
H:
	if r != L {
		e = g
		goto b
	}
	if r != 4 {
		goto J
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dT
	cc = Fn10146(m, a+1424, a+1408)
	b = m.M
	if cc == 0 {
		goto f
	}
	e = g
	goto b
I:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dX
	cd = Fn10130(m, a+1392, a+1376)
	b = m.M
	if cd == 0 {
		e = g
		goto b
	}
	goto f
J:
	if base.I32_trunc_sat_f64_u(bw) == base.I32_trunc_sat_f64_u(bx) {
		goto f
	}
	e = g
	goto b
q:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ar
	Fn10157(m, a+2288, a+1312, 435008, 4283808)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = at
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d7
	Fn9870(m, a+2080, a+1296, a+1280, a+1264)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(av+-1) {
		goto K
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto s
	}
L:
	f = float64(1)
	goto d
F:
	if aq == 0 {
		f = g
		goto d
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = d3
	cf = Fn10003(m, a+1328)
	b = m.M
	if cf == 0 {
		f = g
		goto d
	}
	goto q
s:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eb
	Fn10157(m, a+2256, a+1232, 430568, 4283880)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aw
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ef
	Fn9870(m, a+2176, a+1216, a+1200, a+1184)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto L
K:
	bC = float64(1)
	if av == 0 {
		f = bC
		goto d
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d9
	ci = Fn10003(m, a+1248)
	b = m.M
	if ci == 0 {
		f = bC
		goto d
	}
	goto s
r:
	az = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if 1 < uint64(az+-1) {
		goto M
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto i
	}
	e = f
	goto b
G:
	if ay == 0 {
		e = f
		goto b
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = el
	cm = Fn10003(m, a+1136)
	b = m.M
	if cm == 0 {
		e = f
		goto b
	}
	goto r
i:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ep
	e = f
	goto b
M:
	if az == 0 {
		goto i
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = en
	cn = Fn10003(m, a+1120)
	b = m.M
	if cn != 0 {
		e = f
		goto b
	}
	goto i
C:
	if aA == 0 {
		goto c
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = er
	co = Fn10003(m, a+1104)
	b = m.M
	if co == 0 {
		goto c
	}
	s = 1
	goto p
h:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bi
	Fn10157(m, a+2176, a+192, 434816, 4285032)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bl
	bm = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	f6 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bm
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fA
	Fn10157(m, a+2176, a+176, 128816, 4285104)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn10157(m, a+2176, a+160, 182800, 4285176)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f7 = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	f8 = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fB
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = f7
	bn = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bn
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fE
	Fn9870(m, a+2176, a+144, a+128, a+112)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bp
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bo
	Fn9870(m, a+2384, a+96, a+80, a+64)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bq
	br = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bq
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a))) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fO
	Fn9876(m, a+2176, a+48, a+32, a+16, a)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
B:
	if bh == 0 {
		goto c
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fz
	cR = Fn10003(m, a+208)
	b = m.M
	if cR == 0 {
		goto c
	}
	goto h
	goto h
}
func Fn1597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bJ, a, bK, bL, bM, bN, bO, bP, bQ, e, D, E, q, F, d, G int32
	var bR, bS, H, bT, r, bU, bV, bW, I, bX, bY, bZ, f, n, b0, J int32
	var b1, b2, K, s, b3, b4, b5, L, b6, b7, b8, N, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, o, h, co, cp, cq int32
	var O, cr, cs, ct, cu, cv, P, cw, cx, Q, R, cy, cz, S, t, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, cK, cL, T, v, g, cM int32
	var U, cN, cO, V, i, cP, cQ, W, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di int32
	var c, X, Y, Z, dj, dk, dl, dm, aa, ab, dn, do, dp, dq, j, dr int64
	var ds, dt, du, k, ac, ad, dv, dw, dx, dy, dz, ae, af, dA, ag, dB int64
	var dC, w, ah, ai, dD, dE, aj, ak, x, al, dF, dG, dH, dI, dJ, p int64
	var l, y, am, dK, dL, an, ao, ap, dM, dN, dO, dP, aq, ar, dQ, as int64
	var dR, dS, dT, z, dU, at, au, dV, dW, dX, dY, av, aw, ax, ay, dZ int64
	var d0, d1, d2, az, d3, d4, d5, d6, aA, aB, d7, d8, aC, aD, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, aE, ek, el, A, B, aF, em int64
	var aG, en, eo, aH, ep, eq, aI, aJ, er, es, C, et, aK, aL, eu, ev int64
	var aM, aN, ew, ex, aO, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, aP int64
	var aQ, eI, eJ, eK, eL, aR, aS, eM, eN, eO, eP, aT, eQ, eR, aU, aV int64
	var eS, eT, aW, aX, eU, aY, aZ, eV, eW, a0, a1, eX, eY, a2, eZ, e0 int64
	var e1, e2, e3, a3, a4, a5, e4, e5, e6, e7, e8, e9, a6, fa, fb, fc int64
	var fd, fe, a7, ff, fg, fh, a8, a9, fi, fj, fk, fl, fm, fn, fo, fp int64
	var ba, bb, fq, fr, fs, ft, bc, bd, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, be, bf, bg, bh, bi, fK, fL, fM int64
	var bj, bk, bl, bm, fN, fO, bn, fP, fQ, bo, bp, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	var gc, bq, br, bs, bt, bu, bv, bw, bx, gd, ge, gf, gg int64
	var gh, gi, by, bz, gj, gk, gl, gm, gn, bA, bB, bC, gp, bD, gq, bE float64
	var bF, gr, gs, gt, gu, gv, bG, gw, bH, bI float64
	bJ = m.G0
	a = bJ - 4480
	m.G0 = a
	if 33030144 <= uint32(a+2432) {
		goto s
	}
	bK = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bK-(a+2432)) < 131073 {
		goto s
	}
	Fn8678(m, a+2432)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = X
	Y = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = Y
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	Fn8869(m, l0, a+1632, a+1616, a+1600)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dk
	Fn10157(m, a+2416, a+1584, 127048, 4730352)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dm
	Fn10157(m, a+2400, a+1568, 622128, 4730424)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aa
	gh = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	ab = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2408)))
	if ab == 72 {
		goto v
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = do
	Fn9115(m, a+2384, a+1552)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dq
	Fn10116(m, a+1536)
	b = m.M
v:
	bQ = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	D = e + l1
	E = base.I32_trunc_sat_f64_u(gh)
	q = e + E
	F = a + 1712
	d = bQ
c:
	if ab != 72 {
		goto w
	}
	G = *(*int32)(unsafe.Add(b, uint32(q)))
	if G <= d {
		goto h
	}
	if uint32(G) <= uint32(d) {
		goto i
	}
	bR = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(bR) <= uint32(d) {
		goto i
	}
	bS = *(*int32)(unsafe.Add(b, uint32(q)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+bS+d<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = j
j:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = af
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = dA
	if base.I32_wrap_i64(af) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(E)
	ag = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ag
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dB
	Fn9424(m, a+2352, a+1472, d)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
y:
	f = d + 1
k:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = dC
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = w
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ah
	n = base.I32_wrap_i64(ah)
	if uint32(n+-80) < 12 {
		y = w
		goto t
	}
	gk = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	ai = 0
	if n == 72 {
		p = ai
		goto l
	}
	if n == 195 {
		p = ai
		goto l
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dE
	Fn9115(m, a+1952, a+1456)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aj
	Fn10116(m, a+1440)
	b = m.M
	gl = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	J = base.I32_trunc_sat_f64_u(gl)
	x = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	al = x & 4294967295
	if al != 0 {
		goto z
	}
	if J == 0 {
		p = x
		goto l
	}
z:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dG
	Fn8912(m, a+1952, a+1408)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dI
	Fn9207(m, a+1952, a+1392)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	gm = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	N = base.B2i32(al == 0) | base.B2i32(J != 0)
	bA = gm
	at = dJ
	au = x
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = bA
	if au != 0 {
		goto B
	}
	if N == 0 {
		goto C
	}
B:
	Fn10117(m)
	b = m.M
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dW
	Fn9116(m, a+1952, a+1312)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
C:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dY
	Fn10157(m, a+1952, a+1296, 622144, 4730496)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = av
	Fn10157(m, a+1952, a+1280, 139696, 4730568)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ax
	cc = Fn10129(m, a+1264, 128088, 8)
	b = m.M
	if cc == 0 {
		d = f
		goto c
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d0
	Fn10157(m, a+2288, a+1248, 622144, 4730640)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d2
	Fn10157(m, a+2272, a+1232, 128088, 4730712)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(az+-1) {
		goto D
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		d = f
		goto c
	}
E:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d6
	Fn10157(m, a+1952, a+1200, 622144, 4730784)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aA
	d7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d8
	Fn10157(m, a+1952, a+1184, 127048, 4730856)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aC
	Fn10157(m, a+1952, a+1168, 622128, 4730928)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ec
	Fn10157(m, a+2224, a+1152, 622144, 4731000)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ee
	Fn10157(m, a+2208, a+1136, 97168, 4731072)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ei
	Fn9900(m, a+2240, a+1120, a+1104)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	gp = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	aE = ej
	bD = gp
m:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = el
	Fn10157(m, a+1952, a+1088, 622144, 4731144)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = A
	Fn10157(m, a+1952, a+1072, 139696, 4731216)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aF
	em = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = em
	o = base.I32_wrap_i64(aF)
	if o|128 != 195 {
		goto b
	}
	gq = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	h = e + base.I32_trunc_sat_f64_u(gq)
	co = *(*int32)(unsafe.Add(b, uint32(h)))
	switch co + -6 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(l1)
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(D)+1120)))
	gr = *(*float64)(unsafe.Add(b, uint32(D)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aX
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eU
	Fn10157(m, a+1952, a+192, 487464, 4732872)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aY
	u = Fn10106(m, 0, 2)
	b = m.M
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eW
	Fn10157(m, a+1952, a+176, 128032, 4732944)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a0
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eY
	Fn10157(m, a+1952, a+160, 139696, 4733016)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a2
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eZ
	if a2&4294967167 != 67 {
		goto I
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = e1
J:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = a4
	*(*int64)(unsafe.Add(b, uint32(F))) = a4
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = a3
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = 4688991306586783744
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = 4693671858866749440
	T = a + 1952
	v = 3
	Fn10143(m, T, v, a+1696)
	b = m.M
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = e5
	Fn9120(m, T, v)
	b = m.M
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = e7
	gs = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	g = e + base.I32_trunc_sat_f64_u(gs)
	cM = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(cM)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4688354277037441024
	gt = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = gt
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(e8)
	gu = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = gu
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(e9)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(v)
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	if U != 0 {
		goto K
	}
	cN = Fn10115(m, 631528)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(cN)
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a6
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fc
	Fn9394(m, a+1952, a+128, 2383080, a+112)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
L:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fe
	Fn10112(m, u, 0, a+96)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+u))) = 1
	V = 3
	Fn9120(m, a+2016, V)
	b = m.M
	gv = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	i = e + base.I32_trunc_sat_f64_u(gv)
	cP = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(cP)
	cQ = 18439
	*(*uint16)(unsafe.Add(b, uint32(i)+17)) = uint16(cQ)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4693671515269365760
	*(*int64)(unsafe.Add(b, uint32(i)+32)) = 0
	bG = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = bG
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(V)
	W = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if W != 0 {
		goto M
	}
	cR = Fn10115(m, 631568)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(cR)
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a7
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fh
	Fn9394(m, a+1952, a+80, 2383152, a+64)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
N:
	a8 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a9
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a8
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a))) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fn
	Fn9876(m, a+1952, a+48, a+32, a+16, a)
	b = m.M
	cT = m.ExcPending
	if cT == 0 {
		aE = 72
		bD = bG
		goto m
	}
a:
	return
i:
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ae
	goto j
h:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if dx != 0 {
		goto O
	}
	gj = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.I32_trunc_sat_f64_u(gj) == 0 {
		goto P
	}
O:
	Fn10117(m)
	b = m.M
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dz
	Fn9116(m, a+1952, a+1488)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
P:
	m.G0 = a + 4480
	return
w:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ds
	Fn9207(m, a+1952, a+1520)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = du
	gi = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	r = e + base.I32_trunc_sat_f64_u(gi)
	bU = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(bU) < 3 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(bV) <= 2 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(b, uint32(r)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bW)+16))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = k
o:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if 1 < uint64(ad+-1) {
		goto R
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		f = d
		goto k
	}
	goto h
x:
	if j&4398046511104 != 0 {
		H = a + 1952
		*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
n:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ac
	goto o
Q:
	if k&4398046511104 != 0 {
		I = a + 1920
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
R:
	if ad == 0 {
		f = d
		goto k
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dw
	bX = Fn10003(m, a+1504)
	b = m.M
	if bX == 0 {
		f = d
		goto k
	}
	goto h
p:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	gn = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	N = 0
	bA = gn
	at = dU
	au = z
	goto A
e:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ar
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = dQ
	if base.I32_wrap_i64(ar) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(K)
	as = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = as
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dR
	Fn9424(m, a+2304, a+1424, 1)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
S:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = dT
	z = p
	goto p
q:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aq
	goto e
t:
	if n&-129 != 67 {
		goto T
	}
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = am
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dL
	an = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = am
	Fn9060(m, a+2320, a+1344, a+1328)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	z = y
	goto p
l:
	if n != 72 {
		y = p
		goto t
	}
	K = base.I32_trunc_sat_f64_u(gk)
	s = e + K
	b3 = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(b3) < 2 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(b4) <= 1 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+b5)+8))
	if l == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+1952)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		L = a + 1952
		*(*int64)(unsafe.Add(b, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
T:
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ao
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ap
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ap
	Fn9878(m, a+1952, a+1376, a+1360)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = dP
	z = y
	goto p
D:
	if az == 0 {
		d = f
		goto c
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d4
	cf = Fn10003(m, a+1216)
	b = m.M
	if cf == 0 {
		d = f
		goto c
	}
	goto E
f:
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aE
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fz
	Fn10157(m, a+2160, a+720, 127048, 4731432)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fB
	Fn10157(m, a+2144, a+704, 622128, 4731504)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fD
	Fn10157(m, a+2128, a+688, 127032, 4731576)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fH
	Fn9900(m, a+2176, a+672, a+656)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fJ
	Fn10157(m, a+1952, a+640, 622176, 4731648)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bf
	bg = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bg
	bh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = be
	Fn9940(m, a+2112, a+624, a+608)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bi
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fK
	if base.I32_wrap_i64(bi) != 0 {
		goto U
	}
	gw = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(gw) == 0 {
		d = f
		goto c
	}
U:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fM
	Fn10157(m, a+1952, a+592, 3152, 4731720)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bj
	Fn10157(m, a+1952, a+576, 139696, 4731792)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bl
	c6 = Fn10129(m, a+560, 595240, 10)
	b = m.M
	if c6 == 0 {
		d = f
		goto c
	}
	fN = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fO
	Fn8778(m, a+1760, a+544)
	b = m.M
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if 1 < uint64(bn+-1) {
		goto V
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto r
	}
u:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gc
	Fn10157(m, a+1952, a+368, 3152, 4732152)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bq
	Fn10157(m, a+1952, a+352, 3152, 4732224)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bs
	Fn10157(m, a+1952, a+336, 183536, 4732296)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	Fn10157(m, a+1952, a+320, 111736, 4732368)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bx
	gd = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bw
	Fn8871(m, a+1952, a+304, a+288)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gg
	d = f
	goto c
g:
	fo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fp
	Fn10157(m, a+1952, a+928, 127048, 4732656)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ba
	Fn10157(m, a+1952, a+912, 622128, 4732728)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ft
	Fn10157(m, a+1952, a+896, 598376, 4732800)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bd
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bc
	Fn9900(m, a+1952, a+880, a+864)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fx
	goto m
W:
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aV
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eT
	aW = 4683538553546735616
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aV
	cH = Fn10130(m, a+960, a+944)
	b = m.M
	if cH != 0 {
		goto g
	}
	goto b
X:
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aT
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eR
	aU = 4693408869429280768
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aT
	cG = Fn10130(m, a+992, a+976)
	b = m.M
	if cG == 0 {
		goto b
	}
	goto g
d:
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eH
	Fn10157(m, a+1952, a+272, 127048, 4732440)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	Fn10157(m, a+1952, a+256, 622128, 4732512)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eL
	Fn10157(m, a+1952, a+240, 598376, 4732584)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aS
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aR
	Fn9900(m, a+1952, a+224, a+208)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eP
	goto m
Y:
	S = base.I32_wrap_i64(C)
	t = base.I32_wrap_i64(aK)
	if t&-129 != 67 {
		goto Z
	}
	if S&-129 == 67 {
		goto aa
	}
Z:
	if t != S {
		goto d
	}
	if t != 4 {
		goto ab
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eB
	cA = Fn10146(m, a+784, a+768)
	b = m.M
	if cA == 0 {
		goto f
	}
	goto d
G:
	if o != 195 {
		goto ac
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	Q = cw
ad:
	R = Q & 65535
	if R == 116 {
		goto ae
	}
	if R != 108 {
		goto b
	}
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aL
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ev
	aM = 4693418558875500544
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aL
	cy = Fn10130(m, a+1024, a+1008)
	b = m.M
	if cy != 0 {
		goto g
	}
	goto b
H:
	if o != 195 {
		goto af
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	P = cu
ag:
	switch P&65535 + -111 {
	case 0:
		goto W
	default:
		goto b
	case 4:
		goto X
	}
F:
	if o != 195 {
		goto ah
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	O = cp
ai:
	if O != 98 {
		goto b
	}
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aG
	en = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eo
	aH = 4693387085355155456
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aG
	cr = Fn10130(m, a+848, a+832)
	b = m.M
	if cr == 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eq
	Fn10157(m, a+1952, a+816, 598376, 4731288)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aI
	er = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = es
	Fn10157(m, a+1952, a+800, 598376, 4731360)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = C
	et = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = et
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if aK != 1 {
		goto Y
	}
	if C != 1 {
		goto d
	}
	if base.F64_eq(bE, bF) != 0 {
		goto f
	}
	goto d
ah:
	cq = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	O = cq
	goto ai
af:
	cv = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	P = cv
	goto ag
ac:
	cx = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	Q = cx
	goto ad
ae:
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aN
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ex
	aO = 4693414504426373120
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aN
	cz = Fn10130(m, a+1056, a+1040)
	b = m.M
	if cz != 0 {
		goto g
	}
	goto b
ab:
	if base.I32_trunc_sat_f64_u(bE) == base.I32_trunc_sat_f64_u(bF) {
		goto f
	}
	goto d
aa:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eF
	cB = Fn10130(m, a+752, a+736)
	b = m.M
	if cB == 0 {
		goto d
	}
	goto f
I:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e3
	Fn9072(m, a+1952, a+144)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto J
K:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(U)
	goto L
M:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(W)
	goto N
r:
	bo = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bp
	fR = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bp
	Fn9303(m, a+2096, a+512, a+496, -130334799)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fW
	Fn10157(m, a+2080, a+480, 3152, 4731864)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fY
	Fn10157(m, a+2064, a+464, 3152, 4731936)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f0
	Fn10157(m, a+2048, a+448, 183536, 4732008)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f2
	Fn10157(m, a+2032, a+432, 111736, 4732080)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	f6 = *(*int64)(unsafe.Add(b, uint32(l0)))
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f5
	Fn9870(m, a+1952, a+416, a+400, a+384)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ga
	d = f
	goto c
V:
	if bn == 0 {
		goto u
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fQ
	c7 = Fn10003(m, a+528)
	b = m.M
	if c7 == 0 {
		goto u
	}
	goto r
	goto r
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b9, b, ca, cb, W, c, e, cc, f, G, cd, X, Y, Z, ce, cf int32
	var cg, ch, ci, aa, g, cj, h, H, ck, ab, ac, ad, cl, cm, ae, i int32
	var cn, j, I, co, af, ag, ah, cp, cq, cr, cs, ct, ai, k, cu, l int32
	var J, cv, aj, ak, al, cw, cx, cy, cz, am, n, cA, o, K, cB, an int32
	var ao, ap, cC, cD, cE, cF, aq, p, cG, q, L, cH, ar, as, at, cI int32
	var cJ, cK, au, r, cL, s, N, cM, av, aw, ax, cN, cO, cP, cQ, ay int32
	var cR, cS, cT, cU, az, t, cV, u, O, cW, aA, aB, aC, cX, aD, v int32
	var cY, w, P, cZ, aE, aF, aG, c0, aH, x, c1, y, Q, c2, aI, aJ int32
	var aK, c3, c4, aL, z, c5, A, R, c6, aM, aN, aO, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, aP, dy, dz, dA, dB, dC int32
	var d, dD, dE, dF, dG, aQ, aR, dH, dI, aS, aT, dJ, dK, aU, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, aV, aW, aX, aY, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, aZ, a0, d1, d2, a1, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, a2, a3, a4, a5, a6, a7, ed, ee, a8, a9, ef, eg, ba, eh, ei int64
	var ej, ek, el, em, bb, bc, B, C, en, eo, ep, eq, bd, be, er, es int64
	var bf, et, eu, ev, ew, ex, ey, ez, eA, S, T, bg, bh, eB, eC, bi int64
	var eD, eE, eF, eG, eH, eI, bj, bk, D, bl, bm, eJ, eK, eL, eM, bn int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, U int64
	var V, bo, bp, fi, fj, fk, fl, fm, fn, bq, br, fo, fp, bs, bt, fq int64
	var fr, fs, ft, fu, fv, E, F, fw, fx, fy, fz, fA, fB, bu, bv, fC int64
	var fD, bw, fE, fF, bx, by, fG, fH, bz, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, bA, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, bB, f8, f9, ga, gb, bC, bD, gc, gd, bE, ge, gf int64
	var gg, gh, bF, bG, gi, gj, bH, gk, gl, gm, gn, bI, bJ, gp, gq, gr int64
	var gs, bK, bL, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, bM, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, gV, bN, bO, gW, gX, gY, gZ, bP, bQ, g0, g1, bR, bS, g2, g3 float64
	var bT, bU, g4, g5, bV, bW, g6, g7, g8, g9, ha, hb, hc, hd, he, hf float64
	var hg, hh, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, hi float64
	b9 = m.G0
	b = b9 - 4512
	m.G0 = b
	if 33030144 <= uint32(b+2464) {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ca-(b+2464)) < 131073 {
		goto h
	}
	Fn8678(m, b+2464)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gU = *(*float64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dD == 7 {
		goto F
	}
	e = W
G:
	if e == 0 {
		f = W
		goto H
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = cc
H:
	if f == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(G)>>16) != f {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + cd
	Y = G & 65535
	Z = Y << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dE
	gV = *(*float64)(unsafe.Add(a, uint32(X+Z+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = gV
I:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aQ
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dI
	Fn9881(m, b+2448, b+1760, b+1744)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aS
	aT = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aT
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aS
	Fn9906(m, b+2224, b+1728, b+1712)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(aU+-1) {
		goto J
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto j
	}
k:
	ae = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto K
	}
	i = ae
L:
	if i == 0 {
		j = ae
		goto M
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cn
M:
	if j == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(I)>>16) != j {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + co
	ag = I & 65535
	ah = ag << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dY
	gZ = *(*float64)(unsafe.Add(a, uint32(af+ah+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = gZ
N:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aZ
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d2
	Fn9881(m, b+2176, b+1568, b+1552)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(a1+-1) {
		goto O
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto m
	}
n:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a8
	a9 = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a9
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a8
	Fn9906(m, b+2144, b+1408, b+1392)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(ba+-1) {
		goto P
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto o
	}
p:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bd
	be = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = be
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bd
	Fn9906(m, b+2080, b+1264, b+1248)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(bf+-1) {
		goto Q
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto q
	}
r:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bu
	bv = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bv
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	Fn9906(m, b+1920, b+640, b+624)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bw+-1) {
		goto R
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto f
	}
b:
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gA
	Fn10155(m, b+2416, b+224, 245448, 3455160, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gC
	aP = c + l1
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+144)))
	hi = *(*float64)(unsafe.Add(a, uint32(aP)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gD
	Fn10157(m, b+2240, b+208, 237976, 3455232)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gH
	Fn10155(m, b+2352, b+192, 245536, 3455304, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gJ
	Fn10157(m, b+2336, b+176, 262944, 3455376)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gM
	Fn9876(m, b+1792, b+160, b+144, b+128, b+112)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gT
	Fn10015(m, b+96)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
F:
	e = base.I32_trunc_sat_f64_u(gU)
	goto G
i:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dG
	Fn9162(m, b+2240, b+1776, 244960, 3453720)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto I
c:
	m.G0 = b + 4512
	return
j:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dO
	Fn9907(m, b+2240, b+1680)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aa = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto S
	}
	g = aa
T:
	if g == 0 {
		h = aa
		goto U
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cj
U:
	if h == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(H)>>16) != h {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + ck
	ac = H & 65535
	ad = ac << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dQ
	gX = *(*float64)(unsafe.Add(a, uint32(ab+ad+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = gX
V:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aX
	aY = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aV
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dT
	Fn9876(m, l0, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto c
J:
	if aU == 0 {
		goto k
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dM
	ch = Fn10003(m, b+1696)
	a = m.M
	if ch == 0 {
		goto k
	}
	goto j
S:
	g = base.I32_trunc_sat_f64_u(gW)
	goto T
s:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dS
	Fn9162(m, b+2240, b+1664, 291720, 3453792)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto V
K:
	i = base.I32_trunc_sat_f64_u(gY)
	goto L
l:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d0
	Fn9162(m, b+2240, b+1584, 294248, 3453864)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto N
m:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d6
	Fn9907(m, b+2240, b+1520)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d8
	Fn9907(m, b+2240, b+1504)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ai = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto W
	}
	k = ai
X:
	if k == 0 {
		l = ai
		goto Y
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cu
Y:
	if l == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(J)>>16) != l {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + cv
	ak = J & 65535
	al = ak << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ea
	g1 = *(*float64)(unsafe.Add(a, uint32(aj+al+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g1
Z:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a5
	a6 = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a2
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a4
	Fn9876(m, l0, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto c
O:
	if a1 == 0 {
		goto n
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d4
	cr = Fn10003(m, b+1536)
	a = m.M
	if cr == 0 {
		goto n
	}
	goto m
W:
	k = base.I32_trunc_sat_f64_u(g0)
	goto X
t:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ec
	Fn9162(m, b+2240, b+1488, 291720, 3453936)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto Z
o:
	am = 0
	g2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ej == 7 {
		goto aa
	}
	n = am
ab:
	if n == 0 {
		o = am
		goto ac
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cA
ac:
	if o == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(K)>>16) != o {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	an = c + cB
	ao = K & 65535
	ap = ao << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ek
	g3 = *(*float64)(unsafe.Add(a, uint32(an+ap+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g3
ad:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bc
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bc
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = C
	Fn9933(m, l0, b+1344, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
P:
	if ba == 0 {
		goto p
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ei
	cz = Fn10003(m, b+1376)
	a = m.M
	if cz == 0 {
		goto p
	}
	goto o
aa:
	n = base.I32_trunc_sat_f64_u(g2)
	goto ab
u:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = em
	Fn9162(m, b+2240, b+1360, 291136, 3454008)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto ad
q:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ew
	aq = 0
	g4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ex == 7 {
		goto ae
	}
	p = aq
af:
	if p == 0 {
		q = aq
		goto ag
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cG
ag:
	if q == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(L)>>16) != q {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + cH
	as = L & 65535
	at = as << 3
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ey
	g5 = *(*float64)(unsafe.Add(a, uint32(ar+at+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g5
ah:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = S
	bg = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eB
	Fn9870(m, b+2048, b+1200, b+1184, b+1168)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(bi+-1) {
		goto ai
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto w
	}
d:
	az = 0
	ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto aj
	}
	t = az
ak:
	if t == 0 {
		u = az
		goto al
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cV
al:
	if u == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[12])))
	if int32(uint32(O)>>16) != u {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aA = c + cW
	aB = O & 65535
	aC = aB << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e3
	hb = *(*float64)(unsafe.Add(a, uint32(aA+aC+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = hb
am:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = e7
	aD = 0
	hc = *(*float64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e8 == 7 {
		goto an
	}
	v = aD
ao:
	if v == 0 {
		w = aD
		goto ap
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cY
ap:
	if w == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[13])))
	if int32(uint32(P)>>16) != w {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aE = c + cZ
	aF = P & 65535
	aG = aF << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e9
	hd = *(*float64)(unsafe.Add(a, uint32(aE+aG+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = hd
aq:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fd
	aH = 0
	he = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fe == 7 {
		goto ar
	}
	x = aH
as:
	if x == 0 {
		y = aH
		goto at
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = c1
at:
	if y == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[14])))
	if int32(uint32(Q)>>16) != y {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aI = c + c2
	aJ = Q & 65535
	aK = aJ << 3
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ff
	hf = *(*float64)(unsafe.Add(a, uint32(aI+aK+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = hf
au:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = U
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bo
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fi
	Fn9870(m, b+2320, b+880, b+864, b+848)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aL = 0
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fk == 7 {
		goto av
	}
	z = aL
aw:
	if z == 0 {
		A = aL
		goto ax
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c5
ax:
	if A == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[15])))
	if int32(uint32(R)>>16) != A {
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aM = c + c6
	aN = R & 65535
	aO = aN << 3
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fl
	hh = *(*float64)(unsafe.Add(a, uint32(aM+aO+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = hh
ay:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fp
	Fn9881(m, b+2240, b+816, b+800)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bt
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	Fn9876(m, b+2272, b+784, b+768, b+752, b+736)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = F
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	Fn9933(m, l0, b+720, b+704, b+688, b+672, b+656)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
Q:
	if bf == 0 {
		goto r
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eu
	cF = Fn10003(m, b+1232)
	a = m.M
	if cF == 0 {
		goto r
	}
	goto q
ae:
	p = base.I32_trunc_sat_f64_u(g4)
	goto af
v:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eA
	Fn9162(m, b+2240, b+1216, 245184, 3454080)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ah
w:
	au = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eF == 7 {
		goto az
	}
	r = au
aA:
	if r == 0 {
		s = au
		goto aB
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cL
aB:
	if s == 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[16])))
	if int32(uint32(N)>>16) != s {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + cM
	aw = N & 65535
	ax = aw << 3
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eG
	g7 = *(*float64)(unsafe.Add(a, uint32(av+ax+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g7
aC:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bk
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = D
	bl = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bl
	bm = 4688800816197271552
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eJ
	Fn9876(m, b+2016, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if cP != 2 {
		goto d
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(g8) != 1 {
		goto d
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eM
	Fn10155(m, b+2384, b+1056, 245448, 3454224, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ay = c + l1
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+144)))
	g9 = *(*float64)(unsafe.Add(a, uint32(ay)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bn
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eN
	Fn10157(m, b+2336, b+1040, 234448, 3454296)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eR
	Fn10155(m, b+2304, b+1024, 245536, 3454368, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eT
	Fn10157(m, b+2288, b+1008, 262944, 3454440)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eW
	Fn9876(m, b+2240, b+992, b+976, b+960, b+944)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto d
ai:
	if bi == 0 {
		goto d
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eE
	cK = Fn10003(m, b+1152)
	a = m.M
	if cK == 0 {
		goto d
	}
	goto w
az:
	r = base.I32_trunc_sat_f64_u(g6)
	goto aA
B:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eI
	Fn9162(m, b+2240, b+1136, 244760, 3454152)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aC
aj:
	t = base.I32_trunc_sat_f64_u(ha)
	goto ak
x:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e5
	Fn9162(m, b+2240, b+928, 291136, 3454512)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto am
an:
	v = base.I32_trunc_sat_f64_u(hc)
	goto ao
y:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fb
	Fn9162(m, b+2240, b+912, 291152, 3454584)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aq
ar:
	x = base.I32_trunc_sat_f64_u(he)
	goto as
z:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fh
	Fn9162(m, b+2240, b+896, 291112, 3454656)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto au
av:
	z = base.I32_trunc_sat_f64_u(hg)
	goto aw
A:
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fn
	Fn9162(m, b+2240, b+832, 244960, 3454728)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ay
f:
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bx
	by = 4634907704006017024
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = by
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	Fn9906(m, b+1888, b+592, b+576)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(bz+-1) {
		goto aD
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto b
	}
C:
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fL
	Fn10155(m, b+2432, b+544, 217632, 3454800, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fP
	Fn9881(m, b+1856, b+528, b+512)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bA+-1) {
		goto aE
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto D
	}
e:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gb
	Fn10155(m, b+2240, b+352, 293456, 3455016, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gd
	Fn9881(m, b+1824, b+336, b+320)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bE+-1) {
		goto aF
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto b
	}
E:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gh
	Fn10155(m, b+2240, b+288, 293560, 3455088, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gj
	Fn9881(m, b+1808, b+272, b+256)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bH+-1) {
		goto aG
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto b
	}
g:
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gn
	Fn10155(m, b+2240, b+80, 269568, 3455448, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gq
	Fn9881(m, b+2256, b+64, b+48)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gs
	Fn10155(m, b+2240, b+32, 268064, 3455520, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gu
	Fn9881(m, b+2240, b+16, b)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gw
	goto c
R:
	if bw == 0 {
		goto f
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	dc = Fn10003(m, b+608)
	a = m.M
	if dc != 0 {
		goto b
	}
	goto f
aD:
	if bz == 0 {
		goto C
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	de = Fn10003(m, b+560)
	a = m.M
	if de != 0 {
		goto b
	}
	goto C
D:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fV
	Fn10155(m, b+2400, b+480, 293576, 3454872, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fX
	Fn10155(m, b+2384, b+464, 264744, 3454944, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f1
	Fn9881(m, b+2368, b+448, b+432)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f4
	Fn9870(m, b+1840, b+416, b+400, b+384)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(bB+-1) {
		goto aH
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto b
	}
	goto e
aE:
	if bA == 0 {
		goto e
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fR
	dh = Fn10003(m, b+496)
	a = m.M
	if dh == 0 {
		goto e
	}
	goto D
aH:
	if bB == 0 {
		goto b
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f9
	dm = Fn10003(m, b+368)
	a = m.M
	if dm == 0 {
		goto b
	}
	goto e
aF:
	if bE == 0 {
		goto E
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gf
	dp = Fn10003(m, b+304)
	a = m.M
	if dp != 0 {
		goto b
	}
	goto E
aG:
	if bH == 0 {
		goto g
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gl
	ds = Fn10003(m, b+240)
	a = m.M
	if ds != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bD, a, bE, bF, bG, f, g, d, bH, bI, bJ, s, bK, bL, t, bM int32
	var bN, bO, u, bP, bQ, v, bR, bS, bT, w, bU, bV, bW, bX, bY, x int32
	var bZ, b0, b1, b2, b3, y, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, z, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, A, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, o, cF, cG int32
	var p, cH, cI, cJ, cK, B, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var q, cV, cW, r, cX, cY, cZ int32
	var c, c0, c1, C, c2, c3, D, c4, c5, i, c6, E, c7, c8, F, c9 int64
	var da, h, G, H, db, dc, I, dd, de, J, K, df, dg, dh, L, di int64
	var dj, N, dk, dl, dm, dn, do, dp, O, P, Q, R, dq, dr, ds, dt int64
	var j, du, dv, dw, dx, dy, dz, dA, dB, S, dC, dD, T, U, V, W int64
	var dE, dF, dG, dH, X, Y, Z, aa, dI, dJ, dK, dL, ab, ac, ad, ae int64
	var dM, dN, dO, dP, k, dQ, dR, dS, dT, dU, dV, dW, dX, af, dY, dZ int64
	var ag, ah, ai, aj, d0, d1, d2, d3, ak, al, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, am, an, ao, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, ap, aq, ar, e, as, at, au, et, eu, ev int64
	var ew, l, ex, ey, ez, eA, eB, eC, av, aw, ax, ay, az, aA, eD, eE int64
	var aB, eF, eG, aC, eH, eI, eJ, eK, aD, eL, eM, aE, aF, aG, aH, aI int64
	var aJ, eN, eO, aK, aL, aM, aN, aO, aP, eP, eQ, eR, eS, aQ, eT, eU int64
	var aR, eV, eW, aS, aT, eX, eY, eZ, e0, e1, e2, aU, aV, e3, e4, aW int64
	var e5, aX, aY, e6, e7, e8, e9, fa, fb, aZ, fc, fd, a0, fe, ff, fg int64
	var fh, fi, fj, n, fk, fl, fm, fn, fo, fp, a1, a2, a3, a4, a5, a6 int64
	var fq, fr, a7, fs, ft, a8, fu, fv, fw, fx, a9, fy, fz, ba, bb, bc int64
	var bd, be, bf, fA, fB, bg, bh, bi, bj, fC, fD, fE, fF, fG, fH, bk int64
	var fI, fJ, bl, fK, fL, bm, bn, fM, fN, fO, fP, fQ, fR, bo, bp, fS int64
	var fT, bq, fU, br, bs, fV, fW, fX, fY, fZ, f0, bt, bu, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga int64
	var gb, gc, gd, bv, bw, bx, by, ge, bz, bA, gf, gg, gh, bB, bC, gi float64
	var gj float64
	bD = m.G0
	a = bD - 4816
	m.G0 = a
	if 33030144 <= uint32(a+2704) {
		goto n
	}
	bE = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bE-(a+2704)) < 131073 {
		goto n
	}
	Fn8678(m, a+2704)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	c0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c1
	Fn10157(m, a+2688, a+1936, 139696, 4657416)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+2696))
	if f|128 != 195 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	gb = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	d = g + base.I32_trunc_sat_f64_u(gb)
	bH = *(*int32)(unsafe.Add(b, uint32(d)))
	switch bH + -6 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	}
b:
	ek = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = el
	em = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = en
	Fn10157(m, a+2656, a+96, 139696, 4658568)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if eo&4294967167 != 67 {
		goto F
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = eq
G:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4693599222379839488
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 4681425292198150144
	Fn10143(m, a+2624, 3, a+1952)
	b = m.M
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = e
	as = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = at
	au = 7
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	et = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	Fn9118(m, a+4800, a+64, a+48, a+32, a+16)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a))) = ew
	Fn10015(m, a)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.G0 = a + 4816
	return
d:
	B = *(*int32)(unsafe.Add(b, uint32(a)+2632))
	if B == 81 {
		goto H
	}
	if B != 72 {
		goto I
	}
	gh = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	cL = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(gh))+12))
	if cL == 0 {
		goto J
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a1
	Fn10157(m, a+2560, a+416, 97264, 4657776)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a3 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a5
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fr
	Fn9870(m, a+2592, a+400, a+384, a+368)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
K:
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fv
o:
	q = *(*int32)(unsafe.Add(b, uint32(a)+2616))
	if q < 6 {
		goto e
	}
	gi = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gi) == 0) != 0 {
		goto e
	}
	if q|128 == 195 {
		goto e
	}
	bm = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bn
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bn
	Fn9293(m, a+4800, a+256, a+240)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fP
L:
	bo = 4693598741343502336
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bp
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fT
	Fn9233(m, a+4800, a+224, a+208)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bq
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fU
	r = base.I32_wrap_i64(bq)
	if r < 6 {
		goto f
	}
	gj = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gj) == 0) != 0 {
		goto f
	}
	if r|128 == 195 {
		goto f
	}
	br = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = br
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bs
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bs
	Fn9293(m, a+4800, a+192, a+176)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fY
M:
	bt = 4693598810062979072
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bu
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bu
	Fn9233(m, a+4800, a+160, a+144)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = f4
	cZ = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if cZ == 0 {
		goto N
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f8
	Fn10004(m, l0, a+128, a+112)
	b = m.M
	goto c
p:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fp
	goto d
g:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = n
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = n
	Fn9106(m, a+2608, a+768, a+752, a+736)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto p
h:
	A = *(*int32)(unsafe.Add(b, uint32(a)+2632))
	if A == 81 {
		goto O
	}
	if A != 72 {
		goto P
	}
	ge = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	cv = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(ge))+12))
	if cv == 0 {
		goto Q
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = av
	Fn10157(m, a+2560, a+1232, 97264, 4658352)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ax = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = az
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eE
	Fn9870(m, a+2592, a+1216, a+1200, a+1184)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
R:
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eI
q:
	o = *(*int32)(unsafe.Add(b, uint32(a)+2616))
	if o < 6 {
		goto i
	}
	gf = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gf) == 0) != 0 {
		goto i
	}
	if o|128 == 195 {
		goto i
	}
	aS = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aT
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aT
	Fn9293(m, a+4800, a+1072, a+1056)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = e0
S:
	aU = 4687005313709113344
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aV
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e4
	Fn9233(m, a+4800, a+1040, a+1024)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aW
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = e5
	p = base.I32_wrap_i64(aW)
	if p < 6 {
		goto j
	}
	gg = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gg) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	aX = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aY
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aY
	Fn9293(m, a+4800, a+1008, a+992)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = e9
T:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aZ
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fd
	a0 = 4693598329026641920
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aZ
	Fn9233(m, a+2544, a+976, a+960)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if cJ == 0 {
		goto U
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fh
	Fn10004(m, l0, a+944, a+928)
	b = m.M
	goto c
r:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = eC
	goto h
k:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = l
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = l
	Fn9106(m, a+2608, a+1584, a+1568, a+1552)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto r
V:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ej
	goto c
s:
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4687717797243912192
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 0
	Fn10143(m, a+2624, 3, a+2000)
	b = m.M
	cp = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if cp == 0 {
		goto W
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ef
	Fn10004(m, l0, a+1760, a+1744)
	b = m.M
	goto c
X:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eb
	Fn9072(m, a+4800, a+1776)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto s
t:
	cd = *(*int32)(unsafe.Add(b, _consts[3]))
	ce = Fn10113(m, cd+7331, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(ce)
	z = base.I32_wrap_i64(h)
	if z == 81 {
		goto Y
	}
	if z != 72 {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(b, uint32(g+v)+12))
	if cf == 0 {
		goto aa
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ab
	Fn10157(m, a+2576, a+1536, 97256, 4658208)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ad
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dP
	Fn9870(m, a+2608, a+1520, a+1504, a+1488)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
ab:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dV
	goto h
u:
	b2 = *(*int32)(unsafe.Add(b, _consts[3]))
	b3 = Fn10113(m, b2+7330, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(b3)
	y = base.I32_wrap_i64(i)
	if y == 81 {
		goto ac
	}
	if y != 72 {
		goto ad
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(g+t)+12))
	if b4 == 0 {
		goto ae
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	Fn10157(m, a+2576, a+720, 97256, 4657632)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Q
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dt
	Fn9870(m, a+2608, a+704, a+688, a+672)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
af:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dz
	goto d
C:
	if f != 195 {
		goto ag
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	x = bX
ah:
	if x != 73 {
		goto b
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = L
	di = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dj
	N = 4681760093488807936
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = L
	bZ = Fn10130(m, a+1920, a+1904)
	b = m.M
	if bZ == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dl
	Fn1984(m, a+2672, l2, a+1888)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if b1 == 0 {
		goto V
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dp
	Fn10004(m, l0, a+1872, a+1856)
	b = m.M
	goto c
B:
	if f != 195 {
		goto ai
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	w = bS
aj:
	if w != 83 {
		goto b
	}
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = H
	db = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dc
	I = 4693371692192366592
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = H
	bU = Fn10130(m, a+1840, a+1824)
	b = m.M
	if bU == 0 {
		goto b
	}
	dd = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = de
	Fn10157(m, a+4800, a+1808, 594416, 4658496)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = J
	Fn1984(m, a+2656, l2, a+1792)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if df&4294967167 != 67 {
		goto X
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = dh
	goto s
E:
	if f != 195 {
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	u = bN
al:
	if u != 79 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = E
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c8
	F = 4681885987570188288
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = E
	bP = Fn10130(m, a+1728, a+1712)
	b = m.M
	if bP == 0 {
		goto b
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = da
	Fn10157(m, a+4800, a+1696, 130624, 4657920)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = h
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = G
	if h == 0 {
		goto am
	}
	gd = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	v = base.I32_trunc_sat_f64_u(gd)
	if h != 7 {
		goto t
	}
	if v != 0 {
		goto t
	}
am:
	Fn10017(m, 42, 97192)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if f != 195 {
		goto an
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	s = bI
ao:
	if s != 65 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = C
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c3
	D = 4681453329744658432
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	bK = Fn10130(m, a+912, a+896)
	b = m.M
	if bK == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c5
	Fn10157(m, a+2672, a+880, 611128, 4657488)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = i
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c6
	if i == 0 {
		goto ap
	}
	gc = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	t = base.I32_trunc_sat_f64_u(gc)
	if i != 7 {
		goto u
	}
	if t != 0 {
		goto u
	}
ap:
	Fn10017(m, 42, 97192)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bJ = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	s = bJ
	goto ao
ak:
	bO = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	u = bO
	goto al
ai:
	bT = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	w = bT
	goto aj
ag:
	bY = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	x = bY
	goto ah
ad:
	X = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = X
	Fn10157(m, a+2544, a+608, 97256, 6267120)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Z
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dL
	Fn9870(m, a+2624, a+592, a+576, a+560)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
ac:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dB
	Fn8778(m, a+2432, a+864)
	b = m.M
	S = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if 1 < uint64(S+-1) {
		goto aq
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto v
	}
	goto g
ae:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = j
	du = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = j
	Fn8733(m, a+2608, a+656, a+640, a+624)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto af
v:
	T = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = T
	Fn10157(m, a+2576, a+832, 97256, 4657704)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = V
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dH
	Fn9870(m, a+2608, a+816, a+800, a+784)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto p
aq:
	if S == 0 {
		goto g
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dD
	b8 = Fn10003(m, a+848)
	b = m.M
	if b8 == 0 {
		goto g
	}
	goto v
Z:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ak
	Fn10157(m, a+2528, a+1424, 97256, 6267264)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = d9
	Fn9870(m, a+2624, a+1408, a+1392, a+1376)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto h
Y:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dX
	Fn8778(m, a+2224, a+1680)
	b = m.M
	af = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if 1 < uint64(af+-1) {
		goto ar
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto w
	}
	goto k
aa:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = k
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = k
	Fn8733(m, a+2608, a+1472, a+1456, a+1440)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ab
w:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ag
	Fn10157(m, a+2576, a+1648, 97256, 4658280)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ai
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = d3
	Fn9870(m, a+2608, a+1632, a+1616, a+1600)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto r
ar:
	if af == 0 {
		goto k
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dZ
	cj = Fn10003(m, a+1664)
	b = m.M
	if cj == 0 {
		goto k
	}
	goto w
W:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eh
	goto c
F:
	er = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = es
	Fn9072(m, a+4800, a+80)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto G
x:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eW
	goto q
l:
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aQ
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eU
	aR = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aQ
	Fn9179(m, a+2592, a+1264, a+1248)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto x
P:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aK
	Fn10157(m, a+4800, a+1136, 97264, 6267336)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aN
	aO = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aM
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eQ
	Fn9870(m, a+4800, a+1120, a+1104, a+1088)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eS
	goto q
O:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eK
	Fn8778(m, a+2160, a+1360)
	b = m.M
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if 1 < uint64(aD+-1) {
		goto as
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto y
	}
	goto l
Q:
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aB
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eG
	aC = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aB
	Fn9192(m, a+2592, a+1168, a+1152)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto R
y:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aE
	Fn10157(m, a+2560, a+1328, 97264, 4658424)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aG = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aI
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eO
	Fn9870(m, a+2592, a+1312, a+1296, a+1280)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto x
as:
	if aD == 0 {
		goto l
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eM
	cz = Fn10003(m, a+1344)
	b = m.M
	if cz == 0 {
		goto l
	}
	goto y
i:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = e2
	goto S
j:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fb
	goto T
U:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fj
	goto c
z:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fL
	goto o
m:
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bk
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fJ
	bl = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bk
	Fn9179(m, a+2592, a+448, a+432)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto z
I:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bg
	Fn10157(m, a+2528, a+320, 97264, 6267192)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bi = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bj
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fF
	Fn9870(m, a+4800, a+304, a+288, a+272)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fH
	goto o
H:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fx
	Fn8778(m, a+2368, a+544)
	b = m.M
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if 1 < uint64(a9+-1) {
		goto at
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto A
	}
	goto m
J:
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a7
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ft
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a7
	Fn9192(m, a+2592, a+352, a+336)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto K
A:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ba
	Fn10157(m, a+2560, a+512, 97264, 4657848)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bc = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = be
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fB
	Fn9870(m, a+2592, a+496, a+480, a+464)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto z
at:
	if a9 == 0 {
		goto m
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fz
	cP = Fn10003(m, a+528)
	b = m.M
	if cP == 0 {
		goto m
	}
	goto A
e:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fR
	goto L
f:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = f0
	goto M
N:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ga
	goto c
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, c, l, B, C, e, D, f, j, E, n, o int32
	var p, F, q, g, G, h, k, H, r, s, t, I, J, K int32
	var d, u, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, v, w, i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = c + l1
	al = *(*float64)(unsafe.Add(a, uint32(l)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = al
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn10157(m, b+272, b+160, 477824, 4330320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn9881(m, b+256, b+144, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if R == 7 {
		goto e
	}
	e = 0
f:
	if e == 0 {
		f = A
		goto g
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = D
g:
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(j)>>16) != f {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + E
	o = j & 65535
	p = o << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	an = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = an
h:
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	q = 0
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X == 7 {
		goto i
	}
	g = q
j:
	if g == 0 {
		h = q
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = G
k:
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(k)>>16) != h {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + H
	s = k & 65535
	t = s << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	ap = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ap
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9876(m, b+208, b+80, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2352
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(am)
	goto f
c:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9162(m, b+192, b+112, 455032, 4330392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	g = base.I32_trunc_sat_f64_u(ao)
	goto j
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9162(m, b+192, b+96, 455032, 4330464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
m:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto n
}
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bn, b, bo, bp, bq, d, s, br, bs, Y, Z, bt, bu, A, B, l int32
	var bv, bw, aa, bx, by, ab, g, bz, bA, ac, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, ad, bM, ae, C, u, v, f, D, af, bN, bO int32
	var ag, bP, bQ, E, bR, bS, bT, ah, bU, j, bV, bW, F, ai, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aj, cc, G int32
	var H, ak, I, k, al, cd, ce, am, cf, cg, ch, ci, an, cj, ck, cl int32
	var ao, cm, cn, co int32
	var c, ap, cp, cq, cr, cs, ct, aq, ar, cu, cv, cw, as, cx, cy, cz int64
	var cA, cB, at, au, av, cC, aw, ax, cD, cE, cF, cG, cH, ay, az, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aA, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, aB, J, c5, c6, c7, c8, aC, aD, c9 int64
	var da, db, dc, dd, de, K, aE, aF, aG, df, dg, aH, aI, h, w, L int64
	var n, dh, N, aJ, di, dj, O, dk, dl, P, o, aK, aL, dm, dn, t int64
	var do, e, dp, dq, dr, ds, Q, aM, dt, du, aN, dv, dw, dx, dy, dz int64
	var aO, aP, dA, dB, dC, dD, dE, dF, aQ, dG, dH, dI, dJ, aR, aS, aT int64
	var dK, dL, aU, aV, dM, dN, aW, dO, dP, dQ, dR, dS, R, aX, aY, aZ int64
	var dT, dU, a0, a1, p, dV, dW, dX, dY, q, a2, a3, dZ, d0, d1, d2 int64
	var d3, d4, a4, S, d5, a5, d6, d7, a6, T, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei int64
	var U, ej, ek, el, a7, a8, em, en, eo, a9, ba, ep, bb, x, i, y float64
	var eq, bc, er, V, W, es, bd, be, z, r, X, bf, et, bg, bh, bi float64
	var bj, bk, eu, ev, ew, bl, bm, ex float64
	bn = m.G0
	b = bn - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bo-(b+1376)) < 131073 {
		goto s
	}
	Fn8678(m, b+1376)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bq != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	U = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = U
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = d + l2
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	ej = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
	Fn10157(m, b+1312, b+944, 592120, 5268048)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ct
	Fn9900(m, b+1360, b+928, b+912)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(Y)
	Z = d + Y
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+1120)))
	ek = *(*float64)(unsafe.Add(a, uint32(Z)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cu
	Fn10157(m, b+1296, b+896, 487464, 5268120)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cw
	el = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(el) != 0 {
		goto y
	}
	a7 = float64(0)
z:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1368)))
	if as == 0 {
		goto A
	}
	a8 = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a8
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cx&4294967167 != 67 {
		goto C
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = cz
D:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 4694198387497500672
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4681425292198150144
	A = 3
	Fn10143(m, b+3424, A, b+1152)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	em = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	B = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+1232, A)
	a = m.M
	en = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	l = d + base.I32_trunc_sat_f64_u(en)
	bv = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bv)
	bw = 1799
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = aw
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(A)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if aa != 0 {
		goto E
	}
	bx = Fn10115(m, 692872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bx)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ax
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cF
	Fn9394(m, b+3424, b+864, 2454936, b+848)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
F:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cH
	Fn10112(m, B, 0, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+B))) = 1
	ab = 4
	Fn9120(m, b+1216, ab)
	a = m.M
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	g = d + base.I32_trunc_sat_f64_u(eo)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cC)
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bz)
	bA = 1864
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(bA)
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ay
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = em
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ay
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if ac != 0 {
		goto G
	}
	bB = Fn10115(m, 692912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(bB)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cK
	Fn9394(m, b+3424, b+816, 2455008, b+800)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
H:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cS
	Fn9876(m, b+3424, b+784, b+768, b+752, b+736)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cU
	Fn10157(m, b+1344, b+720, 457640, 5268192)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(aA+-1) {
		goto I
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto t
	}
u:
	if as == 0 {
		goto J
	}
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	Fn9166(m, b+3424, b+640, 457640, b+624, 5268336, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c8
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aC
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = da
	Fn9166(m, b+3424, b+608, 692960, b+592, 5268408, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = de
	Fn10157(m, b+3424, b+576, 319032, 5268480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aE
	aG = K & 4294967295
	if aG == 72 {
		goto K
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dg
	Fn9115(m, b+3424, b+560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	Fn10116(m, b+544)
	a = m.M
K:
	ad = 0
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ae = base.I32_trunc_sat_f64_u(ep)
	C = d + ae
	bb = float64(0)
	h = J
	u = ad
	v = ad
	w = 0
	x = bb
	i = bb
g:
	f = u
	D = v
	L = w
	y = x
v:
	if aG != 72 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if af <= f {
		goto h
	}
	if uint32(af) <= uint32(f) {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bN) <= uint32(f) {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bO+f<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto M
	}
	O = 1
	V = base.F64_reinterpret_i64(n)
w:
	t = O
	j = f + 1
	z = V
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = t
	do = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	if D&1 != 0 {
		r = y
		goto N
	}
	bV = Fn10113(m, bM+8052, l2)
	a = m.M
	r = base.F64_convert_i32_u(bV)
N:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3954(m, b+3424, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	X = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = i
	if 1 < uint64(h+-1) {
		goto O
	}
	F = 1
	aM = 6
	bf = float64(0)
	if base.F64_gt(i, bf)|base.F64_lt(i, bf) != F {
		h = Q
		u = j
		v = F
		w = aM
		x = r
		i = X
		goto g
	}
	f = j
	D = F
	L = aM
	y = r
	goto v
a:
	return
y:
	a7 = float64(1)
	goto z
A:
	a8 = a7
	goto B
C:
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
	Fn9072(m, b+3424, b+880)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aa)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ac)
	goto H
e:
	m.G0 = b + 3440
	return
t:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cY
	Fn10157(m, b+1328, b+688, 692960, 5268264)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH == 0 {
		goto P
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c2
	Fn10004(m, l0, b+672, b+656)
	a = m.M
	goto e
I:
	if aA == 0 {
		goto u
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cW
	bF = Fn10003(m, b+704)
	a = m.M
	if bF == 0 {
		goto u
	}
	goto t
P:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	goto e
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = L
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if dv != 0 {
		goto Q
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(et) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dx
	Fn9116(m, b+3424, b+496)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
R:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn10157(m, b+3424, b+480, 692976, 5268552)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	b1 = Fn10129(m, b+464, 692992, 8)
	a = m.M
	if b1 != 0 {
		goto b
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dB
	Fn10157(m, b+1328, b+448, 692976, 5268624)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dD
	b3 = Fn10129(m, b+432, 133264, 11)
	a = m.M
	if b3 == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h
	if 1 < uint64(h+-1) {
		goto S
	}
	bg = float64(0)
	if base.F64_gt(i, bg)|base.F64_lt(i, bg) != 1 {
		goto j
	}
b:
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aU
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn9166(m, b+3424, b+336, 692960, b+320, 5268768, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = U
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(s)+48)))
	eu = *(*float64)(unsafe.Add(a, uint32(s)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dQ
	Fn9887(m, b+3424, b+304, b+288)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dS
	Fn10157(m, b+3424, b+272, 455248, 5268840)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aX
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aX
	aj = 0
	aZ = R & 4294967295
	if aZ == 72 {
		G = aj
		goto T
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dU
	Fn9115(m, b+3424, b+256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn10116(m, b+240)
	a = m.M
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	G = base.I32_trunc_sat_f64_u(ev)
T:
	H = d + G
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ak = base.I32_trunc_sat_f64_u(ew)
	I = d + ak
	k = aj
U:
	if aZ != 72 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if al <= k {
		goto k
	}
	if uint32(al) <= uint32(k) {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cd) <= uint32(k) {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(I)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ce+k<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = p
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d5
	if base.I32_wrap_i64(S) != 0 {
		a6 = S
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ak)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d6
	Fn9424(m, b+1264, b+176, k)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	a6 = d7
X:
	T = a6
	ao = k + 1
Y:
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	Fn3955(m, b+3424, l2, b+160)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	k = ao
	goto U
J:
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dl
	Fn9207(m, b+3424, b+528)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	W = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	es = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	E = d + base.I32_trunc_sat_f64_u(es)
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bR) < 3 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bS) <= 2 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bT)+16))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
o:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aL+-1) {
		goto aa
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		t = P
		j = f
		z = W
		goto i
	}
	goto h
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(ae)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	di = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	Fn9424(m, b+3424, b+96, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	er = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	O = dj
	V = er
	goto w
M:
	if n&4398046511104 == 0 {
		goto ab
	}
	ag = b + 3424
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	N = dh
	bc = eq
ac:
	if base.I32_wrap_i64(N) != 0 {
		O = N
		V = bc
		goto w
	}
	goto d
ab:
	N = int64(uint64(n)>>43) & 255
	bc = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto ac
n:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aK
	goto o
Z:
	if o&4398046511104 != 0 {
		ah = b + 1056
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
aa:
	if aL == 0 {
		t = P
		j = f
		z = W
		goto i
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dn
	bU = Fn10003(m, b+512)
	a = m.M
	if bU != 0 {
		goto h
	}
	t = P
	j = f
	z = W
	goto i
O:
	if h == 0 {
		h = Q
		u = j
		v = 1
		w = 6
		x = r
		i = X
		goto g
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	aN = 6
	ai = 1
	bX = Fn10003(m, b)
	a = m.M
	if bX == 0 {
		h = Q
		u = j
		v = ai
		w = aN
		x = r
		i = X
		goto g
	}
	f = j
	D = ai
	L = aN
	y = r
	goto v
c:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ea
	Fn10157(m, b+3424, b+144, 692960, 5269272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ec
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co == 0 {
		goto ad
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eg
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto e
f:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dJ
	Fn10157(m, b+3424, b+384, 692976, 5268696)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	b7 = Fn10129(m, b+368, 693008, 10)
	a = m.M
	if b7 == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aT+-1) {
		goto ae
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l6)))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto b
	}
	goto c
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aQ+-1) {
		goto af
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l6)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto f
	}
	goto b
S:
	if h == 0 {
		goto j
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dF
	b4 = Fn10003(m, b+416)
	a = m.M
	if b4 != 0 {
		goto b
	}
	goto j
af:
	if aQ == 0 {
		goto f
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	b5 = Fn10003(m, b+400)
	a = m.M
	if b5 != 0 {
		goto b
	}
	goto f
ae:
	if aT == 0 {
		goto c
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dL
	b8 = Fn10003(m, b+352)
	a = m.M
	if b8 == 0 {
		goto c
	}
	goto b
l:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = a4
	goto m
k:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if d2 != 0 {
		goto ag
	}
	if G == 0 {
		goto c
	}
ag:
	Fn10117(m)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d4
	Fn9116(m, b+3424, b+192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
V:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dW
	Fn9207(m, b+3424, b+224)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dY
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cg) < 3 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ch) <= 2 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+ci)+16))
	if q == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(q) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
q:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(a3+-1) {
		goto ai
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto r
	}
	goto k
W:
	if p&4398046511104 != 0 {
		am = b + 3424
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
p:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a2
	goto q
ah:
	if q&4398046511104 != 0 {
		an = b + 960
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto q
r:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	T = d1
	ao = k
	goto Y
ai:
	if a3 == 0 {
		goto r
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d0
	cj = Fn10003(m, b+208)
	a = m.M
	if cj != 0 {
		goto k
	}
	goto r
ad:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	goto e
}
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, c, o, ar, as, A, B, at, p, C, f, au, av int32
	var D, aw, ax, E, g, F, ay, az, aA, aB, aC, aD, aE, G, aF, q int32
	var r, aG, aH, H, s, d, I, J, aI, aJ, K, aK, aL, aM, aN, aO int32
	var L, aP, k, aQ, aR, aS, aT int32
	var l, N, aU, aV, aW, aX, aY, O, aZ, a0, a1, P, Q, R, a2, a3 int64
	var a4, a5, a6, S, T, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, t, bk, bl, U, V, bm, bn, bo, bp, W, X, Y, bq, br int64
	var Z, aa, h, bs, u, ab, bt, bu, v, bv, bw, w, i, ac, ad, bx int64
	var by, j, bz, e, ae, af, bA, bB, bC, bD, bE, bF, bG, ag int64
	var bH, bI, bJ, ah, ai, bK, bL, x, aj, ak, bM, bN, al, bO, y, z float64
	var am, an, n float64
	_ = aQ
	ao = m.G0
	b = ao - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+736)) < 131073 {
		goto i
	}
	Fn8678(m, b+736)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	o = c + l1
	bH = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	N = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	Fn10157(m, b+688, b+448, 455248, 5268912)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	Fn9900(m, b+720, b+432, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = c + A
	O = int64(*(*uint8)(unsafe.Add(a, uint32(B)+1120)))
	bI = *(*float64)(unsafe.Add(a, uint32(B)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	Fn10157(m, b+672, b+400, 487464, 5268984)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 2
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bJ) != 0 {
		goto k
	}
	ah = float64(0)
l:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	if P == 0 {
		goto m
	}
	ai = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ai
	p = Fn10106(m, 0, 2)
	a = m.M
	C = 3
	Fn9120(m, b+624, C)
	a = m.M
	bK = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = c + base.I32_trunc_sat_f64_u(bK)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(au)
	av = 1799
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if D != 0 {
		goto o
	}
	aw = Fn10115(m, 693064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aw)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	Fn9394(m, b+2784, b+384, 2455080, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	Fn10112(m, p, 0, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+p))) = 1
	E = 4
	Fn9120(m, b+608, E)
	a = m.M
	bL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	g = c + base.I32_trunc_sat_f64_u(bL)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694200242923372544
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = S
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if F != 0 {
		goto q
	}
	ay = Fn10115(m, 693104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ay)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	Fn9394(m, b+2784, b+336, 2455152, b+320)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	Fn9876(m, b+2784, b+304, b+288, b+272, b+256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn10157(m, b+2784, b+240, 457640, 5269056)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = x
	if 1 < uint64(t+-1) {
		goto s
	}
	aj = float64(0)
	if base.F64_gt(x, aj)|base.F64_lt(x, aj) != 1 {
		goto c
	}
d:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2800
	return
a:
	return
k:
	ah = float64(1)
	goto l
m:
	ai = ah
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(F)
	goto r
c:
	if P == 0 {
		goto t
	}
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9166(m, b+2784, b+208, 457640, b+192, 5269128, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	Fn10157(m, b+2784, b+176, 319032, 5269200)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ak
	G = 0
	Y = X & 4294967295
	if Y == 72 {
		q = G
		goto u
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	Fn9115(m, b+2784, b+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn10116(m, b+144)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	q = base.I32_trunc_sat_f64_u(bM)
u:
	r = c + q
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_trunc_sat_f64_u(ak)
	s = c + H
	d = G
	I = aG
v:
	if Y != 72 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J <= d {
		goto e
	}
	if uint32(J) <= uint32(d) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aI) <= uint32(d) {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+aJ+d<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	v = 1
	y = base.F64_reinterpret_i64(h)
j:
	k = d + 1
	j = v
	n = y
f:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	if I&1 != 0 {
		goto y
	}
	aQ = Fn10113(m, aH+8052, l1)
	a = m.M
y:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ae
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn3954(m, b+2784, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = k
	I = 1
	goto v
s:
	if t == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	aC = Fn10003(m, b+224)
	a = m.M
	if aC != 0 {
		goto d
	}
	goto c
e:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bE != 0 {
		goto z
	}
	if q == 0 {
		goto d
	}
z:
	Fn10117(m)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9116(m, b+2784, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	Fn9207(m, b+2784, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	z = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aM) < 3 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aN) <= 2 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+aO)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ad+-1) {
		goto B
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+512))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		k = d
		j = w
		n = z
		goto f
	}
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(H)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	Fn9424(m, b+2784, b+80, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	v = bu
	y = bO
	goto j
x:
	if h&4398046511104 == 0 {
		goto C
	}
	K = b + 2784
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	u = bs
	al = bN
D:
	if base.I32_wrap_i64(u) != 0 {
		v = u
		y = al
		goto j
	}
	goto b
C:
	u = int64(uint64(h)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto D
g:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	goto h
A:
	if i&4398046511104 != 0 {
		L = b + 512
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
B:
	if ad == 0 {
		k = d
		j = w
		n = z
		goto f
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	aP = Fn10003(m, b+112)
	a = m.M
	if aP != 0 {
		goto e
	}
	k = d
	j = w
	n = z
	goto f
}
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, d, e, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, I, bl, bm, J, bn, bo, bp, bq, K, i, br int32
	var j, A, bs, L, N, O, bt, bu, bv, bw, P, k, bx, l, B, by int32
	var Q, R, S, bz, bA, bB, bC, T, bD, n, bE, U, bF, bG, bH, V int32
	var g, W, bI, bJ, bK, bL, bM, bN, o, p, X, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, Y, bZ, b0, Z, b1, C, b2, aa, b3, b4 int32
	var ab, b5, ac, q, b6, r, D, b7, ad, ae, af, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, s, cl, ag, cm, cn, co, cp int32
	var c, ah, ai, aj, cq, cr, cs, ct, cu, cv, cw, cx, ak, al, am, t int64
	var cy, cz, cA, cB, an, ao, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var ap, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aq, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, ar, db, dc, as, at int64
	var dd, de, au, av, aw, u, ax, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, ay, az, dx, dy, aA, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, aB, aC, dK, dL, aD, aE, dM int64
	var dN, dO, dP, dQ, dR, h, aF, dS, dT, dU, dV, v, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, aG, d5, d6, d7, w, d8, d9, ea, eb, ec, ed int64
	var ee, ef, aH, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var aI, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aJ, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aK, e7, e8, aL, aM, e9 int64
	var fa, aN, fb, fc, E, fd, fe, ff, fg, fh, F, aO, fi, fj, fk, fl int64
	var x, aP, aQ, fm, fn, fo, fp, aR, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, G, H, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var aS, aT, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aU, aV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, aW, aX, ga, gb int64
	var gc, gd, ge, gf, gg, gh, aY, aZ, gi, gj, gk, gl, gm, gn, y, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, a0, gy, gz, gA, z, gB, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var f, gR, gS, gT, gU, a1, a2, gV, gW, gX, gY, gZ, g0, g1, g2, g3 float64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg float64
	a3 = m.G0
	b = a3 - 4736
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+2672)) < 131073 {
		goto d
	}
	Fn8678(m, b+2672)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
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
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ah
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	gR = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gR
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ah
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	gS = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ai
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cr
	Fn9876(m, b+2576, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cx
	Fn9900(m, b+2656, b+1952, b+1936)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	al = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = al
	gT = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gT
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	am = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = am
	gU = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gU
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = al
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = t
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = am
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cB
	Fn9876(m, b+4720, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = an
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cD
	Fn9900(m, b+2560, b+1856, b+1840)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cF
	Fn10157(m, b+2640, b+1824, 726584, 5911728)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cH
	Fn10157(m, b+2624, b+1808, 183536, 5911800)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cL
	Fn9886(m, b+2272, b+1792, b+1776)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(ap+-1) {
		goto o
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto e
	}
f:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cX
	Fn10157(m, b+4720, b+1680, 622760, 5912016)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aq
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cY
	switch base.I32_wrap_i64(aq) + -11 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c8
	Fn10157(m, b+4720, b+1632, 293344, 5912088)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = da
g:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ar
	db = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dc
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ar
	I = Fn10151(m, b+1616, b+1600)
	a = m.M
	if I != 2 {
		J = I
		goto r
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = at
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = de
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = at
	bl = Fn9093(m, b+1584, b+1568)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	J = bl
r:
	if J == 0 {
		goto s
	}
	av = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	gV = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gV
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aw
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = u
	gW = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = gW
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aw
	df = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = u
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dg
	Fn9876(m, b+2528, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dk
	Fn10157(m, b+2512, b+1488, 183536, 5912160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = do
	Fn9887(m, b+4720, b+1472, b+1456)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dq
	Fn10157(m, b+2608, b+1440, 183536, 5912232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
b:
	m.G0 = b + 4736
	return
a:
	return
e:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cP
	Fn10157(m, b+2608, b+1744, 726584, 5911872)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cR
	Fn10157(m, b+2592, b+1728, 183536, 5911944)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cV
	Fn9900(m, l0, b+1712, b+1696)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
o:
	if ap == 0 {
		goto f
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cN
	bd = Fn10003(m, b+1760)
	a = m.M
	if bd == 0 {
		goto f
	}
	goto e
p:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c4
	Fn8796(m, b+4720, b+1664)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c6
	goto g
q:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c0
	Fn8760(m, b+4720, b+1648)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c2
	goto g
s:
	K = 0
	gX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto t
	}
	i = K
u:
	if i == 0 {
		j = K
		goto v
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = br
v:
	if j == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(A)>>16) != j {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	L = d + bs
	N = A & 65535
	O = N << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	gY = *(*float64)(unsafe.Add(a, uint32(L+O+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gY
w:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ay
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dy
	Fn9900(m, b+2208, b+1408, b+1392)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 0
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aA
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if dz != aA {
		goto x
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_gt(gZ, float64(0)) != 0 {
		goto i
	}
y:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eT
	Fn10157(m, b+4720, b+1344, 622760, 5912808)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aJ
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eU
	switch base.I32_wrap_i64(aJ) + -11 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e4
	Fn10157(m, b+4720, b+1296, 293344, 5912880)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e6
j:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aK
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e8
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aK
	Y = Fn10151(m, b+1280, b+1264)
	a = m.M
	if Y != 2 {
		Z = Y
		goto B
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aM
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fa
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aM
	bZ = Fn9093(m, b+1248, b+1232)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Z = bZ
B:
	if Z == 0 {
		goto C
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fc
	Fn10157(m, b+2608, b+1216, 622760, 5912952)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = E
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	C = base.I32_wrap_i64(fd)
	if uint32(C+-80) < 12 {
		x = E
		goto c
	}
	if C == 72 {
		x = 0
		goto c
	}
	if C == 195 {
		x = 0
		goto c
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ff
	Fn9115(m, b+2592, b+1200)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fh
	Fn10116(m, b+1184)
	a = m.M
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aa = base.I32_trunc_sat_f64_u(ha)
	F = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	aO = F & 4294967295
	if aO != 0 {
		goto D
	}
	if aa == 0 {
		x = F
		goto c
	}
D:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fj
	Fn9207(m, b+4720, b+1168)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fl
	ab = base.B2i32(aO == 0) | base.B2i32(aa != 0)
	aR = F
E:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fr
	if aR != 0 {
		goto F
	}
	if ab == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ft
	Fn9116(m, b+4720, b+1120)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
G:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fv
	ac = 0
	hb = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fw == 7 {
		goto H
	}
	q = ac
I:
	if q == 0 {
		r = ac
		goto J
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = b6
J:
	if r == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[40])))
	if int32(uint32(D)>>16) != r {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ad = d + b7
	ae = D & 65535
	af = ae << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fx
	hc = *(*float64)(unsafe.Add(a, uint32(ad+af+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hc
K:
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fF
	Fn9876(m, b+2352, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fH
	Fn10157(m, b+4720, b+1024, 726584, 5913096)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fL
	Fn10157(m, b+4720, b+1008, 183536, 5913168)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aT
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fP
	Fn9901(m, b+4720, b+992, b+976, b+960)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fR
	goto b
t:
	i = base.I32_trunc_sat_f64_u(gX)
	goto u
h:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dw
	Fn9162(m, b+4720, b+1424, 635352, 5912304)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto w
i:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dF
	P = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto L
	}
	k = P
M:
	if k == 0 {
		l = P
		goto N
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = bx
N:
	if l == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[41])))
	if int32(uint32(B)>>16) != l {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	Q = d + by
	R = B & 65535
	S = R << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dH
	g1 = *(*float64)(unsafe.Add(a, uint32(Q+S+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = g1
O:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aB
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	Fn10157(m, b+4720, b+512, 183536, 5912448)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aE
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	Fn9870(m, b+2496, b+496, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dR
	Fn10157(m, b+4720, b+448, 871496, 5912520)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aF
	if h == 0 {
		goto m
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	T = base.I32_trunc_sat_f64_u(g2)
	if h != 7 {
		goto P
	}
	if T == 0 {
		goto m
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = f
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	g3 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	g4 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = g3
	Fn9120(m, b+2480, 2)
	a = m.M
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d1
	Fn9876(m, b+2464, b+432, b+416, b+400, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d3
	Fn9120(m, b+2432, 2)
	a = m.M
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	n = d + base.I32_trunc_sat_f64_u(g5)
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = g6
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(d4)
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bE)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if U != 0 {
		goto Q
	}
	bF = Fn10115(m, 871520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(bF)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d7
	Fn9394(m, b+4720, b+368, 2584032, b+352)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
R:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = w
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ed
	Fn9876(m, b+2416, b+336, b+320, b+304, b+288)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	V = 2
	Fn9120(m, b+2400, V)
	a = m.M
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	g = d + base.I32_trunc_sat_f64_u(g7)
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = g8
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ee)
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = g9
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ef)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if W != 0 {
		goto S
	}
	bI = Fn10115(m, 871576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(bI)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ei
	Fn9394(m, b+4720, b+272, 2584104, b+256)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
T:
	if base.I32_wrap_i64(h) != 72 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+T)+12))
	if bK == 0 {
		goto V
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	Fn10157(m, b+2384, b+176, 111680, 5912592)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	Fn9870(m, b+4720, b+160, b+144, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
n:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	Fn10157(m, b+4720, b+64, 726584, 5912664)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	Fn10157(m, b+2608, b+48, 183536, 5912736)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	Fn9901(m, b+4720, b+32, b+16, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto b
x:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dD
	bv = Fn10149(m, b+1376, b+1360)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 1 {
		goto y
	}
	goto i
L:
	k = base.I32_trunc_sat_f64_u(g0)
	goto M
l:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	Fn9162(m, b+4720, b+528, 871136, 5912376)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto O
m:
	Fn10017(m, 42, 97192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(U)
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(W)
	goto T
U:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ex
	Fn10157(m, b+2320, b+240, 111680, 6316656)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	Fn9870(m, b+4720, b+224, b+208, b+192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto n
V:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	o = Fn10049(m, bN, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	er = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = es
	Fn10109(m, o, X, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(o)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	et = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	Fn9301(m, b+4720, b+96, b+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto n
z:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e0
	Fn8796(m, b+4720, b+1328)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e2
	goto j
A:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eW
	Fn8760(m, b+4720, b+1312)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eY
	goto j
C:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fV
	Fn10155(m, b+4720, b+944, 871136, 5913240, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aU
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fX
	Fn10157(m, b+2592, b+928, 183536, 5913312)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f0
	Fn9870(m, b+2336, b+912, b+896, b+880)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	Fn10157(m, b+4720, b+864, 726584, 5913384)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f9
	Fn10157(m, b+4720, b+848, 183536, 5913456)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aX
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aW
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gd
	Fn9901(m, b+4720, b+832, b+816, b+800)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gh
	Fn10155(m, b+4720, b+784, 871608, 5913528, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aZ
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aY
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gl
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	hd = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gm
	he = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gn
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = he
	Fn9120(m, b+2464, 2)
	a = m.M
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gu
	Fn9876(m, b+2448, b+768, b+752, b+736, b+720)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gw
	Fn9120(m, b+2416, 2)
	a = m.M
	hf = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	s = d + base.I32_trunc_sat_f64_u(hf)
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = hg
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gx)
	cl = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(cl)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if ag != 0 {
		goto W
	}
	cm = Fn10115(m, 871624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(cm)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gA
	Fn9394(m, b+4720, b+704, 2584176, b+688)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
X:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = z
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gG
	Fn9876(m, b+2400, b+672, b+656, b+640, b+624)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gJ
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gQ
	Fn9933(m, l0, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
c:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aQ
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	Fn9878(m, b+4720, b+1152, b+1136)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fp
	ab = 0
	aR = x
	goto E
H:
	q = base.I32_trunc_sat_f64_u(hb)
	goto I
k:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fz
	Fn9162(m, b+4720, b+1104, 871456, 5913024)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto K
W:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ag)
	goto X
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bu, b, bv, bw, ae, d, f, af, bx, by, v, bz, bA, bB, bC, bD int32
	var ag, g, ah, K, bE, bF, bG, ai, bH, bI, bJ, aj, bK, bL, bM, ak int32
	var bN, al, h, am, L, bO, bP, bQ, an, bR, bS, bT, bU, bV, bW, bX int32
	var x, bY, ao, i, ap, N, bZ, b0, b1, aq, b2, b3, b4, b5, b6, b7 int32
	var ar, j, as, O, b8, b9, ca, at, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, y, au, av, k, ck, cl, cm, cn, co, aw, l, cp, cq, cr, ax int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, ay, n, cB, cC, cD, az, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, H, cP, aA, cQ, cR int32
	var c, aB, I, aC, cS, cT, cU, cV, cW, cX, o, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, aD, p, da, db, dc, dd, P, Q, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, aE, aF, aG, aH, do, aI, dp int64
	var dq, dr, w, ds, dt, J, du, dv, dw, dx, dy, dz, q, dA, dB, dC int64
	var dD, dE, dF, R, dG, dH, dI, dJ, dK, dL, aJ, aK, dM, aL, dN, dO int64
	var dP, e, dQ, dR, S, dS, dT, aM, dU, aN, aO, aP, dV, dW, dX, dY int64
	var dZ, d0, T, r, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, aQ, aR, el, aS, em, en, eo, ep int64
	var eq, er, es, aT, et, eu, s, ev, U, aU, ew, ex, V, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, aV, eS, eT, eU, eV, aW, eW, aX, aY, aZ, eX, eY, eZ, e0, a0 int64
	var a1, a2, e1, z, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var W, t, fe, X, a3, ff, fg, Y, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, A, fz, fA, a4, fB, fC int64
	var fD, fE, a5, fF, a6, a7, a8, fG, fH, fI, fJ, fK, fL, fM, fN, a9 int64
	var u, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, ba, bb, f6, bc, f7, f8, f9, ga, gb, gc, gd, bd, ge int64
	var gf, gg, gh, gi, gj, gk, be, gl, gm, gn, gp, gq, gr, Z, gs, bf int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bg int64
	var gI, gJ, bh, gK, gL, gM, gN, gO, gP, gQ, gR, aa, gS, gT, gU, gV int64
	var bi, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, B, g5, C, g6, D, g7, g8, bj, bk, E, g9, ha float64
	var bl, hb, ab, bm, bn, hc, hd, bo, he, hf, F, hg, bp, hh, ac, bq float64
	var br, hi, G, bs, bt, hj, hk, hl, hm, ad, hn float64
	_, _, _ = bz, bY, ck
	bu = m.G0
	b = bu - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bv-(b+1856)) < 131073 {
		goto C
	}
	Fn8678(m, b+1856)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
C:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	ae = 4
	Fn9120(m, b+1776, ae)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	f = d + base.I32_trunc_sat_f64_u(g1)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16843009
	I = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = I
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if af != 0 {
		goto ab
	}
	bx = Fn10115(m, 468872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(bx)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aC
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cU
	Fn9394(m, b+3904, b+1440, 2288040, b+1424)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
ac:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = cX
b:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cZ
	v = base.I32_wrap_i64(o)
	bz = base.B2i32(v != 72)
	if v != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	g2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(g2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(bA)
ae:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if c2 != 1 {
		goto D
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if c3 != 1 {
		goto D
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_lt(g3, g4) != 0 {
		goto E
	}
af:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if aa&-129 != 67 {
		goto ag
	}
	H = -32
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	if cP != base.I32_trunc_sat_f64_u(ad) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47]))) = 0
ai:
	aA = H + 4
	if aA != 0 {
		H = aA
		goto ah
	}
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aa
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gV
	Fn9877(m, b+3904, b+1360, b+1344)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bi
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gW
	if aa != 1 {
		goto F
	}
	if bi != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ad, hn)
G:
	m.G0 = b + 3920
	return
a:
	return
ab:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(af)
	goto ac
ad:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c1
	Fn9872(m, b+1760, b+1408)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ae
E:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c9
	if v != 72 {
		goto aj
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if aD != 1 {
		Q = aD
		goto j
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto H
	}
	g = base.I32_trunc_sat_f64_u(B)
ak:
	if 2147483646 < uint32(g) {
		goto I
	}
	if base.F64_ne(B, base.F64_convert_i32_u(g)) != 0 {
		goto I
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = base.I32_trunc_sat_f64_u(g5)
	K = d + ah
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bE) <= uint32(g) {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bF) <= uint32(g) {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+bG+g<<3)))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = p
l:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	do = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = do
	if base.I32_wrap_i64(aH) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ah)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aI
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dp
	Fn9424(m, b+1712, b+1184, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
am:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dr
	w = 1
J:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dt
	bM = Fn10129(m, b+1168, 127440, 1)
	a = m.M
	if bM != 0 {
		S = w
		goto an
	}
	if v == 72 {
		goto ao
	}
	ak = base.B2i32(v&-129 == 67)
	J = w
ap:
	if ak == 0 {
		R = J
		goto m
	}
	if J != 1 {
		R = J
		goto m
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dx
	Fn9060(m, b+3904, b+1152, b+1136)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dz
	e = 1
n:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dR
	bU = Fn10129(m, b+1040, 127432, 1)
	a = m.M
	if bU == 0 {
		goto aq
	}
	S = e
an:
	if base.I32_wrap_i64(S) == 1 {
		aN = S
		goto ar
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dT
	Fn9067(m, b+3904, b+1024)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aM
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dU
	aN = aM & 4294967295
ar:
	if base.I32_wrap_i64(aN) != 4 {
		goto K
	}
	aO = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aP
	Fn9085(m, b+1616, b+1008)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dY
	Fn9070(m, b+3904, 0, b+992, b+976)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d0
as:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ek
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = base.I32_wrap_i64(z)
	au = y & -129
	hd = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = base.I32_trunc_sat_f64_u(hd)
	k = d + av
	bo = base.F64_convert_i32_u(av)
at:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e3
	ck = base.B2i32(y != 72)
	if y != 72 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(cl)
av:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if e8 != 1 {
		goto L
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if e9 != 1 {
		goto L
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_lt(he, hf) != 0 {
		goto M
	}
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if y != 72 {
		goto aw
	}
	if a9 != 1 {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto N
	}
	n = base.I32_trunc_sat_f64_u(G)
ax:
	if 2147483646 < uint32(n) {
		goto O
	}
	if base.F64_ne(G, base.F64_convert_i32_u(n)) != 0 {
		goto O
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(cB) <= uint32(n) {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(cC) <= uint32(n) {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+cD+n<<3)))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = u
q:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bb
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f6
	if base.I32_wrap_i64(bb) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bo
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f7
	Fn9424(m, b+3904, b+320, n)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f9
az:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gb
r:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gd
	Fn8033(m, b+3904, b, b+304)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(bd+-1) {
		goto aA
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) != 1 {
		o = z
		goto b
	}
aB:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gj
	Fn8042(m, b+1680, b, b+272, b+256)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gk
	be = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = be
	if be != 1 {
		goto aC
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_eq(hj, float64(-1)) != 0 {
		goto P
	}
aC:
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gr
	Fn9874(m, b+3904, b+240, b+224, b+208)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Z
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gs
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if bf&4294967167 != 67 {
		goto aD
	}
	if Z&4294967167 != 67 {
		goto s
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gw
	Fn10122(m, b+3904, b+160, b+144)
	a = m.M
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gy
Q:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if gH != 1 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_add(hm, float64(1))
P:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	Fn8041(m, b+3904, l1, b+96, b+80, b+64)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gR
	o = z
	goto b
D:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c7
	bC = Fn10149(m, b+1392, b+1376)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto af
	}
	goto E
e:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = es
	Fn8029(m, b+3904, b, b+848)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(aT+-1) {
		goto aF
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto t
	}
	goto c
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aR
	el = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = el
	if base.I32_wrap_i64(aR) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ap)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	em = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	Fn9424(m, b+3904, b+864, i)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eo
aG:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eq
	goto e
u:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aQ
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(g8, float64(1))
	goto as
aq:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(T)
	bY = base.B2i32(x != 72)
	if x != 72 {
		goto aH
	}
	if e != 1 {
		goto v
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto R
	}
	i = base.I32_trunc_sat_f64_u(D)
aI:
	if 2147483646 < uint32(i) {
		goto S
	}
	if base.F64_ne(D, base.F64_convert_i32_u(i)) != 0 {
		goto S
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = base.I32_trunc_sat_f64_u(g7)
	N = d + ap
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bZ) <= uint32(i) {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(b0) <= uint32(i) {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+b1+i<<3)))
	if r == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(r) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = r
	goto f
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aK
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dM
	if base.I32_wrap_i64(aK) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(am)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dN
	Fn9424(m, b+1696, b+1056, h)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
aK:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dP
	e = 1
	goto n
w:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aJ
	goto g
m:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dJ
	Fn9878(m, b+3904, b+1120, b+1104)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dL
	e = R
	goto n
ao:
	if w != 1 {
		R = w
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto T
	}
	h = base.I32_trunc_sat_f64_u(C)
aL:
	if 2147483646 < uint32(h) {
		goto U
	}
	if base.F64_ne(C, base.F64_convert_i32_u(h)) != 0 {
		goto U
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = base.I32_trunc_sat_f64_u(g6)
	L = d + am
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bO) <= uint32(h) {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(bP) <= uint32(h) {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+bQ+h<<3)))
	if q == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(q) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = q
	goto g
k:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aG
	goto l
aN:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dn
	Fn9060(m, b+3904, b+1296, b+1280)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aE
	aj = 1
	bK = Fn10129(m, b+1264, 127440, aj)
	a = m.M
	if bK != 0 {
		goto K
	}
	ak = aj
	J = 1
	goto ap
j:
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dh
	Fn9878(m, b+3904, b+1248, b+1232)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dj
	w = Q
	goto J
aj:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if v&-129 != 67 {
		Q = P
		goto j
	}
	if P == 1 {
		goto aN
	}
	Q = P
	goto j
H:
	if base.F64_gt(B, float64(0)) != 0 {
		goto aO
	}
	ag = 0
aP:
	g = ag
	goto ak
aO:
	ag = -1
	goto aP
I:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dd
	Fn9878(m, b+1728, b+1216, b+1200)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	w = 1
	goto J
al:
	if p&4398046511104 != 0 {
		ai = b + 3904
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
T:
	if base.F64_gt(C, float64(0)) != 0 {
		goto aQ
	}
	al = 0
aR:
	h = al
	goto aL
aQ:
	al = -1
	goto aR
U:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dD
	Fn9878(m, b+3904, b+1088, b+1072)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dF
	e = 1
	goto n
aM:
	if q&4398046511104 != 0 {
		an = b + 3904
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
v:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eg
	Fn9878(m, b+3904, b+928, b+912)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ei
	goto e
aH:
	if x&-129 != 67 {
		goto v
	}
	if e != 1 {
		goto v
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ea
	Fn9060(m, b+3904, b+960, b+944)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ec
	goto e
R:
	if base.F64_gt(D, float64(0)) != 0 {
		goto aS
	}
	ao = 0
aT:
	i = ao
	goto aI
aS:
	ao = -1
	goto aT
S:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d4
	Fn9878(m, b+3904, b+896, b+880)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d6
	goto e
aJ:
	if r&4398046511104 != 0 {
		aq = b + 3904
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto f
t:
	if x != 72 {
		goto aU
	}
	if e != 1 {
		goto x
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto V
	}
	j = base.I32_trunc_sat_f64_u(E)
aV:
	if 2147483646 < uint32(j) {
		goto W
	}
	if base.F64_ne(E, base.F64_convert_i32_u(j)) != 0 {
		goto W
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = base.I32_trunc_sat_f64_u(g9)
	O = d + as
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(b8) <= uint32(j) {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(b9) <= uint32(j) {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+ca+j<<3)))
	if s == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto aW
	}
	ab = base.F64_reinterpret_i64(s)
	V = 1
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ab
y:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eR
	Fn8033(m, b+3904, b, b+704)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(aV+-1) {
		goto aX
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto z
	}
	goto c
aF:
	if aT == 0 {
		goto t
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eu
	b7 = Fn10003(m, b+832)
	a = m.M
	if b7 != 0 {
		goto c
	}
	goto t
x:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eN
	Fn9878(m, b+3904, b+784, b+768)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eP
	goto y
aU:
	if x&-129 != 67 {
		goto x
	}
	if e != 1 {
		goto x
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eH
	Fn9060(m, b+3904, b+816, b+800)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eJ
	goto y
V:
	if base.F64_gt(E, float64(0)) != 0 {
		goto aY
	}
	ar = 0
aZ:
	j = ar
	goto aV
aY:
	ar = -1
	goto aZ
W:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eB
	Fn9878(m, b+3904, b+752, b+736)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eD
	goto y
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(as)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ew
	Fn9424(m, b+3904, b+720, j)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	hb = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	ab = hb
	V = ex
	goto X
aW:
	if s&4398046511104 == 0 {
		goto a0
	}
	at = b + 3904
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	ha = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bl = ha
	U = ev
a1:
	if base.I32_wrap_i64(U) != 0 {
		ab = bl
		V = U
		goto X
	}
	goto h
a0:
	bl = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	U = int64(uint64(s)>>43) & 255
	goto a1
z:
	if base.I32_wrap_i64(e) == 1 {
		aX = e
		goto a2
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	Fn9067(m, b+3904, b+48)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aW
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eW
	aX = aW & 4294967295
a2:
	if base.I32_wrap_i64(aX) != 4 {
		goto a3
	}
	aY = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	Fn9085(m, b+1552, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e0
	Fn9070(m, b+3904, 0, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a0
	o = T
	goto b
aX:
	if aV == 0 {
		goto z
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eT
	cg = Fn10003(m, b+688)
	a = m.M
	if cg != 0 {
		goto c
	}
	goto z
a3:
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(hc, float64(1))
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a2
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e1
	o = T
	goto b
au:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e5
	Fn9872(m, b+3904, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e7
	goto av
M:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if y != 72 {
		goto a4
	}
	if W != 1 {
		goto A
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	l = base.I32_trunc_sat_f64_u(F)
a5:
	if 2147483646 < uint32(l) {
		goto Z
	}
	if base.F64_ne(F, base.F64_convert_i32_u(l)) != 0 {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(cp) <= uint32(l) {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(cq) <= uint32(l) {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+cr+l<<3)))
	if t == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(t) {
		goto a6
	}
	Y = 1
	ac = base.F64_reinterpret_i64(t)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ac
	A = 1
B:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fA
	Fn8029(m, b+3904, b, b+512)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(a4+-1) {
		goto a7
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		goto d
	}
a8:
	if base.I32_wrap_i64(A) == 1 {
		a6 = A
		goto a9
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fE
	Fn9067(m, b+3904, b+480)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a5
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fF
	a6 = a5 & 4294967295
a9:
	if base.I32_wrap_i64(a6) != 4 {
		goto ba
	}
	a7 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	Fn9085(m, b+1504, b+464)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fJ
	Fn9070(m, b+3904, 0, b+448, b+432)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fL
bb:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fN
	goto at
L:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fd
	cn = Fn10149(m, b+656, b+640)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != -1 {
		goto d
	}
	goto M
A:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fw
	Fn9878(m, b+3904, b+592, b+576)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fy
	A = W
	goto B
a4:
	if au != 67 {
		goto A
	}
	if W != 1 {
		goto A
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fq
	Fn9060(m, b+3904, b+624, b+608)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fs
	A = 1
	goto B
Y:
	if base.F64_gt(F, float64(0)) != 0 {
		goto bc
	}
	aw = 0
bd:
	l = aw
	goto a5
bc:
	aw = -1
	goto bd
Z:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fk
	Fn9878(m, b+3904, b+560, b+544)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fm
	A = 1
	goto B
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = bo
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ff
	Fn9424(m, b+3904, b+528, l)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	hh = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	Y = fg
	ac = hh
	goto aa
a6:
	if t&4398046511104 == 0 {
		goto be
	}
	ax = b + 3904
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	hg = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	X = fe
	bp = hg
bf:
	if base.I32_wrap_i64(X) != 0 {
		Y = X
		ac = bp
		goto aa
	}
	goto i
be:
	X = int64(uint64(t)>>43) & 255
	bp = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto bf
a7:
	if a4 == 0 {
		goto d
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fC
	cx = Fn10003(m, b+496)
	a = m.M
	if cx == 0 {
		goto d
	}
	goto a8
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(hi, float64(1))
	goto bb
p:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ba
	goto q
o:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f3
	Fn9878(m, b+3904, b+384, b+368)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f5
	goto r
aw:
	if au != 67 {
		goto o
	}
	if a9 != 1 {
		goto o
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fX
	Fn9060(m, b+3904, b+416, b+400)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fZ
	goto r
N:
	if base.F64_gt(G, float64(0)) != 0 {
		goto bg
	}
	ay = 0
bh:
	n = ay
	goto ax
bg:
	ay = -1
	goto bh
O:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fR
	Fn9878(m, b+3904, b+352, b+336)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fT
	goto r
ay:
	if u&4398046511104 != 0 {
		az = b + 3904
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
aA:
	if bd == 0 {
		o = z
		goto b
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gf
	cJ = Fn10003(m, b+288)
	a = m.M
	if cJ == 0 {
		o = z
		goto b
	}
	goto aB
s:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	Fn9559(m, b+3904, b+192, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gE
	goto Q
aD:
	if bf != 1 {
		goto s
	}
	if Z != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_add(hk, hl)
	goto Q
aE:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gJ
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	Fn9558(m, b+1824, b+128, b+112)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto P
F:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g0
	Fn9558(m, l0, b+1328, b+1312)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto G
	goto G
}
