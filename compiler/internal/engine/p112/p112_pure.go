package p112

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p111"
	"unsafe"
)

func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bI, a, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, f, d, T int32
	var v, e, U, bU, bV, V, bW, bX, w, bY, bZ, b0, W, b1, g, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, X, o, Y int32
	var x, l, Z, cM, cN, aa, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, ab, ac, y, c6, c7, c8, ad, c9 int32
	var da, db, dc, ae, af, dd, de, df int32
	var c, ag, dg, dh, di, dj, dk, dl, dm, dn, do, dp, ah, dq, dr, ai int64
	var aj, ak, al, am, an, ds, dt, ao, du, ap, aq, dv, dw, ar, as, h int64
	var dx, z, at, dy, dz, A, dA, dB, B, i, au, av, dC, dD, n, dE int64
	var C, dF, dG, dH, dI, dJ, dK, D, dL, dM, aw, ax, ay, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, az, dW, dX, dY, dZ, d0, d1, d2, d3, aA int64
	var d4, d5, aB, d6, aC, d7, aD, aE, d8, d9, ea, eb, aF, ec, ed, aG int64
	var ee, aH, ef, E, F, eg, eh, ei, ej, aI, ek, el, em, en, aJ, eo int64
	var ep, aK, eq, aL, er, G, H, es, et, eu, ev, aM, ew, ex, ey, ez int64
	var I, eA, eB, eC, aN, eD, eE, eF, eG, aO, aP, eH, eI, eJ, eK, eL int64
	var eM, aQ, aR, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, p, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, aS int64
	var aT, fe, ff, aU, aV, q, fg, fh, fi, fj, aW, aX, fk, fl, aY, aZ int64
	var j, a0, a1, fm, a2, fn, fo, fp, a3, a4, fq, fr, a5, fs, ft, a6 int64
	var fu, J, K, a7, a8, fv, fw, fx, fy, fz, a9, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, r, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, ba, bb, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, L, N, gj, gk, gl int64
	var gm, bc, gn, k, gp, O, bd, gq, gr, P, be, gs, gt, bf, bg, bh int64
	var gu, gv, gw, gx, s, gy, gz, gA, gB, gC, gD, gE, bi int64
	var gF, bj, gG, t, gH, bk, gI, Q, R, gJ, bl, bm, u, bn, bo, gK float64
	var bp, bq, br, bs, gL, gM, bt, bu, gN, gO, bv, bw, bx, by, gP, gQ float64
	var bz, bA, bB, bC, bD, bE, gR, gS, bF, bG, gT, gU, gV, gW, gX, bH float64
	var gY, S, gZ float64
	bI = m.G0
	a = bI - 4720
	m.G0 = a
	if 33030144 <= uint32(a+2672) {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bJ-(a+2672)) < 131073 {
		goto p
	}
	Fn8678(m, a+2672)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
p:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	ag = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if ag == c {
		goto q
	}
	if ag != 7 {
		goto C
	}
	gF = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(gF) == 0 {
		goto q
	}
C:
	dg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dh
	Fn10157(m, a+2640, a+1840, 471752, 4265808)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dl
	Fn10157(m, a+2608, a+1824, 136600, 4265880)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dp
	Fn10157(m, a+2144, a+1808, 318152, 4265952)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	bj = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	dq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dr
	Fn10157(m, a+2144, a+1792, 214592, 4266024)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ai
	Fn10157(m, a+2144, a+1776, 139696, 4266096)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ak
	bQ = Fn10129(m, a+1760, 123776, 3)
	b = m.M
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = am
	an = 4684167749075730432
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = an
	ds = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	dt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = an
	Fn9900(m, a+2144, a+1744, a+1728)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ao
	du = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = du
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ap
	aq = ao & 4294967295
	if aq == 72 {
		goto D
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dw
	Fn9115(m, a+2144, a+1712)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ar
	Fn10116(m, a+1696)
	b = m.M
D:
	bT = 0
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	d = f + l1
	gG = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	T = base.I32_trunc_sat_f64_u(gG)
	v = f + T
	t = base.F64_convert_i32_u(l1)
	e = bT
c:
	if aq != 72 {
		goto E
	}
	U = *(*int32)(unsafe.Add(b, uint32(v)))
	if U <= e {
		goto h
	}
	if uint32(U) <= uint32(e) {
		goto d
	}
	bU = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bU) <= uint32(e) {
		goto d
	}
	bV = *(*int32)(unsafe.Add(b, uint32(v)+4))
	h = *(*int64)(unsafe.Add(b, uint32(f+bV+e<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	A = 1
	Q = base.F64_reinterpret_i64(h)
r:
	n = A
	g = e + 1
	u = Q
i:
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = n
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dE
	Fn10157(m, a+2144, a+1616, 214592, 4266168)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = C
	bn = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = bn
	if C == 0 {
		goto s
	}
	if C != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto s
	}
G:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dG
	Fn10157(m, a+2544, a+1600, 111736, 4266240)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dK
	Fn10157(m, a+2144, a+1584, 214592, 4266312)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = D
	bo = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = bo
	if D == 0 {
		goto t
	}
	if D != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto t
	}
H:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dM
	Fn10157(m, a+2144, a+1568, 127168, 4266384)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aw
	ay = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	gK = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ay
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dN
	Fn10157(m, a+2496, a+1552, 128816, 4266456)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dP
	Fn10157(m, a+2480, a+1536, 104176, 4266528)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dV
	Fn9870(m, a+2080, a+1520, a+1504, a+1488)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(az+-1) {
		goto I
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto u
	}
b:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fj
	Fn10157(m, a+2144, a+672, 217480, 4267680)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fl
	Fn9881(m, a+2144, a+656, a+640)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn9551(m, a+2144, a+624)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gS = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	X = base.I32_trunc_sat_f64_u(gS)
	o = f + X
	Y = *(*int32)(unsafe.Add(b, uint32(o)))
	if Y < 1 {
		e = g
		goto c
	}
	x = f
	l = 0
	Z = Y
J:
	if uint32(Z) <= uint32(l) {
		goto j
	}
	cM = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(cM) <= uint32(l) {
		goto j
	}
	cN = *(*int32)(unsafe.Add(b, uint32(o)+4))
	j = *(*int64)(unsafe.Add(b, uint32(x+cN)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = j
k:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a1
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fm
	if base.I32_wrap_i64(a1) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(X)
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a2
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fn
	Fn9424(m, a+2144, a+608, l)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fp
L:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = a4
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a3
	Fn9886(m, a+1936, a+592, a+576)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if 1 < uint64(a5+-1) {
		goto M
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto v
	}
l:
	ae = l + 1
	af = *(*int32)(unsafe.Add(b, uint32(o)))
	if af <= ae {
		e = g
		goto c
	}
	x = x + 8
	l = ae
	Z = af
	goto J
a:
	return
h:
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if gC != 0 {
		goto N
	}
	gZ = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	if base.I32_trunc_sat_f64_u(gZ) == 0 {
		goto O
	}
N:
	Fn10117(m)
	b = m.M
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gE
	Fn9116(m, a+2144, a+1648)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
O:
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
	m.G0 = a + 4720
	return
q:
	Fn10017(m, 42, 96968)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dB
	Fn9207(m, a+2144, a+1680)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	R = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	w = f + base.I32_trunc_sat_f64_u(gJ)
	bY = *(*int32)(unsafe.Add(b, uint32(w)))
	if uint32(bY) < 3 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(bZ) <= 2 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(w)+4))
	i = *(*int64)(unsafe.Add(b, uint32(f+b0)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = i
n:
	av = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if 1 < uint64(av+-1) {
		goto R
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		n = B
		g = e
		u = R
		goto i
	}
	goto h
d:
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(T)
	at = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = at
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dy
	Fn9424(m, a+2144, a+1632, e)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	gI = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	A = dz
	Q = gI
	goto r
F:
	if h&4398046511104 == 0 {
		goto S
	}
	V = a + 2144
	*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	gH = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	z = dx
	bk = gH
T:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		Q = bk
		goto r
	}
	goto d
S:
	z = int64(uint64(h)>>43) & 255
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto T
m:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = au
	goto n
Q:
	if i&4398046511104 != 0 {
		W = a + 2096
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto n
R:
	if av == 0 {
		n = B
		g = e
		u = R
		goto i
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dD
	b1 = Fn10003(m, a+1664)
	b = m.M
	if b1 != 0 {
		goto h
	}
	n = B
	g = e
	u = R
	goto i
U:
	Fn10017(m, 42, 96824)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96968)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96968)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dZ
	Fn10157(m, a+2464, a+1456, 368, 4266600)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = d3
	Fn9886(m, a+2064, a+1440, a+1424)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(aA+-1) {
		goto V
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto b
	}
W:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = t
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	gL = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aB
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d6
	Fn10157(m, a+2144, a+1392, 128816, 4266672)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = gM
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aC
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d7
	Fn10157(m, a+2416, a+1376, 97816, 4266744)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aD
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eb
	Fn9870(m, a+2048, a+1360, a+1344, a+1328)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(aF+-1) {
		goto X
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto b
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = t
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	gN = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aG
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ee
	Fn10157(m, a+2144, a+1296, 128816, 4266816)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	gO = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = gO
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aH
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ef
	Fn10157(m, a+2144, a+1280, 103960, 4266888)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = E
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ej
	Fn9870(m, a+2032, a+1264, a+1248, a+1232)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if 1 < uint64(aI+-1) {
		goto Y
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto x
	}
e:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = t
	aK = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	gP = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aK
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eq
	Fn10157(m, a+2144, a+1168, 128816, 4267032)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = gQ
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aL
	er = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = er
	Fn10157(m, a+2144, a+1152, 99104, 4267104)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = G
	es = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ev
	Fn9870(m, a+2016, a+1136, a+1120, a+1104)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(aM+-1) {
		goto Z
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto y
	}
f:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if 1 < uint64(aN+-1) {
		goto aa
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto o
	}
z:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eM
	Fn10157(m, a+2144, a+960, 214592, 4267392)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aQ
	gR = *(*float64)(unsafe.Add(b, uint32(d)+56))
	eN = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = eN
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = gR
	Fn10157(m, a+2400, a+944, 368, 4267464)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eT
	Fn9900(m, a+2144, a+928, a+912)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eX
	Fn10157(m, a+2368, a+896, 268120, 4267536)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = p
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = e7
	Fn9924(m, a+2352, a+880, a+864, a+848, a+832, a+816, a+800)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(b, uint32(a)+2456))
	if cC == 0 {
		goto U
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fb
	Fn9166(m, a+2336, a+784, 127168, a+768, 4267608, 1)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fd
	aS = 4683475331628138496
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aT
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ff
	Fn9900(m, a+2144, a+752, a+736)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aV
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = q
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aV
	Fn9870(m, a+2144, a+720, a+704, a+688)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	e = g
	goto c
I:
	if az == 0 {
		goto b
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dX
	b9 = Fn10003(m, a+1472)
	b = m.M
	if b9 == 0 {
		goto b
	}
	goto u
V:
	if aA == 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = d5
	cc = Fn10003(m, a+1408)
	b = m.M
	if cc == 0 {
		goto b
	}
	goto W
X:
	if aF == 0 {
		goto w
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ed
	cg = Fn10003(m, a+1312)
	b = m.M
	if cg != 0 {
		goto b
	}
	goto w
x:
	em = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = en
	Fn10157(m, a+2384, a+1200, 111736, 4266960)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(aJ+-1) {
		goto ab
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto b
	}
	goto e
Y:
	if aI == 0 {
		goto e
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = el
	ck = Fn10003(m, a+1216)
	b = m.M
	if ck == 0 {
		goto e
	}
	goto x
ab:
	if aJ == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ep
	cm = Fn10003(m, a+1184)
	b = m.M
	if cm == 0 {
		goto b
	}
	goto e
y:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ez
	Fn10157(m, a+2144, a+1072, 111736, 4267176)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = I
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eA
	if 1 < uint64(I+-1) {
		goto ac
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto b
	}
	goto f
Z:
	if aM == 0 {
		goto f
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ex
	cq = Fn10003(m, a+1088)
	b = m.M
	if cq == 0 {
		goto f
	}
	goto y
ac:
	if I == 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eC
	cs = Fn10003(m, a+1056)
	b = m.M
	if cs == 0 {
		goto b
	}
	goto f
o:
	if bQ != 0 {
		e = g
		goto c
	}
	eF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eG
	Fn10157(m, a+2144, a+1024, 268120, 4267248)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aO
	Fn10157(m, a+2448, a+1008, 207232, 4267320)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eK
	Fn9881(m, a+2512, a+992, a+976)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto z
aa:
	if aN == 0 {
		goto o
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eE
	ct = Fn10003(m, a+1040)
	b = m.M
	if ct != 0 {
		goto z
	}
	goto o
j:
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = a0
	goto k
K:
	if j&4398046511104 != 0 {
		aa = a + 2144
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
v:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = t
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	gT = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a6
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fu
	Fn10157(m, a+2144, a+544, 128816, 4267752)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = J
	Fn10157(m, a+2144, a+528, 182800, 4267824)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = bj
	gU = *(*float64)(unsafe.Add(b, uint32(d)+56))
	fv = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fv
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = gU
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fz
	Fn9900(m, a+2256, a+512, a+496)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gV = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = gV
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a9
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fA
	Fn10157(m, a+2224, a+480, 128816, 4267896)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fC
	Fn10157(m, a+2208, a+464, 183536, 4267968)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fI
	Fn9870(m, a+2192, a+448, a+432, a+416)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fK
	Fn10157(m, a+2176, a+400, 268120, 4268040)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fU
	Fn9924(m, a+2160, a+384, a+368, a+352, a+336, a+320, a+304)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f0
	Fn9870(m, a+2320, a+288, a+272, a+256)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f4
	Fn10157(m, a+2144, a+240, 214592, 4268112)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ba
	Fn10157(m, a+2144, a+224, 434784, 4268184)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = f6
	c2 = *(*int32)(unsafe.Add(b, uint32(a)+2408))
	if c2 == 0 {
		goto P
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ga
	Fn9166(m, a+2144, a+208, 434784, a+192, 4268256, 1)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gi
	Fn10157(m, a+2144, a+176, 455472, 4268328)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	gj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gm
	Fn9870(m, a+2144, a+160, a+144, a+128)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bc
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gn
	ab = base.I32_wrap_i64(bc)
	if ab != 72 {
		goto ad
	}
	gW = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	ac = base.I32_trunc_sat_f64_u(gW)
	y = f + ac
	c6 = *(*int32)(unsafe.Add(b, uint32(y)))
	if c6 == 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if c7 == 0 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(y)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+c8)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto ae
	}
	P = 1
	S = base.F64_reinterpret_i64(k)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = P
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = S
B:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = s
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a))) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gB
	Fn9870(m, a+2144, a+32, a+16, a)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto l
M:
	if a5 == 0 {
		goto l
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ft
	cQ = Fn10003(m, a+560)
	b = m.M
	if cQ == 0 {
		goto l
	}
	goto v
ad:
	if ab&-129 != 67 {
		goto af
	}
	be = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = be
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gt
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = be
	Fn9060(m, a+2304, a+80, a+64)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto B
g:
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(ac)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bd
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gq
	Fn9424(m, a+2144, a+48, 0)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	gY = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	P = gr
	S = gY
	goto A
ae:
	if k&4398046511104 == 0 {
		goto ag
	}
	ad = a + 2144
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	gX = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	O = gp
	bH = gX
ah:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		S = bH
		goto A
	}
	goto g
ag:
	O = int64(uint64(k)>>43) & 255
	bH = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ah
af:
	bg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bg
	bh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bh
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bh
	Fn9878(m, a+2144, a+112, a+96)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gx
	goto B
}
func Fn2900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dY, b, dZ, d0, aJ, c, d, i, d1, j, W, d2, aK, aL, aM, d3 int32
	var d4, aN, k, d5, l, X, d6, aO, aP, aQ, d7, d8, aR, n, d9, o int32
	var Y, ea, aS, aT, aU, eb, ec, aV, p, ed, q, Z, ee, aW, aX, aY int32
	var ef, aZ, r, eg, s, aa, eh, a0, a1, a2, ei, ej, ek, el, em, en int32
	var eo, ab, ac, ep, eq, er, ad, es, et, a3, t, eu, u, ae, ev, a4 int32
	var a5, a6, ew, ex, ey, ez, eA, eB, eC, eD, a7, v, eE, w, af, eF int32
	var a8, a9, ba, eG, eH, bb, x, eI, y, ag, eJ, bc, bd, be, eK, eL int32
	var eM, eN, eO, eP, bf, z, eQ, A, ah, eR, bg, bh, bi, eS, eT, eU int32
	var eV, eW, bj, B, eX, C, ai, eY, bk, bl, bm, eZ, e0, e1, bn, D int32
	var e2, E, aj, e3, bo, bp, bq, e4, br, F, e5, G, ak, e6, bs, bt int32
	var bu, e7, e8, e9, fa, fb, fc, fd, al, am, fe, ff, fg, bv, H, fh int32
	var I, an, fi, bw, bx, by, fj, fk, bz, J, fl, K, ao, fm, bA, bB int32
	var bC, fn, fo, fp, fq, fr, fs, ft, bD, L, fu, N, ap, fv, bE, bF int32
	var bG, fw, fx, fy, fz, bH, O, fA, P, aq, fB, bI, bJ, bK, fC, fD int32
	var fE, fF, fG, bL, Q, fH, R, ar, fI, bM, bN, bO, fJ, fK, fL, fM int32
	var fN, fO, bP, S, fP, T, as, fQ, bQ, bR, bS, fR, fS, fT, fU, bT int32
	var U, fV, V, at, fW, bU, bV, bW, fX, fY, fZ, f0 int32
	var e, bX, f1, f2, f3, bY, bZ, f4, f5, b0, f6, f7, f8, au, av, b1 int64
	var f9, ga, gb, b2, gc, gd, ge, b3, b4, gf, gg, b5, gh, gi, gj, b6 int64
	var b7, b8, gk, gl, gm, b9, gn, gp, gq, ca, gr, gs, cb, cc, cd, ce int64
	var cf, gt, gu, gv, cg, ch, ci, cj, gw, gx, gy, gz, gA, ck, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, cl, gN, gO, cm, cn, co int64
	var gP, cp, gQ, gR, cq, gS, gT, gU, cr, cs, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, ct, cu, g5, g6, g7, g8, cv, cw, g9, ha, cx, hb int64
	var hc, hd, cy, cz, cA, cB, he, hf, hg, hh, hi, hj, cC, hk, hl, hm int64
	var cD, cE, hn, ho, hp, hq, hr, hs, cF, ht, hu, cG, hv, hw, hx, hy int64
	var cH, hz, hA, hB, aw, ax, cI, cJ, hC, hD, hE, hF, cK, hG, hH, hI int64
	var cL, cM, hJ, hK, cN, hL, hM, cO, hN, hO, hP, cP, cQ, cR, hQ, hR int64
	var hS, cS, hT, hU, hV, cT, hW, hX, cU, cV, cW, cX, cY, hY, hZ, h0 int64
	var cZ, c0, c1, c2, h1, h2, h3, h4, h5, c3, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, ay, il, im, in, c4, io, ip, iq int64
	var az, aA, c5, c6, ir, is, it, iu, iv, iw, c7, ix, iy, iz, c8, c9 int64
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, da, db, iK, iL, iM, iN int64
	var dc, iO, iP, iQ, aB, aC, dd, de, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, df, i1, i2, i3, aD, aE, dg, dh, i4, i5, i6, i7, di, i8 int64
	var i9, ja, aF, aG, dj, dk, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, dl, jt, ju, jv, dm, dn, do, dp int64
	var jw, jx, jy, jz, jA, jB, jC, jD, dq, jE, jF, jG, aH, aI, dr, ds int64
	var jH, jI, jJ, jK int64
	var f, dt, jL, du, jM, jN, dv, jO, dw, jP, dx, jQ, dy, dz, jR, jS float64
	var jT, jU, jV, dA, dB, g, jW, dC, dD, dE, jX, dF, jY, dG, jZ, dH float64
	var j0, h, dI, j1, dJ, dK, dL, j2, dM, j3, dN, dO, j4, j5, j6, j7 float64
	var j8, dP, dQ, dR, j9, dS, ka, dT, kb, dU, kc, dV, kd, dW, ke, dX float64
	var kf float64
	dY = m.G0
	b = dY - 4848
	m.G0 = b
	if 33030144 <= uint32(b+2800) {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dZ-(b+2800)) < 131073 {
		goto f
	}
	Fn8678(m, b+2800)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	aJ = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	dt = *(*float64)(unsafe.Add(a, uint32(d)+24))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dt
	if bX == 7 {
		goto F
	}
	i = aJ
G:
	if i == 0 {
		j = aJ
		goto H
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = d1
H:
	if j == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[2])))
	if int32(uint32(W)>>16) != j {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aK = c + d2
	aL = W & 65535
	aM = aL << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f1
	jL = *(*float64)(unsafe.Add(a, uint32(aK+aM+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jL
I:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bY
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f5
	Fn9881(m, b+2784, b+2096, b+2080)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b0
	du = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = du
	aN = 0
	if b0 == 7 {
		goto J
	}
	k = aN
K:
	if k == 0 {
		l = aN
		goto L
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = d5
L:
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[3])))
	if int32(uint32(X)>>16) != l {
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aO = c + d6
	aP = X & 65535
	aQ = aP << 3
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f6
	jM = *(*float64)(unsafe.Add(a, uint32(aO+aQ+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jM
M:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b1
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gb
	Fn9870(m, b+2432, b+2048, b+2032, b+2016)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b2
	dv = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dv
	aR = 0
	if b2 == 7 {
		goto N
	}
	n = aR
O:
	if n == 0 {
		o = aR
		goto P
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = d9
P:
	if o == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[4])))
	if int32(uint32(Y)>>16) != o {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aS = c + ea
	aT = Y & 65535
	aU = aT << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gc
	jO = *(*float64)(unsafe.Add(a, uint32(aS+aU+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jO
Q:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b3
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gg
	Fn9881(m, b+2672, b+1984, b+1968)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b5
	dw = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dw
	aV = 0
	if b5 == 7 {
		goto R
	}
	p = aV
S:
	if p == 0 {
		q = aV
		goto T
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = ed
T:
	if q == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[5])))
	if int32(uint32(Z)>>16) != q {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aW = c + ee
	aX = Z & 65535
	aY = aX << 3
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gh
	jP = *(*float64)(unsafe.Add(a, uint32(aW+aY+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jP
U:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b8
	dx = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = dx
	aZ = 0
	if b8 == 7 {
		goto V
	}
	r = aZ
W:
	if r == 0 {
		s = aZ
		goto X
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = eg
X:
	if s == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[6])))
	if int32(uint32(aa)>>16) != s {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	a0 = c + eh
	a1 = aa & 65535
	a2 = a1 << 3
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gk
	jQ = *(*float64)(unsafe.Add(a, uint32(a0+a2+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jQ
Y:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b9
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gn
	if base.I32_wrap_i64(b9) != 6 {
		goto Z
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gq
	Fn8778(m, b+2416, b+1856)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(ca+-1) {
		goto aa
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) == 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	jU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gA
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ab = Fn10049(m, eo, 72)
	a = m.M
	ac = c + ab
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(ab)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ck
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gF
	Fn9302(m, b+2432, b+1760, b+1744, b+1728)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
ab:
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gG
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = jV
ac:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gM
	Fn9870(m, b+2384, b+1712, b+1696, b+1680)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(cl+-1) {
		goto ad
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	dB = float64(0)
	ad = base.F64_gt(dA, dB) | base.F64_lt(dA, dB)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	g = base.F64_convert_i32_s(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	if ad == 0 {
		h = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	jW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = jW
	cn = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = co
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gP
	Fn9906(m, b+2368, b+1648, b+1632)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(cp+-1) {
		goto af
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) != 1 {
		h = g
		goto b
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cq
	dE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dE
	a3 = 0
	if cq == 7 {
		goto ah
	}
	t = a3
ai:
	if t == 0 {
		u = a3
		goto aj
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = eu
aj:
	if u == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[8])))
	if int32(uint32(ae)>>16) != u {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a4 = c + ev
	a5 = ae & 65535
	a6 = a5 << 3
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gS
	jX = *(*float64)(unsafe.Add(a, uint32(a4+a6+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jX
ak:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cr
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gW
	Fn9881(m, b+2544, b+1584, b+1568)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gY
	Fn10157(m, b+2768, b+1552, 97528, 3525432)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g0
	ez = Fn10129(m, b+1536, 108056, 10)
	a = m.M
	if ez == 0 {
		goto al
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if eA == 0 {
		goto am
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g4
	Fn9166(m, b+2752, b+1520, 171528, b+1504, 3525504, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ct = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ct
	cu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cu
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g6
	Fn9166(m, b+2432, b+1488, 171584, b+1472, 3525576, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g8
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cv
	cw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ha
	Fn9166(m, b+2432, b+1456, 127912, b+1440, 3525648, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = f
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cx
	dF = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = dF
	a7 = 0
	if cx == 7 {
		goto an
	}
	v = a7
ao:
	if v == 0 {
		w = a7
		goto ap
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = eE
ap:
	if w == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[9])))
	if int32(uint32(af)>>16) != w {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	a8 = c + eF
	a9 = af & 65535
	ba = a9 << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hb
	jY = *(*float64)(unsafe.Add(a, uint32(a8+ba+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jY
aq:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cz
	cA = 4682299953698045952
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cy
	he = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cA
	Fn9876(m, b+2432, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hj
ar:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if eO == 0 {
		goto as
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hy
	Fn9166(m, b+2432, b+1232, 127912, b+1216, 3525936, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cH
	dH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dH
	bf = 0
	if cH == 7 {
		goto at
	}
	z = bf
au:
	if z == 0 {
		A = bf
		goto av
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eQ
av:
	if A == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[10])))
	if int32(uint32(ah)>>16) != A {
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bg = c + eR
	bh = ah & 65535
	bi = bh << 3
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hz
	j0 = *(*float64)(unsafe.Add(a, uint32(bg+bi+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = j0
aw:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aw
	cI = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aw
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cI
	Fn9876(m, l0, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
c:
	m.G0 = b + 4848
	return
a:
	return
F:
	i = base.I32_trunc_sat_f64_u(dt)
	goto G
g:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f3
	Fn9162(m, b+2432, b+2112, 244960, 3524928)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto I
J:
	k = base.I32_trunc_sat_f64_u(du)
	goto K
h:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f8
	Fn9162(m, b+2432, b+2064, 268080, 3525000)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto M
N:
	n = base.I32_trunc_sat_f64_u(dv)
	goto O
i:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ge
	Fn9162(m, b+2432, b+2000, 244960, 3525072)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto Q
R:
	p = base.I32_trunc_sat_f64_u(dw)
	goto S
j:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gj
	Fn9162(m, b+2432, b+1952, 305048, 3525144)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto U
V:
	r = base.I32_trunc_sat_f64_u(dx)
	goto W
k:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gm
	Fn9162(m, b+2432, b+1936, 307464, 3525216)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto Y
Z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cg
	Fn10157(m, b+2432, b+1920, 207472, 6208080)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jS
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	jT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ci
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ci
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cj
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gz
	Fn9870(m, b+2624, b+1904, b+1888, b+1872)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto ac
l:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cb
	Fn10157(m, b+2592, b+1824, 207472, 3525288)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ce
	jR = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jR
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cd
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cf
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gv
	Fn9870(m, b+2432, b+1808, b+1792, b+1776)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto ab
aa:
	if ca == 0 {
		goto m
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gs
	ej = Fn10003(m, b+1840)
	a = m.M
	if ej == 0 {
		goto m
	}
	goto l
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cK
	dI = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dI
	bj = 0
	if cK == 7 {
		goto az
	}
	B = bj
aA:
	if B == 0 {
		C = bj
		goto aB
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eX
aB:
	if C == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[11])))
	if int32(uint32(ai)>>16) != C {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bk = c + eY
	bl = ai & 65535
	bm = bl << 3
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hG
	j1 = *(*float64)(unsafe.Add(a, uint32(bk+bm+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = j1
aC:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cL
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hK
	Fn9881(m, b+2720, b+1104, b+1088)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(cN+-1) {
		goto aD
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto r
	}
d:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ay
	il = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = il
	if 1 < uint64(ay+-1) {
		goto aE
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) != 1 {
		goto e
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	di = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = di
	dV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dV
	bL = 0
	if di == 7 {
		goto aG
	}
	Q = bL
aH:
	if Q == 0 {
		R = bL
		goto aI
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = fH
aI:
	if R == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[12])))
	if int32(uint32(ar)>>16) != R {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bM = c + fI
	bN = ar & 65535
	bO = bN << 3
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = i8
	kd = *(*float64)(unsafe.Add(a, uint32(bM+bO+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = kd
aJ:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aF
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dj
	dk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dk
	Fn9870(m, b+2464, b+736, b+720, b+704)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if fL == 0 {
		goto ay
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jg
	Fn9166(m, b+2768, b+688, 171528, b+672, 3527016, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jk
	Fn9166(m, b+2432, b+656, 127912, b+640, 3527088, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jq
	Fn9166(m, b+2432, b+624, 171584, b+608, 3527160, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = f
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = js
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dl
	dW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = dW
	bP = 0
	if dl == 7 {
		goto aK
	}
	S = bP
aL:
	if S == 0 {
		T = bP
		goto aM
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = fP
aM:
	if T == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[13])))
	if int32(uint32(as)>>16) != T {
		goto t
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	bQ = c + fQ
	bR = as & 65535
	bS = bR << 3
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jt
	ke = *(*float64)(unsafe.Add(a, uint32(bQ+bS+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ke
aN:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dn
	do = 4682299953698045952
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dm
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = do
	Fn9876(m, b+2688, b+576, b+560, b+544, b+528)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if fT == 0 {
		goto ax
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jD
	Fn9166(m, b+2640, b+512, 127912, b+496, 3527304, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dq
	dX = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dX
	bT = 0
	if dq == 7 {
		goto aO
	}
	U = bT
aP:
	if U == 0 {
		V = bT
		goto aQ
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = fV
aQ:
	if V == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[14])))
	if int32(uint32(at)>>16) != V {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	bU = c + fW
	bV = at & 65535
	bW = bV << 3
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jE
	kf = *(*float64)(unsafe.Add(a, uint32(bU+bW+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = kf
v:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aH
	dr = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dr
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dr
	Fn9876(m, l0, b+464, b+448, b+432, b+416)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto c
ad:
	if cl == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
		h = float64(0)
		goto b
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gO
	er = Fn10003(m, b+1664)
	a = m.M
	ad = er
	goto ae
af:
	if cp == 0 {
		h = g
		goto b
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gR
	et = Fn10003(m, b+1616)
	a = m.M
	if et == 0 {
		h = g
		goto b
	}
	goto ag
ah:
	t = base.I32_trunc_sat_f64_u(dE)
	goto ai
n:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gU
	Fn9162(m, b+2432, b+1600, 306936, 3525360)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto ak
as:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = f
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cC
	dG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = dG
	bb = 0
	if cC == 7 {
		goto aS
	}
	x = bb
aT:
	if x == 0 {
		y = bb
		goto aU
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = eI
aU:
	if y == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[15])))
	if int32(uint32(ag)>>16) != y {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bc = c + eJ
	bd = ag & 65535
	be = bd << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hk
	jZ = *(*float64)(unsafe.Add(a, uint32(bc+be+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jZ
aV:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cD
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hs
	Fn9876(m, b+2432, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if eM == 0 {
		goto aR
	}
	cF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cF
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hu
	cG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cF
	Fn9166(m, b+2752, b+1264, 171584, b+1248, 3525864, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto ar
an:
	v = base.I32_trunc_sat_f64_u(dF)
	goto ao
o:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hd
	Fn9162(m, b+2432, b+1424, 245008, 3525720)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aq
aS:
	x = base.I32_trunc_sat_f64_u(dG)
	goto aT
w:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hm
	Fn9162(m, b+2432, b+1344, 244976, 3525792)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aV
at:
	z = base.I32_trunc_sat_f64_u(dH)
	goto au
p:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hB
	Fn9162(m, b+2432, b+1200, 245008, 3526008)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto aw
az:
	B = base.I32_trunc_sat_f64_u(dI)
	goto aA
q:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hI
	Fn9162(m, b+2432, b+1120, 304856, 3526080)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto aC
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cO
	dL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = dL
	bn = 0
	if cO == 7 {
		goto aW
	}
	D = bn
aX:
	if D == 0 {
		E = bn
		goto aY
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = e2
aY:
	if E == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[16])))
	if int32(uint32(aj)>>16) != E {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bo = c + e3
	bp = aj & 65535
	bq = bp << 3
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hN
	j2 = *(*float64)(unsafe.Add(a, uint32(bo+bq+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = j2
aZ:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cP
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cR
	dM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dM
	br = 0
	if cR == 7 {
		goto a0
	}
	F = br
a1:
	if F == 0 {
		G = br
		goto a2
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = e5
a2:
	if G == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[17])))
	if int32(uint32(ak)>>16) != G {
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bs = c + e6
	bt = ak & 65535
	bu = bt << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hQ
	j3 = *(*float64)(unsafe.Add(a, uint32(bs+bu+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = j3
a3:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hT
	if base.I32_wrap_i64(cS) != 6 {
		goto a4
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hV
	Fn8778(m, b+2256, b+960)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cT+-1) {
		goto a5
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = f
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	j7 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h5
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	al = Fn10049(m, fd, 72)
	a = m.M
	am = c + al
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(al)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c3
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ia
	Fn9302(m, b+2432, b+864, b+848, b+832)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
a6:
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ib
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = j8
a7:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ii
	Fn9870(m, b+2432, b+816, b+800, b+784)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ik
	goto d
aD:
	if cN == 0 {
		goto d
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hM
	e1 = Fn10003(m, b+1072)
	a = m.M
	if e1 == 0 {
		goto d
	}
	goto r
aW:
	D = base.I32_trunc_sat_f64_u(dL)
	goto aX
x:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hP
	Fn9162(m, b+2432, b+1056, 305048, 3526152)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto aZ
a0:
	F = base.I32_trunc_sat_f64_u(dM)
	goto a1
y:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hS
	Fn9162(m, b+2432, b+1040, 307496, 3526224)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto a3
a4:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cZ
	Fn10157(m, b+2432, b+1024, 207472, 6208152)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = j5
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	j6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c1
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c2
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h4
	Fn9870(m, b+2576, b+1008, b+992, b+976)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto a7
z:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cU
	Fn10157(m, b+2512, b+928, 207472, 3526296)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = j4
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cX
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h0
	Fn9870(m, b+2432, b+912, b+896, b+880)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto a6
a5:
	if cT == 0 {
		goto A
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hX
	e8 = Fn10003(m, b+944)
	a = m.M
	if e8 == 0 {
		goto A
	}
	goto z
e:
	if base.F64_ne(h, float64(0)) != 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c4
	dR = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dR
	bv = 0
	if c4 == 7 {
		goto a9
	}
	H = bv
ba:
	if H == 0 {
		I = bv
		goto bb
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = fh
bb:
	if I == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[18])))
	if int32(uint32(an)>>16) != I {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bw = c + fi
	bx = an & 65535
	by = bx << 3
	io = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = io
	j9 = *(*float64)(unsafe.Add(a, uint32(bw+by+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = j9
bc:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = az
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c5
	c6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	it = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iu
	Fn9876(m, l0, b+384, b+368, b+352, b+336)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto c
aE:
	if ay == 0 {
		goto e
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = in
	fg = Fn10003(m, b+768)
	a = m.M
	if fg != 0 {
		goto aF
	}
	goto e
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iw
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = f
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c7
	dS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = dS
	bz = 0
	if c7 == 7 {
		goto bd
	}
	J = bz
be:
	if J == 0 {
		K = bz
		goto bf
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = fl
bf:
	if K == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[19])))
	if int32(uint32(ao)>>16) != K {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bA = c + fm
	bB = ao & 65535
	bC = bB << 3
	ix = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ix
	ka = *(*float64)(unsafe.Add(a, uint32(bA+bC+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ka
bg:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c8
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iB
	Fn9881(m, b+2704, b+304, b+288)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if fp == 0 {
		goto bh
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iF
	Fn9166(m, b+2688, b+272, 171528, b+256, 3526512, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if fr == 0 {
		goto bi
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iJ
	Fn9166(m, b+2768, b+240, 171584, b+224, 3526584, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = da
	db = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = db
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iL
	Fn9166(m, b+2432, b+208, 127912, b+192, 3526656, 1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = f
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iN
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dc
	dT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = dT
	bD = 0
	if dc == 7 {
		goto bj
	}
	L = bD
bk:
	if L == 0 {
		N = bD
		goto bl
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = fu
bl:
	if N == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[20])))
	if int32(uint32(ap)>>16) != N {
		goto D
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bE = c + fv
	bF = ap & 65535
	bG = bF << 3
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iO
	kb = *(*float64)(unsafe.Add(a, uint32(bE+bG+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = kb
bm:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aB
	dd = 4682299953698045952
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dd
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	Fn9876(m, b+2432, b+160, b+144, b+128, b+112)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iW
	fy = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if fy == 0 {
		goto bn
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i0
	Fn9166(m, b+2640, b+96, 127912, b+80, 3526800, 1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f
	df = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = df
	dU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dU
	bH = 0
	if df == 7 {
		goto bo
	}
	O = bH
bp:
	if O == 0 {
		P = bH
		goto bq
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = fA
bq:
	if P == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[21])))
	if int32(uint32(aq)>>16) != P {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bI = c + fB
	bJ = aq & 65535
	bK = bJ << 3
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = i1
	kc = *(*float64)(unsafe.Add(a, uint32(bI+bK+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = kc
br:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aD
	dg = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(b))) = dg
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto c
a9:
	H = base.I32_trunc_sat_f64_u(dR)
	goto ba
B:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iq
	Fn9162(m, b+2432, b+400, 305744, 3526368)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto bc
bd:
	J = base.I32_trunc_sat_f64_u(dS)
	goto be
C:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iz
	Fn9162(m, b+2432, b+320, 269720, 3526440)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto bg
bn:
	Fn10017(m, 42, 96824)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn10017(m, 42, 96824)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn10017(m, 42, 96824)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	L = base.I32_trunc_sat_f64_u(dT)
	goto bk
D:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iQ
	Fn9162(m, b+2432, b+176, 245008, 3526728)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto bm
bo:
	O = base.I32_trunc_sat_f64_u(dU)
	goto bp
E:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i3
	Fn9162(m, b+2432, b+64, 245008, 3526872)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto br
aG:
	Q = base.I32_trunc_sat_f64_u(dV)
	goto aH
s:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ja
	Fn9162(m, b+2432, b+752, 305744, 3526944)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto aJ
aK:
	S = base.I32_trunc_sat_f64_u(dW)
	goto aL
t:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jv
	Fn9162(m, b+2432, b+592, 245008, 3527232)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto aN
aO:
	U = base.I32_trunc_sat_f64_u(dX)
	goto aP
u:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jG
	Fn9162(m, b+2432, b+480, 245008, 3527376)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c3, b, c4, c5, ay, c, g, c6, h, Q, c7, az, aA, aB, c8, c9 int32
	var da, aC, i, db, j, R, dc, aD, aE, aF, dd, de, S, k, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, aG, l, do, n, T, dp, aH, aI, aJ int32
	var dq, dr, ds, aK, o, dt, p, U, du, aL, aM, aN, dv, dw, aO, q int32
	var dx, r, V, dy, aP, aQ, aR, dz, dA, aS, s, dB, t, W, dC, aT int32
	var aU, aV, dD, aW, u, dE, aX, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var aY, v, ek, w, X, el, aZ, a0, a1, em, en, eo, a2, x, ep, y int32
	var Y, eq, a3, a4, a5, er, es, a6, z, et, A, Z, eu, a7, a8, a9 int32
	var ev, ew, ex, ba, B, ey, C, aa, ez, bb, bc, bd, eA, eB, be, D int32
	var eC, E, ab, eD, bf, bg, bh, eE, eF, eG, eH, eI, bi, F, eJ, G int32
	var ac, eK, bj, bk, bl, eL, bm, H, eM, I, ad, eN, bn, bo, bp, eO int32
	var eP, eQ, eR, eS, eT, eU, bq, J, eV, K, ae, eW, br, bs, bt, eX int32
	var eY, bu, L, eZ, N, af, e0, bv, bw, bx, e1, e2, e3, by, e4, e5 int32
	var e6, e7 int32
	var d, e8, e9, fa, fb, bz, bA, bB, fc, fd, fe, ff, fg, fh, bC, bD int64
	var bE, bF, fi, fj, bG, bH, fk, fl, bI, bJ, fm, fn, bK, bL, fo, fp int64
	var bM, bN, fq, fr, bO, bP, fs, ft, bQ, fu, fv, fw, fx, fy, fz, bR int64
	var fA, fB, fC, fD, fE, fF, ag, ah, bS, bT, fG, fH, bU, fI, fJ, fK int64
	var fL, fM, fN, bV, bW, fO, fP, fQ, fR, fS, fT, fU, fV, bX, bY, bZ int64
	var b0, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, b1, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, b2, b3, gl, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, b4 int64
	var b5, gE, gF, gG, gH, b6, b7, gI, gJ, gK, gL, gM, gN, ai, aj, gO int64
	var gP, gQ, gR, gS, gT, gU, gV, b8, b9, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, ca, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var cb, hi, hj, hk, hl, cc, cd, hm, hn, ho, hp, hq, hr, hs, ht, ak int64
	var al, ce, cf, cg, ch, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, ci, hG, hH, hI, hJ, cj, ck, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var am, an, cl, cm, cn, co, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var cp, cq, h2, h3, h4, h5, h6, h7, h8, h9, ao, ap, ia, ib, ic, id int64
	var ie, ig, ih, ii, cr, cs, ij, ik, ct, il, im, in, io, ip, iq, cu int64
	var cv, ir, e, is, it, iu, cw, cx, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, aq, ar, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, as, at int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, O, iX, iY, cy, cz, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, cA, cB, i9, ja, jb, jc, jd, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, cC, jp, jq, jr, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, au, av, cD, cE, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, aw, ax, cF, cG, jO, jP, jQ, jR, cH int64
	var jS, jT, jU, cI, cJ, jV, jW, jX, jY, cK, cL, jZ, j0, j1, j2, j3 int64
	var j4 int64
	var j5, j6, cM, cN, j7, j8, P, cO, cP, j9, ka, cQ, cR, kb, kc, kd float64
	var ke, kf, kg, kh, cS, cT, cU, cV, cW, cX, ki, kj, cY, cZ, kk, kl float64
	var km, f, kn, ko, kp, kq, kr, ks, c0, c1, kt, ku, kv, kw, c2, kx float64
	var ky, kz, kA, kB float64
	_ = df
	c3 = m.G0
	b = c3 - 5360
	m.G0 = b
	if 33030144 <= uint32(b+3312) {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c4-(b+3312)) < 131073 {
		goto i
	}
	Fn8678(m, b+3312)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	ay = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e8 == 7 {
		goto G
	}
	g = ay
H:
	if g == 0 {
		h = ay
		goto I
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = c6
I:
	if h == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[22])))
	if int32(uint32(Q)>>16) != h {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	az = c + c7
	aA = Q & 65535
	aB = aA << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e9
	j6 = *(*float64)(unsafe.Add(a, uint32(az+aB+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = j6
J:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bz
	Fn10157(m, b+3280, b+2496, 263592, 3574320)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(bB+-1) {
		goto K
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto d
	}
b:
	by = c + l1
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	kB = *(*float64)(unsafe.Add(a, uint32(by)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jS
	Fn10157(m, b+3264, b+128, 376, 3576984)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jU
	Fn8763(m, b+2544, b+112)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cI
	cJ = 4688791882665295872
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jY
	Fn9218(m, b+2912, b+96, b+80, b+64)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j4
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
c:
	m.G0 = b + 5360
	return
a:
	return
G:
	g = base.I32_trunc_sat_f64_u(j5)
	goto H
j:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fb
	Fn9162(m, b+2912, b+2512, 245536, 3574248)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto J
d:
	aC = 0
	j7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fe == 7 {
		goto L
	}
	i = aC
M:
	if i == 0 {
		j = aC
		goto N
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = db
N:
	if j == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[23])))
	if int32(uint32(R)>>16) != j {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aD = c + dc
	aE = R & 65535
	aF = aE << 3
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ff
	j8 = *(*float64)(unsafe.Add(a, uint32(aD+aF+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = j8
O:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bC
	Fn10157(m, b+3248, b+2448, 97528, 3574464)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if bE != 1 {
		goto P
	}
	if base.F64_eq(P, float64(75)) != 0 {
		goto l
	}
	if base.F64_eq(P, float64(125)) != 0 {
		goto e
	}
	if base.F64_ne(P, float64(126)) != 0 {
		goto f
	}
e:
	aY = 0
	ki = *(*float64)(unsafe.Add(a, uint32(l2)))
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ie == 7 {
		goto Q
	}
	v = aY
R:
	if v == 0 {
		w = aY
		goto S
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ek
S:
	if w == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[24])))
	if int32(uint32(X)>>16) != w {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aZ = c + el
	a0 = X & 65535
	a1 = a0 << 3
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ig
	kj = *(*float64)(unsafe.Add(a, uint32(aZ+a1+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kj
T:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cr
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ik
	Fn9881(m, b+2736, b+1120, b+1104)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(ct+-1) {
		goto U
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) != 1 {
		goto b
	}
V:
	a2 = 0
	kk = *(*float64)(unsafe.Add(a, uint32(l2)))
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if in == 7 {
		goto W
	}
	x = a2
X:
	if x == 0 {
		y = a2
		goto Y
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ep
Y:
	if y == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[25])))
	if int32(uint32(Y)>>16) != y {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a3 = c + eq
	a4 = Y & 65535
	a5 = a4 << 3
	io = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = io
	kl = *(*float64)(unsafe.Add(a, uint32(a3+a5+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kl
Z:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cu
	Fn10157(m, b+3200, b+1056, 97528, 3574968)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	a6 = 0
	km = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto aa
	}
	z = a6
ab:
	if z == 0 {
		A = a6
		goto ac
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = et
ac:
	e = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	f = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if A == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[26])))
	if int32(uint32(Z)>>16) != A {
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a7 = c + eu
	a8 = Z & 65535
	a9 = a8 << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = is
	kn = *(*float64)(unsafe.Add(a, uint32(a7+a9+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kn
ad:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cw
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iw
	Fn9881(m, b+3104, b+1024, b+1008)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iy
	Fn9907(m, b+2912, b+992)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if e != 1 {
		goto ae
	}
	if base.F64_eq(f, float64(126)) != 0 {
		goto p
	}
q:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iK
	be = 0
	kq = *(*float64)(unsafe.Add(a, uint32(l2)))
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iL == 7 {
		goto af
	}
	D = be
ag:
	if D == 0 {
		E = be
		goto ah
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eC
ah:
	if E == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[27])))
	if int32(uint32(ab)>>16) != E {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bf = c + eD
	bg = ab & 65535
	bh = bg << 3
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iM
	kr = *(*float64)(unsafe.Add(a, uint32(bf+bh+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kr
ai:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = as
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iP
	iT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iU
	Fn9876(m, b+2912, b+960, b+944, b+928, b+912)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iW
aj:
	ks = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	O = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if 1 < uint64(O+-1) {
		goto ak
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto s
	}
t:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = i4
	bi = 0
	kt = *(*float64)(unsafe.Add(a, uint32(l2)))
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i5 == 7 {
		goto al
	}
	F = bi
am:
	if F == 0 {
		G = bi
		goto an
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eJ
an:
	if G == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[28])))
	if int32(uint32(ac)>>16) != G {
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bj = c + eK
	bk = ac & 65535
	bl = bk << 3
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = i6
	ku = *(*float64)(unsafe.Add(a, uint32(bj+bl+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ku
ao:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cA
	bm = 0
	kv = *(*float64)(unsafe.Add(a, uint32(l2)))
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i9 == 7 {
		goto ap
	}
	H = bm
aq:
	if H == 0 {
		I = bm
		goto ar
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eM
ar:
	if I == 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[29])))
	if int32(uint32(ad)>>16) != I {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bn = c + eN
	bo = ad & 65535
	bp = bo << 3
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ja
	kw = *(*float64)(unsafe.Add(a, uint32(bn+bp+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kw
as:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jg
	Fn10157(m, b+3088, b+752, 128032, 3575472)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ji
	Fn10157(m, b+3072, b+736, 128016, 3575544)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jl
	Fn9870(m, b+3056, b+720, b+704, b+688)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if e != 1 {
		goto at
	}
	if base.F64_ne(f, float64(126)) != 0 {
		goto g
	}
au:
	c2 = float64(135424)
av:
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = c2
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jr
	Fn9876(m, b+3024, b+672, b+656, b+640, b+624)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if eT == 0 {
		goto aw
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jz
	Fn9166(m, b+2912, b+608, 133880, b+592, 3575616, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jB
	bq = 0
	kx = *(*float64)(unsafe.Add(a, uint32(l2)))
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jC == 7 {
		goto ax
	}
	J = bq
ay:
	if J == 0 {
		K = bq
		goto az
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eV
az:
	if K == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[30])))
	if int32(uint32(ae)>>16) != K {
		goto w
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	br = c + eW
	bs = ae & 65535
	bt = bs << 3
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jD
	ky = *(*float64)(unsafe.Add(a, uint32(br+bt+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ky
aA:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = au
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cD
	cE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	Fn9870(m, b+2912, b+560, b+544, b+528)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jJ
	bu = 0
	kz = *(*float64)(unsafe.Add(a, uint32(l2)))
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jK == 7 {
		goto aB
	}
	L = bu
aC:
	if L == 0 {
		N = bu
		goto aD
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eZ
aD:
	if N == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[31])))
	if int32(uint32(af)>>16) != N {
		goto x
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bv = c + e0
	bw = af & 65535
	bx = bw << 3
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jL
	kA = *(*float64)(unsafe.Add(a, uint32(bv+bx+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kA
y:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ax
	cF = 4681793628593455104
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cG
	Fn9876(m, l0, b+496, b+480, b+464, b+448)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto c
K:
	if bB == 0 {
		goto d
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fd
	da = Fn10003(m, b+2480)
	a = m.M
	if da != 0 {
		goto b
	}
	goto d
L:
	i = base.I32_trunc_sat_f64_u(j7)
	goto M
k:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fh
	Fn9162(m, b+2912, b+2464, 245536, 3574392)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto O
z:
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h1
	Fn10155(m, b+2912, b+1264, 244960, 3576840, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cp
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h3
	Fn9881(m, b+2928, b+1248, b+1232)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h5
	Fn9907(m, b+2912, b+1216)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h9
	Fn10155(m, b+2912, b+1200, 307832, 3576912, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = id
	Fn9870(m, l0, b+1184, b+1168, b+1152)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto c
aE:
	if bR == 0 {
		goto b
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hZ
	ee = Fn10003(m, b+1280)
	a = m.M
	if ee == 0 {
		goto b
	}
	goto z
aF:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hB
	Fn10155(m, b+3232, b+1600, 293472, 3576552, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hF
	Fn9881(m, b+2608, b+1584, b+1568)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(ci+-1) {
		goto aG
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		goto b
	}
aH:
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hJ
	Fn10155(m, b+2912, b+1536, 244960, 3576624, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cj
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hL
	Fn9881(m, b+2944, b+1520, b+1504)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hN
	Fn9907(m, b+2912, b+1488)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hR
	Fn10155(m, b+2912, b+1472, 308400, 3576696, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cm
	cn = 4638742800563699712
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = am
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = co
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cm
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hX
	Fn9924(m, l0, b+1456, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto c
aI:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hd
	Fn10155(m, b+3232, b+1872, 309080, 3576336, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hh
	Fn9881(m, b+2656, b+1856, b+1840)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(cb+-1) {
		goto aJ
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		goto b
	}
aK:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hl
	Fn10155(m, b+2912, b+1808, 244960, 3576408, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cc
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hn
	Fn9881(m, b+2960, b+1792, b+1776)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hp
	Fn9907(m, b+2912, b+1760)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ht
	Fn10155(m, b+2912, b+1744, 308400, 3576480, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = al
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ce
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cf
	cg = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ak
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ch
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cf
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hz
	Fn9924(m, l0, b+1728, b+1712, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto c
aL:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gV
	Fn10155(m, b+2912, b+2032, 307800, 3576192, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b8
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gX
	Fn10155(m, b+3168, b+2016, 244960, 3576264, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g1
	Fn9881(m, b+3152, b+2000, b+1984)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g4
	Fn9870(m, b+2976, b+1968, b+1952, b+1936)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(ca+-1) {
		goto aM
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto b
	}
aN:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hb
	goto c
aO:
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gz
	Fn10155(m, b+3232, b+2256, 264792, 3575976, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gD
	Fn9881(m, b+3008, b+2240, b+2224)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b4
	b5 = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b4
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gF
	dO = Fn10154(m, b+2208, b+2192)
	a = m.M
	if dO == 0 {
		goto b
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gH
	Fn10155(m, b+2912, b+2176, 244960, 3576048, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b6
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gJ
	Fn9881(m, b+2992, b+2160, b+2144)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gN
	Fn10155(m, b+2912, b+2128, 308056, 3576120, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aj
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gR
	Fn9870(m, l0, b+2112, b+2096, b+2080)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto c
aP:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gk
	Fn10155(m, b+2912, b+2400, 307936, 3575832, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b2
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gm
	Fn10155(m, b+3168, b+2384, 244960, 3575904, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gr
	Fn9881(m, b+3152, b+2368, b+2352)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gu
	Fn9870(m, l0, b+2336, b+2320, b+2304)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto c
l:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fB
	aG = 0
	j9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fC == 7 {
		goto aQ
	}
	l = aG
aR:
	if l == 0 {
		n = aG
		goto aS
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = do
aS:
	if n == 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[32])))
	if int32(uint32(T)>>16) != n {
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aH = c + dp
	aI = T & 65535
	aJ = aI << 3
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fD
	ka = *(*float64)(unsafe.Add(a, uint32(aH+aJ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ka
aT:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ag
	bS = 4683224642977005568
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fG
	Fn9870(m, b+2800, b+416, b+400, b+384)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(bU+-1) {
		goto aU
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto b
	}
aV:
	aK = 0
	kb = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto aW
	}
	o = aK
aX:
	if o == 0 {
		p = aK
		goto aY
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dt
aY:
	if p == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[33])))
	if int32(uint32(U)>>16) != p {
		goto B
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aL = c + du
	aM = U & 65535
	aN = aM << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fL
	kc = *(*float64)(unsafe.Add(a, uint32(aL+aN+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kc
aZ:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fP
	Fn9881(m, b+3184, b+336, b+320)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fR
	aO = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fS == 7 {
		goto a0
	}
	q = aO
a1:
	if q == 0 {
		r = aO
		goto a2
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dx
a2:
	if r == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[34])))
	if int32(uint32(V)>>16) != r {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aP = c + dy
	aQ = V & 65535
	aR = aQ << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fT
	ke = *(*float64)(unsafe.Add(a, uint32(aP+aR+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ke
a3:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bY
	bZ = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fW
	Fn9870(m, b+2912, b+288, b+272, b+256)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fZ
	aS = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 7 {
		goto a4
	}
	s = aS
a5:
	if s == 0 {
		t = aS
		goto a6
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dB
a6:
	if t == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[35])))
	if int32(uint32(W)>>16) != t {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aT = c + dC
	aU = W & 65535
	aV = aU << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f1
	kg = *(*float64)(unsafe.Add(a, uint32(aT+aV+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kg
a7:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = f5
	aW = 2
	Fn9120(m, b+3120, aW)
	a = m.M
	kh = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	u = c + base.I32_trunc_sat_f64_u(kh)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4607182418800017408
	dE = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dE)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if aX != 0 {
		goto a8
	}
	dF = Fn10115(m, 308992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(dF)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f8
	Fn9394(m, b+2912, b+224, 2224608, b+208)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
a9:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gb
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto c
f:
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bF
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fj
	bG = 4638637247447433216
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bF
	dg = Fn10154(m, b+2432, b+2416)
	a = m.M
	if dg != 0 {
		goto aP
	}
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bH
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fl
	bI = 4637652085028945920
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bH
	dh = Fn10154(m, b+2288, b+2272)
	a = m.M
	if dh != 0 {
		goto aO
	}
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bJ
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fn
	bK = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bJ
	di = Fn10154(m, b+2064, b+2048)
	a = m.M
	if di != 0 {
		goto aL
	}
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bL
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fp
	bM = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bL
	dj = Fn10154(m, b+1904, b+1888)
	a = m.M
	if dj != 0 {
		goto aI
	}
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bN
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fr
	bO = 4638742800563699712
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bN
	dk = Fn10154(m, b+1632, b+1616)
	a = m.M
	if dk != 0 {
		goto aF
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bP
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ft
	bQ = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bP
	dl = Fn10154(m, b+1360, b+1344)
	a = m.M
	if dl == 0 {
		goto b
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fv
	Fn10155(m, b+3232, b+1328, 293472, 3576768, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fz
	Fn9881(m, b+2560, b+1312, b+1296)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(bR+-1) {
		goto aE
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto b
	}
	goto z
P:
	S = base.I32_trunc_sat_f64_u(P)
	k = base.I32_wrap_i64(bE)
	df = base.B2i32(k != 1)
	if k != 1 {
		goto ba
	}
	if S == 75 {
		goto l
	}
ba:
	if k != 1 {
		goto bb
	}
	if S == 125 {
		goto e
	}
bb:
	if k != 1 {
		goto f
	}
	if S == 126 {
		goto e
	}
	goto f
aQ:
	l = base.I32_trunc_sat_f64_u(j9)
	goto aR
A:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fF
	Fn9162(m, b+2912, b+432, 267872, 3574536)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aT
aU:
	if bU == 0 {
		goto b
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fJ
	ds = Fn10003(m, b+368)
	a = m.M
	if ds == 0 {
		goto b
	}
	goto aV
aW:
	o = base.I32_trunc_sat_f64_u(kb)
	goto aX
B:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fN
	Fn9162(m, b+2912, b+352, 244960, 3574608)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aZ
a0:
	q = base.I32_trunc_sat_f64_u(kd)
	goto a1
C:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fV
	Fn9162(m, b+2912, b+304, 268080, 3574680)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto a3
a4:
	s = base.I32_trunc_sat_f64_u(kf)
	goto a5
D:
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f3
	Fn9162(m, b+2912, b+240, 307936, 3574752)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto a7
a8:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aX)
	goto a9
aM:
	if ca == 0 {
		goto b
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g9
	dX = Fn10003(m, b+1920)
	a = m.M
	if dX == 0 {
		goto b
	}
	goto aN
aJ:
	if cb == 0 {
		goto b
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hj
	d0 = Fn10003(m, b+1824)
	a = m.M
	if d0 == 0 {
		goto b
	}
	goto aK
aG:
	if ci == 0 {
		goto b
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hH
	d8 = Fn10003(m, b+1552)
	a = m.M
	if d8 == 0 {
		goto b
	}
	goto aH
Q:
	v = base.I32_trunc_sat_f64_u(ki)
	goto R
m:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ii
	Fn9162(m, b+2912, b+1136, 309016, 3574824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto T
U:
	if ct == 0 {
		goto b
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = im
	eo = Fn10003(m, b+1088)
	a = m.M
	if eo == 0 {
		goto b
	}
	goto V
W:
	x = base.I32_trunc_sat_f64_u(kk)
	goto X
n:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iq
	Fn9162(m, b+2912, b+1072, 245536, 3574896)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto Z
aa:
	z = base.I32_trunc_sat_f64_u(km)
	goto ab
o:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iu
	Fn9162(m, b+2912, b+1040, 244960, 3575040)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto ad
p:
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iA
	ba = 0
	ko = *(*float64)(unsafe.Add(a, uint32(l2)))
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iB == 7 {
		goto bc
	}
	B = ba
bd:
	if B == 0 {
		C = ba
		goto be
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = ey
be:
	if C == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[37])))
	if int32(uint32(aa)>>16) != C {
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bb = c + ez
	bc = aa & 65535
	bd = bc << 3
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iC
	kp = *(*float64)(unsafe.Add(a, uint32(bb+bd+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = kp
bf:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iI
	Fn9870(m, b+3216, b+880, b+864, b+848)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aj
ae:
	if base.I32_wrap_i64(e) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(f) != 126 {
		goto q
	}
	goto p
bc:
	B = base.I32_trunc_sat_f64_u(ko)
	goto bd
E:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iE
	Fn9162(m, b+2912, b+896, 308272, 3575112)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto bf
af:
	D = base.I32_trunc_sat_f64_u(kq)
	goto ag
r:
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iO
	Fn9162(m, b+2912, b+976, 308488, 3575184)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto ai
s:
	if e != 1 {
		goto bg
	}
	if base.F64_eq(f, float64(126)) != 0 {
		goto F
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = ks
	goto c
ak:
	if O == 0 {
		goto t
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iY
	eG = Fn10003(m, b+832)
	a = m.M
	if eG == 0 {
		goto t
	}
	goto s
bh:
	Fn10017(m, 42, 96824)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if base.I32_wrap_i64(O) == 0 {
		goto bh
	}
	cy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cy
	cz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cz
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cz
	Fn9166(m, b+2912, b+816, 135424, b+800, 3575256, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto h
bg:
	if base.I32_wrap_i64(e) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(f) != 126 {
		goto h
	}
	goto F
al:
	F = base.I32_trunc_sat_f64_u(kt)
	goto am
u:
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i8
	Fn9162(m, b+2912, b+784, 278256, 3575328)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto ao
ap:
	H = base.I32_trunc_sat_f64_u(kv)
	goto aq
v:
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jc
	Fn9162(m, b+2912, b+768, 269176, 3575400)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto as
g:
	c2 = float64(146256)
	goto av
at:
	if base.I32_wrap_i64(e) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(f) == 126 {
		goto au
	}
	goto g
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	J = base.I32_trunc_sat_f64_u(kx)
	goto ay
w:
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jF
	Fn9162(m, b+2912, b+576, 268064, 3575688)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto aA
aB:
	L = base.I32_trunc_sat_f64_u(kz)
	goto aC
x:
	jM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jN
	Fn9162(m, b+2912, b+512, 245008, 3575760)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dG, b, dH, dI, i, aK, c, v, dJ, w, af, dK, aL, aM, aN, dL int32
	var dM, d, aO, x, dN, y, ag, dO, aP, aQ, aR, dP, dQ, dR, dS, aS int32
	var z, dT, A, ah, dU, aT, aU, aV, dV, dW, aW, ai, aX, B, dX, dY int32
	var dZ, d0, d1, C, aj, d2, aY, aZ, a0, d3, a1, a2, d4, d5, d6, d7 int32
	var d8, d9, a3, ea, a4, D, eb, E, ak, ec, a5, a6, a7, ed, ee, ef int32
	var eg, a8, eh, ei, ej, ek, el, em, en, a9, F, eo, G, al, ep, ba int32
	var bb, bc, eq, er, H, I, bd, es, be, bf, et, eu, bg, bh, J, ev int32
	var bi, ew, ex, bj, K, ey, L, am, ez, bk, bl, bm, eA, eB, bn, eC int32
	var eD, eE, N, eF, bo, eG, eH, bp, O, eI, P, an, eJ, bq, br, bs int32
	var eK, eL, bt, eM, eN, eO, Q, eP, bu, eQ, eR, bv, R, eS, S, ao int32
	var eT, bw, bx, by, eU, eV, bz, eW, eX, eY, bA, bB, eZ, e0, bC, T int32
	var e1, U, ap, e2, bD, bE, bF, e3, bG, bH, e4, e5, e6, e7, e8, bI int32
	var e9, fa, fb, bJ, V, fc, W, aq, fd, bK, bL, bM, fe, ff, bN, X int32
	var fg, Y, ar, fh, bO, bP, bQ, fi, Z, fj, bR, bS, q, bT, fk, fl int32
	var fm, fn, as, fo, fp, fq, bU, fr, fs, bV, ft, fu, bW, bX, fv, fw int32
	var fx, fy, fz, fA, bY, bZ, fB, fC, fD, fE, fF int32
	var e, fG, fH, fI, fJ, b0, b1, fK, at, fL, fM, fN, fO, b2, b3, b4 int64
	var fP, b5, fQ, fR, b6, b7, fS, fT, fU, fV, au, fW, fX, fY, av, fZ int64
	var b8, b9, j, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ca, ge, gf, gg, gh, gi, gj, k, cb, gk, gl, aw, ax, gm, gn int64
	var gp, gq, cc, cd, ce, gr, gs, gt, cf, gu, ay, cg, ch, ci, cj, gv int64
	var gw, gx, gy, gz, gA, az, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, aA, aB, ck, gT, gU, gV, gW, gX int64
	var cl, gY, cm, gZ, g0, g1, cn, g2, g3, co, cp, n, cq, cr, g4, cs int64
	var g5, g6, g7, g8, g9, ha, hb, hc, ct, cu, cv, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, cw, l, cx, cy, hp, cz, hq, hr, hs int64
	var ht, hu, hv, hw, hx, cA, cB, cC, hy, cD, cE, cF, cG, hz, hA, hB int64
	var hC, hD, hE, f, hF, hG, hH, cH, hI, hJ, hK, hL, hM, hN, hO, hP int64
	var cI, cJ, cK, hQ, cL, cM, cN, cO, hR, hS, hT, hU, hV, hW, cP, aa int64
	var hX, hY, hZ, cQ, h0, h1, cR, h2, h3, h4, h5, h6, h7, h8, h9, cS int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, cT, im, aC, cU, cV int64
	var cW, in, io, ip, iq, ir, is, cX, cY, cZ, it, iu, iv, iw, ix, iy int64
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, c0, iL, iM, iN int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, c1, c2, iZ, i0, aD int64
	var i1, i2, i3, c3, i4, i5, i6, c4, c5, i7, i8, i9, ja, jb, jc, c6 int64
	var s, aE, ab, c7, jd, je, jf, c8, c9, jg, jh, ji, jj, jk, jl, da int64
	var jm, jn, jo, jp, db, dc, dd, jq, de, df, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, dg, jJ, dh, di int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int64
	var jW, jX, jY, jZ, j0, j1, dj, j2, j3, j4, j5, j6, j7, dk, t, g float64
	var j8, j9, ka, kb, ac, kc, o, dl, dm, dn, do, dp, aF, aG, kd, ke float64
	var kf, kg, kh, ki, dq, kj, kk, kl, km, kn, ko, kp, kq, kr, dr, ds float64
	var aH, dt, r, du, dv, ks, kt, ku, kv, dw, p, dx, dy, kw, kx, ky float64
	var h, dz, dA, kz, kA, kB, kC, dB, dC, dD, kD, kE, kF, kG, kH, kI float64
	var dE, kJ, kK, kL, kM, kN, kO, kP, kQ, aI, kR, kS, u, aJ, ad, ae float64
	var kT, kU, kV, dF, kW, kX, kY float64
	_, _ = d9, ea
	dG = m.G0
	b = dG - 4480
	m.G0 = b
	if 33030144 <= uint32(b+2416) {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dH-(b+2416)) < 131073 {
		goto m
	}
	Fn8678(m, b+2416)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e
	i = Fn10114(m, l1, 3)
	a = m.M
	aK = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jW = *(*float64)(unsafe.Add(a, uint32(l2)))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fG == 7 {
		goto ad
	}
	v = aK
ae:
	if v == 0 {
		w = aK
		goto af
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dJ
af:
	if w == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[38])))
	if int32(uint32(af)>>16) != w {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aL = c + dK
	aM = af & 65535
	aN = aM << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fH
	jX = *(*float64)(unsafe.Add(a, uint32(aL+aN+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jX
ag:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b0
	Fn10157(m, b+2368, b+1776, 262944, 3046776)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	d = c + i
	at = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fK
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = at
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto ah
	}
	Fn10056(m, i)
	a = m.M
ah:
	aO = 0
	jZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto ai
	}
	x = aO
aj:
	if x == 0 {
		y = aO
		goto ak
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dN
ak:
	if y == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[41])))
	if int32(uint32(ag)>>16) != y {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aP = c + dO
	aQ = ag & 65535
	aR = aQ << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fM
	j0 = *(*float64)(unsafe.Add(a, uint32(aP+aR+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j0
al:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b2
	Fn10157(m, b+4464, b+1744, 128016, 3046920)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b4
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fP
	if b4 != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dj = base.F64_add(j1, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = dj
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(dR)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dj
p:
	aS = 0
	j3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fS == 7 {
		goto an
	}
	z = aS
ao:
	if z == 0 {
		A = aS
		goto ap
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dT
ap:
	if A == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[42])))
	if int32(uint32(ah)>>16) != A {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aT = c + dU
	aU = ah & 65535
	aV = aU << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fT
	j4 = *(*float64)(unsafe.Add(a, uint32(aT+aV+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j4
aq:
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = au
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fW
	if au == 0 {
		goto r
	}
	if au != 7 {
		goto ar
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(j5) == 0 {
		goto r
	}
ar:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fY
	Fn10157(m, b+4464, b+1680, 125312, 3047064)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = av
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fZ
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = j6
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto as
	}
	Fn10056(m, i)
	a = m.M
as:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = b8 & 4294967295
	j7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = base.I32_trunc_sat_f64_u(j7)
	if b8 == 7 {
		goto at
	}
	ai = 0
au:
	aX = c + ai
	dk = float64(0)
	B = 1
	t = dk
	j = 0
	g = dk
g:
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f0
	j8 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = j8
	if b9 != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	dX = *(*int32)(unsafe.Add(a, uint32(c+aW)))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(dX)
aw:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if f5 != 1 {
		goto s
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if f6 != 1 {
		goto s
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ge(j9, ka) == 0 {
		goto t
	}
ax:
	jD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jG
	Fn10155(m, b+2320, b+1616, 245448, 3047136, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(bY)
	bZ = c + bY
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(bZ)+144)))
	kY = *(*float64)(unsafe.Add(a, uint32(bZ)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dg
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jJ
	Fn10157(m, b+2256, b+1600, 238184, 3047208)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dh
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = di
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = di
	Fn5576(m, b+2240, fC, b+1584, b+1568)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jO
	Fn9876(m, b+2064, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jV
	Fn10015(m, b+1488)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ad:
	v = base.I32_trunc_sat_f64_u(jW)
	goto ae
n:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fJ
	Fn9162(m, b+4464, b+1792, 245536, 3046704)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ag
ai:
	x = base.I32_trunc_sat_f64_u(jZ)
	goto aj
o:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fO
	Fn9162(m, b+4464, b+1760, 245536, 3046848)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto al
am:
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b5
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fR
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b5
	Fn9558(m, b+2352, b+1728, b+1712)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = j2
	if uint32(base.I32_wrap_i64(b7)) < 3 {
		goto p
	}
	Fn10056(m, i)
	a = m.M
	goto p
an:
	z = base.I32_trunc_sat_f64_u(j3)
	goto ao
q:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fV
	Fn9162(m, b+4464, b+1696, 245536, 3046992)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto aq
u:
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jp
	Fn10155(m, b+4464, b+1392, 245448, 3047640, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bW)
	bX = c + bW
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+144)))
	kX = *(*float64)(unsafe.Add(a, uint32(bX)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dd
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jq
	Fn10157(m, b+2288, b+1376, 238184, 3047712)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	de = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = de
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = df
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = df
	Fn5576(m, b+2256, fw, b+1360, b+1344)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jv
	Fn9876(m, b+2032, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jC
	Fn10015(m, b+1264)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96968)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ai = aW
	goto au
av:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f2
	Fn9872(m, b+4464, b+1664)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f4
	goto aw
t:
	if ai != 0 {
		goto ay
	}
	C = 0
az:
	if C == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+3047568+C<<2&28)))
	if int32(uint32(aj)>>16) != C {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = c + d2
	aZ = aj & 65535
	a0 = aZ << 3
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gb
	kb = *(*float64)(unsafe.Add(a, uint32(aY+a0+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kb
aA:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ca
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ge
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ac = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(a1) & 255
	if base.I32_wrap_i64(ca) != 195 {
		goto c
	}
	if a1&255 != 1 {
		goto c
	}
	if base.F64_ge(ac, float64(0)) == 0 {
		goto c
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	a2 = c + base.I32_trunc_sat_f64_u(kc)
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(ac, base.F64_convert_i32_s(d4)) == 0 {
		goto c
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(ac))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(d5)
aB:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gj
	k = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	o = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	Fn5584(m, b+4464, b+1424)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if 1 < uint64(cb+-1) {
		goto aC
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) != 1 {
		goto h
	}
	goto u
s:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ga
	dZ = Fn10149(m, b+1648, b+1632)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if uint32(dZ) <= 1 {
		goto ax
	}
	goto t
ay:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+6)))
	C = d1
	goto az
v:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gd
	Fn9162(m, b+4464, b+1472, 45304, 3047568)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aA
c:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gi
	Fn9869(m, b+2336, b+1456, b+1440)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aB
h:
	dn = float64(0)
	if (B|(base.F64_gt(t, dn)|base.F64_lt(t, dn)^-1))&1 != 0 {
		goto aD
	}
	ad = float64(0)
	ab = j
	ae = g
aE:
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jd
	Fn9067(m, b+2384, b+48)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jf
	fp = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if fp != 4 {
		goto aF
	}
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c8
	c9 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	Fn9085(m, b+2320, b+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	bU = base.B2i32(jg == 1)
aG:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if jh != 1 {
		goto w
	}
	if bU == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	dF = base.F64_add(kU, kV)
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = dF
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(fr)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dF
	B = 0
	t = ad
	j = ab
	g = ae
	goto g
aC:
	if cb == 0 {
		goto h
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gl
	d8 = Fn10003(m, b+1408)
	a = m.M
	if d8 != 0 {
		goto u
	}
	goto h
aD:
	d9 = base.B2i32(k != 1)
	if k != 1 {
		goto aH
	}
	if base.F64_ne(o, float64(91)) != 0 {
		goto aI
	}
	ax = 2
	aG = float64(1)
x:
	as = base.F64_eq(o, float64(92))
	aE = ax
	aJ = aG
y:
	ad = base.F64_convert_i32_u(as)
	ab = aE
	ae = aJ
	goto aE
d:
	if base.I32_wrap_i64(k) != 1 {
		as = 0
		aE = s
		aJ = u
		goto y
	}
	as = base.B2i32(base.I32_trunc_sat_f64_u(o) == 92)
	aE = s
	aJ = u
	goto y
z:
	a4 = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gm == 7 {
		goto aJ
	}
	D = a4
aK:
	if D == 0 {
		E = a4
		goto aL
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eb
aL:
	if E == 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[43])))
	if int32(uint32(ak)>>16) != E {
		goto A
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a5 = c + ec
	a6 = ak & 65535
	a7 = a6 << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gn
	ke = *(*float64)(unsafe.Add(a, uint32(a5+a7+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ke
aM:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cd
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kf = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ce
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gt
	Fn9874(m, b+2224, b+1232, b+1216, b+1200)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kg = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cf
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gu
	Fn9067(m, b+4464, b+1184)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ay
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ay
	if base.I32_wrap_i64(ay) != 4 {
		goto aN
	}
	ch = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ci
	Fn9085(m, b+4464, b+1168)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cj
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gv
	a8 = base.B2i32(cj == 1)
aO:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if gw != 1 {
		goto B
	}
	if a8 == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	dq = base.F64_add(kh, ki)
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = dq
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(eh)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dq
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 0
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
aP:
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gC
	kk = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = kk
	if b9 != 72 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	kl = *(*float64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kl))))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(ek)
aR:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if gH != 1 {
		goto D
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if gI != 1 {
		goto D
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_lt(km, kn) != 0 {
		goto E
	}
e:
	bJ = 0
	kM = *(*float64)(unsafe.Add(a, uint32(l2)))
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iH == 7 {
		goto aS
	}
	V = bJ
aT:
	if V == 0 {
		W = bJ
		goto aU
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = fc
aU:
	if W == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[44])))
	if int32(uint32(aq)>>16) != W {
		goto F
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bK = c + fd
	bL = aq & 65535
	bM = bL << 3
	iI = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iI
	kN = *(*float64)(unsafe.Add(a, uint32(bK+bM+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kN
aV:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c0
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iL
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iM
	kO = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = kO
	if base.I32_wrap_i64(c0) == 0 {
		goto aW
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iQ
	Fn9166(m, b+4464, b+416, 125312, b+400, 3048648, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iU
	bN = 0
	kP = *(*float64)(unsafe.Add(a, uint32(l2)))
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iV == 7 {
		goto aX
	}
	X = bN
aY:
	if X == 0 {
		Y = bN
		goto aZ
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = fg
aZ:
	if Y == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[45])))
	if int32(uint32(ar)>>16) != Y {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	bO = c + fh
	bP = ar & 65535
	bQ = bP << 3
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iW
	kQ = *(*float64)(unsafe.Add(a, uint32(bO+bQ+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kQ
a0:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c1
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i0
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if aD&-129 != 67 {
		goto a1
	}
	Z = -32
a2:
	fj = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	if fj != base.I32_trunc_sat_f64_u(aI) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47]))) = 0
a3:
	bR = Z + 4
	if bR != 0 {
		Z = bR
		goto a2
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = aI
	bS = 2
	Fn9120(m, b+4464, bS)
	a = m.M
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i2
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	q = c + base.I32_trunc_sat_f64_u(kR)
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = kS
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(i3)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = aI
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if bT != 0 {
		goto a4
	}
	fk = Fn10115(m, 265944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(fk)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i6
	Fn9394(m, b+4464, b+368, 2211936, b+352)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
a5:
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c4
	c5 = 4639094644284588032
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c5
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c4
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i9
	Fn9876(m, b+4464, b+336, b+320, b+304, b+288)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	m.G0 = b + 4480
	return
H:
	if k != 1 {
		s = aw
		u = aF
		goto d
	}
	ax = aw
	aG = aF
	goto x
I:
	if j == 0 {
		goto z
	}
	dp = float64(0)
	if base.F64_gt(g, dp)|base.F64_lt(g, dp) != 1 {
		goto z
	}
	aw = j
	aF = g
	goto H
i:
	if base.I32_wrap_i64(k) != 1 {
		s = j
		u = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(o) != 47 {
		s = j
		u = g
		goto d
	}
	goto I
J:
	if base.F64_eq(o, float64(47)) != 0 {
		goto I
	}
	ax = j
	aG = g
	goto x
K:
	if j == 0 {
		goto L
	}
	do = float64(0)
	if base.F64_gt(g, do)|base.F64_lt(g, do) == 0 {
		goto L
	}
	aw = 2
	aF = float64(0)
	goto H
M:
	if base.I32_wrap_i64(k) != 1 {
		goto i
	}
	if a3 != 93 {
		goto i
	}
	goto K
aI:
	if base.F64_eq(o, float64(93)) != 0 {
		goto K
	}
	goto J
aH:
	a3 = base.I32_trunc_sat_f64_u(o)
	ea = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto M
	}
	if a3 != 91 {
		goto M
	}
	s = 2
	u = float64(1)
	goto d
L:
	if k != 1 {
		goto i
	}
	goto J
aJ:
	D = base.I32_trunc_sat_f64_u(kd)
	goto aK
A:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gq
	Fn9162(m, b+4464, b+1248, 45304, 3047784)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4607182418800017408
	a8 = 1
	goto aO
B:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gA
	Fn9558(m, b+4464, b+1152, b+1136)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = az
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gB
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = kj
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto C
	}
	Fn10056(m, i)
	a = m.M
	goto C
aQ:
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gE
	Fn9872(m, b+4464, b+1120)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gG
	goto aR
E:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gO
	a9 = 0
	ko = *(*float64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gP == 7 {
		goto a6
	}
	F = a9
a7:
	if F == 0 {
		G = a9
		goto a8
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eo
a8:
	if G == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+3047856+G<<2&28)))
	if int32(uint32(al)>>16) != G {
		goto N
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	ba = c + ep
	bb = al & 65535
	bc = bb << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gQ
	kp = *(*float64)(unsafe.Add(a, uint32(ba+bc+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kp
a9:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aA
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ck
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gT
	Fn9870(m, b+2192, b+1056, b+1040, b+1024)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	H = Fn10049(m, ej, 72)
	a = m.M
	I = c + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + 16
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gX
	Fn10109(m, H, bd, b+1008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(H)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cl
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gY
	Fn9495(m, b+2176, b+992)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(be)
	bf = c + be
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+720)))
	kr = *(*float64)(unsafe.Add(a, uint32(bf)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cm
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g1
	Fn9886(m, b+1968, b+976, b+960)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(cn+-1) {
		goto ba
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(bA)
	bB = c + bA
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(bB)+736)))
	kC = *(*float64)(unsafe.Add(a, uint32(bB)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kC
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hZ
	Fn9870(m, b+1872, b+496, b+480, b+464)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(cQ+-1) {
		goto bb
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) != 1 {
		goto j
	}
k:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h3
	bC = 0
	kD = *(*float64)(unsafe.Add(a, uint32(l2)))
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h4 == 7 {
		goto bc
	}
	T = bC
bd:
	if T == 0 {
		U = bC
		goto be
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = e1
be:
	if U == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+3048432+U<<2&28)))
	if int32(uint32(ap)>>16) != U {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bD = c + e2
	bE = ap & 65535
	bF = bE << 3
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = h5
	kE = *(*float64)(unsafe.Add(a, uint32(bD+bF+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kE
bf:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(bG)
	bH = c + bG
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+144)))
	kF = *(*float64)(unsafe.Add(a, uint32(bH)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ia
	Fn10157(m, b+2144, b+256, 236112, 3048504)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ic
	Fn5589(m, b+2112, i)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	Fn9876(m, b+4464, b+240, b+224, b+208, b+192)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
f:
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	im = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = im
	Fn9067(m, b+4464, b+176)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aC
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aC
	if base.I32_wrap_i64(aC) != 4 {
		goto bg
	}
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cV
	cW = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	Fn9085(m, b+2288, b+160)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	bI = base.B2i32(in == 1)
bh:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if io != 1 {
		goto R
	}
	if bI == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	kH = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	dE = base.F64_add(kH, kI)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = dE
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e9)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dE
S:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if cZ&4294967167 != 67 {
		goto bi
	}
	if cY&4294967167 != 67 {
		goto l
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	Fn10122(m, b+4464, b+80, b+64)
	a = m.M
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iy
T:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iG
	goto aP
D:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gM
	em = Fn10149(m, b+1104, b+1088)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != -1 {
		goto e
	}
	goto E
a6:
	F = base.I32_trunc_sat_f64_u(ko)
	goto a7
N:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gS
	Fn9162(m, b+4464, b+1072, 264936, 3047856)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto a9
O:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	co = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if co != 1 {
		goto bj
	}
	if base.F64_eq(aH, float64(118)) != 0 {
		goto U
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_eq(aH, float64(117)) != 0 {
		l = cp
		p = dt
		goto V
	}
	f = cp
	h = dt
b:
	if f&-129 != 67 {
		goto bk
	}
	Q = -32
bl:
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	if eP != base.I32_trunc_sat_f64_u(h) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47]))) = 0
bm:
	bu = Q + 4
	if bu != 0 {
		Q = bu
		goto bl
	}
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hH
	Fn9889(m, b+1888, b+640, b+624)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(cH+-1) {
		goto bn
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto W
	}
	goto f
ba:
	if cn == 0 {
		goto P
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g3
	eu = Fn10003(m, b+944)
	a = m.M
	if eu == 0 {
		goto P
	}
	goto O
V:
	if l&-129 != 67 {
		goto bo
	}
	N = -32
bp:
	eF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	if eF != base.I32_trunc_sat_f64_u(p) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47]))) = 0
bq:
	bo = N + 4
	if bo != 0 {
		N = bo
		goto bp
	}
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	cx = 4688312358156632064
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cx
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hp
	Fn9889(m, b+1920, b+928, b+912)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(cz+-1) {
		goto br
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto X
	}
	f = l
	h = p
	goto b
Y:
	if bh == 1 {
		goto bs
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	f = ho
	h = kv
	goto b
U:
	r = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if n&-129 != 67 {
		goto bt
	}
	J = -32
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	if ev != base.I32_trunc_sat_f64_u(r) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[47]))) = 0
bv:
	bi = J + 4
	if bi != 0 {
		J = bi
		goto bu
	}
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = n
	cq = 4688312220717678592
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g4
	Fn9889(m, b+1952, b+784, b+768)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(cs+-1) {
		goto bw
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto Z
	}
	f = n
	h = r
	goto b
bj:
	bg = base.I32_trunc_sat_f64_u(aH)
	bh = base.I32_wrap_i64(co)
	if bh != 1 {
		goto Y
	}
	if bg != 118 {
		goto Y
	}
	goto U
Z:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g8
	bj = 0
	ks = *(*float64)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g9 == 7 {
		goto bx
	}
	K = bj
by:
	if K == 0 {
		L = bj
		goto bz
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = ey
bz:
	if L == 0 {
		goto aa
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+3047928+L<<2&28)))
	if int32(uint32(am)>>16) != L {
		goto aa
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bk = c + ez
	bl = am & 65535
	bm = bl << 3
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ha
	kt = *(*float64)(unsafe.Add(a, uint32(bk+bm+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kt
bA:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ct
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = c + eB
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+144)))
	ku = *(*float64)(unsafe.Add(a, uint32(bn)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cv
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hd
	Fn10157(m, b+2160, b+720, 235400, 3048000)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hf
	Fn5589(m, b+2128, i)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hi
	Fn9876(m, b+4464, b+704, b+688, b+672, b+656)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	f = n
	h = r
	goto b
bw:
	if cs == 0 {
		f = n
		h = r
		goto b
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g6
	ex = Fn10003(m, b+752)
	a = m.M
	if ex == 0 {
		f = n
		h = r
		goto b
	}
	goto Z
bx:
	K = base.I32_trunc_sat_f64_u(ks)
	goto by
aa:
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hc
	Fn9162(m, b+4464, b+736, 245448, 3047928)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto bA
bs:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if bg != 117 {
		f = cw
		h = dw
		goto b
	}
	l = cw
	p = dw
	goto V
X:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ht
	bp = 0
	kw = *(*float64)(unsafe.Add(a, uint32(l2)))
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hu == 7 {
		goto bB
	}
	O = bp
bC:
	if O == 0 {
		P = bp
		goto bD
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = eI
bD:
	if P == 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+3048072+P<<2&28)))
	if int32(uint32(an)>>16) != P {
		goto ab
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bq = c + eJ
	br = an & 65535
	bs = br << 3
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hv
	kx = *(*float64)(unsafe.Add(a, uint32(bq+bs+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kx
bE:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cA
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = c + eL
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+144)))
	ky = *(*float64)(unsafe.Add(a, uint32(bt)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cC
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hy
	Fn10157(m, b+4464, b+864, 235400, 3048144)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cD
	Fn5589(m, b+4464, i)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cG
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cF
	Fn9876(m, b+4464, b+848, b+832, b+816, b+800)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	f = l
	h = p
	goto b
br:
	if cz == 0 {
		f = l
		h = p
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hr
	eH = Fn10003(m, b+896)
	a = m.M
	if eH == 0 {
		f = l
		h = p
		goto b
	}
	goto X
bB:
	O = base.I32_trunc_sat_f64_u(kw)
	goto bC
ab:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hx
	Fn9162(m, b+4464, b+880, 245448, 3048072)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bE
W:
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hL
	bv = 0
	kz = *(*float64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hM == 7 {
		goto bF
	}
	R = bv
bG:
	if R == 0 {
		S = bv
		goto bH
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = eS
bH:
	if S == 0 {
		goto ac
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+3048216+S<<2&28)))
	if int32(uint32(ao)>>16) != S {
		goto ac
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bw = c + eT
	bx = ao & 65535
	by = bx << 3
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hN
	kA = *(*float64)(unsafe.Add(a, uint32(bw+by+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kA
bI:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cI
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = c + eV
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+144)))
	kB = *(*float64)(unsafe.Add(a, uint32(bz)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hQ
	Fn10157(m, b+4464, b+576, 234800, 3048288)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cL
	Fn5589(m, b+4464, i)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cO
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cN
	Fn9876(m, b+4464, b+560, b+544, b+528, b+512)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto f
bn:
	if cH == 0 {
		goto f
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hJ
	eR = Fn10003(m, b+608)
	a = m.M
	if eR == 0 {
		goto f
	}
	goto W
bF:
	R = base.I32_trunc_sat_f64_u(kz)
	goto bG
ac:
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hP
	Fn9162(m, b+4464, b+592, 245448, 3048216)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto bI
j:
	dD = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if cR != 1 {
		goto bJ
	}
	if base.F64_ne(dD, float64(92)) != 0 {
		goto e
	}
	goto k
bb:
	if cQ == 0 {
		goto j
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h1
	e0 = Fn10003(m, b+448)
	a = m.M
	if e0 != 0 {
		goto k
	}
	goto j
bJ:
	if base.I32_wrap_i64(cR) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(dD) != 92 {
		goto e
	}
	goto k
bc:
	T = base.I32_trunc_sat_f64_u(kD)
	goto bd
Q:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h7
	Fn9162(m, b+4464, b+272, 245448, 3048432)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bf
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4607182418800017408
	bI = 1
	goto bh
R:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = is
	Fn9558(m, b+2272, b+144, b+128)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(cX)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = kJ
	if uint32(base.I32_wrap_i64(cX)) < 3 {
		goto S
	}
	Fn10056(m, i)
	a = m.M
	goto S
l:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iC
	Fn9559(m, b+4464, b+112, b+96)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iE
	goto T
bi:
	if cZ != 1 {
		goto l
	}
	if cY != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_add(kK, kL)
	goto T
aS:
	V = base.I32_trunc_sat_f64_u(kM)
	goto aT
F:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iK
	Fn9162(m, b+4464, b+432, 245536, 3048576)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto aV
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	X = base.I32_trunc_sat_f64_u(kP)
	goto aY
G:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iY
	Fn9162(m, b+4464, b+384, 264992, 3048720)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto a0
a4:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bT)
	goto a5
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4607182418800017408
	bU = 1
	goto aG
w:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b))) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jl
	Fn9558(m, b+2304, b+16, b)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	da = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(da)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = kW
	bV = 0
	if uint32(base.I32_wrap_i64(da)) < 3 {
		B = bV
		t = ad
		j = ab
		g = ae
		goto g
	}
	Fn10056(m, i)
	a = m.M
	B = bV
	t = ad
	j = ab
	g = ae
	goto g
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var cd, a, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, U int32
	var cr, cs, ct, cu, V, cv, cw, cx, cy, W, X, G, cz, cA, cB, Y int32
	var cC, cD, cE, cF, l, Z, H, cG, cH, cI, aa, cJ, cK, e, cL, d int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, ab, f, ac, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, ad, c4, c5, c6, ae, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, af int32
	var ag, ah, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, n, o, ai, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, p, q, aj, dO, dP int32
	var dQ, ak, al, dR, dS, dT, am, an, dU, dV, dW, ao, j, ap, dX, dY int32
	var dZ, d0 int32
	var c, I, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, aq, el, ar, em, en, eo, ep, eq, er, r int64
	var as, at, es, et, eu, s, ev, ew, ex, ey, ez, eA, t, eB, eC, au int64
	var av, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aw, ax, eM, eN, J, ay int64
	var az, h, aA, aB, eO, aC, eP, aD, aE, aF, aG, eQ, eR, aH, eS, aI int64
	var i, aJ, aK, eT, aL, eU, aM, aN, aO, aP, eV, eW, aQ, aR, aS, eX int64
	var u, eY, eZ, e0, e1, aT, e2, aU, e3, v, aV, aW, e4, e5, w, aX int64
	var aY, e6, e7, e8, e9, fa, fb, aZ, fc, a0, fd, fe, a1, a2, ff, a3 int64
	var a4, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, a5 int64
	var fu, fv, fw, x, fx, fy, fz, fA, fB, fC, fD, fE, a6, fF, fG, a7 int64
	var fH, K, L, y, fI, fJ, a8, fK, a9, ba, z, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, bb, bc, k, bd, be, bf, bg, fT, fU, fV, fW, fX, A int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, bh, f8, f9, bi, bj, bk int64
	var ga, gb, gc, gd, ge, gf, gg, bl, bm, bn, bo, gh, gi, gj, gk, gl int64
	var gm, B, gn, gp, gq, gr, gs, gt, gu, gv, bp, gw, gx, gy, gz, gA int64
	var gB, bq, br, bs, gC, N, O, gD, bt, gE, bu, bv, bw, bx, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, by, bz, gP, gQ, gR, gS, gT, gU int64
	var bA, gV, P, Q, C, gW, gX, bB, gY, gZ, bC, g0, g1, g2, g3, bD int64
	var bE, g4, g5, g6, g7, g8, bF, bG, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, bH, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var bI, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, bJ int64
	var bK, bL, bM, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, bN, h0, h1, h2, h3, h4, bO, bP, bQ, bR, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, D, bS, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int64
	var E, bT, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bU int64
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, bV, bW, bX, R, S, i2, T, i3, F, bY, i4, i5, i6 float64
	var i7, i8, g, i9, ja, jb, jc, jd, je, jf, jg, jh, bZ, b0, ji, jj float64
	var jk, jl, b1, b2, jm, b3, b4, jn, jo, jp, jq, b5, b6, b7, b8, jr float64
	var js, b9, ca, jt, cb, cc, ju, jv, jw float64
	cd = m.G0
	a = cd - 5648
	m.G0 = a
	if 33030144 <= uint32(a+3600) {
		goto l
	}
	ce = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ce-(a+3600)) < 131073 {
		goto l
	}
	Fn8678(m, a+3600)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	I = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = I
	d1 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = d1
	if I == c {
		goto m
	}
	if I != 7 {
		goto A
	}
	iZ = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	if base.I32_trunc_sat_f64_u(iZ) == 0 {
		goto m
	}
A:
	d2 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = d3
	Fn10157(m, a+3552, a+2480, 225600, 4312032)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = d7
	Fn10157(m, a+3520, a+2464, 124552, 4312104)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eb
	Fn10157(m, a+3488, a+2448, 478024, 4312176)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ef
	Fn10157(m, a+2976, a+2432, 263320, 4312248)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eg = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2984)))
	i0 = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	eh = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ei
	Fn10157(m, a+3472, a+2416, 478048, 4312320)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ek
	Fn10157(m, a+3440, a+2400, 473040, 4312392)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aq
	el = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = el
	if aq != 0 {
		goto n
	}
	i1 = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	if base.I32_trunc_sat_f64_u(i1) != 0 {
		goto n
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if 1 < uint64(ar+-1) {
		goto B
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		goto f
	}
C:
	bX = float64(282008)
D:
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = 195
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = bX
n:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ep
	Fn10157(m, a+2976, a+2368, 473696, 4312464)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = er
	r = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	R = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	Fn10157(m, a+2976, a+2352, 473088, 4312536)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	as = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if as != 0 {
		t = as
		F = S
		goto o
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		t = 0
		F = S
		goto o
	}
	cq = *(*int32)(unsafe.Add(b, _consts[1]))
	U = cq + l1
	at = int64(*(*uint8)(unsafe.Add(b, uint32(U)+96)))
	i2 = *(*float64)(unsafe.Add(b, uint32(U)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = at
	es = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = es
	Fn10157(m, a+3408, a+2336, 474264, 4312608)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = eu
	if r == 0 {
		goto E
	}
	if r != 7 {
		T = R
		s = r
		goto p
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		T = R
		s = r
		goto p
	}
E:
	T = float64(0)
	s = 2
p:
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = s
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = s
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ez
	Fn9870(m, a+2976, a+2320, a+2304, a+2288)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	i3 = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	t = eA
	F = i3
o:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = eC
	Fn10157(m, a+2976, a+2272, 474344, 4312680)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = au
	bY = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = bY
	if au != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(bY) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = base.F64_convert_i32_u(l1)
	cu = *(*int32)(unsafe.Add(b, _consts[1]))
	V = cu + l1
	av = int64(*(*uint8)(unsafe.Add(b, uint32(V)+96)))
	i4 = *(*float64)(unsafe.Add(b, uint32(V)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = av
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eD
	Fn10157(m, a+3392, a+2256, 474344, 4312752)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = eF
q:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eH
	Fn10157(m, a+3424, a+2240, 473112, 4312824)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eL
	Fn10157(m, a+2976, a+2224, 222304, 4312896)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aw
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eN
	Fn10157(m, a+2976, a+2208, 478064, 4312968)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = J
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ay
	if J != 0 {
		goto r
	}
	i5 = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	if base.I32_trunc_sat_f64_u(i5) != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	i6 = *(*float64)(unsafe.Add(b, uint32(l6)))
	X = base.I32_trunc_sat_f64_u(i6)
	G = W + X
	cz = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cz) < 2 {
		goto F
	}
	cA = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if 1 < uint32(cA) {
		goto G
	}
F:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = az
c:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aB
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = eO
	if base.I32_wrap_i64(aB) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(X)
	aC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aC
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = eP
	Fn9424(m, a+3296, a+2192, 1)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
H:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aD
	Fn10157(m, a+2976, a+2176, 466240, 4313040)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aF
r:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = eR
	Fn10157(m, a+3376, a+2160, 478088, 4313112)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aH
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = eS
	if aH == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(b, _consts[1]))
	e = cF
s:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eW
	Fn10157(m, a+2976, a+2112, 478112, 4313256)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	d = e + l1
	aS = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	i9 = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aS
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eX
	Fn10157(m, a+3216, a+2096, 474096, 4313328)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = u
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = e1
	Fn9870(m, a+2976, a+2080, a+2064, a+2048)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aT
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	e2 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = e2
	ja = *(*float64)(unsafe.Add(b, uint32(d)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = ja
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = g
	aU = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	jb = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aU
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = e3
	Fn10157(m, a+3184, a+2032, 471408, 4313400)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = v
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aW
	e4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = e5
	Fn9870(m, a+3152, a+2016, a+2000, a+1984)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = w
	aX = 4691958201275383808
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aY
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = e9
	Fn9876(m, a+2976, a+1968, a+1952, a+1936, a+1920)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fb
	Fn10157(m, a+2976, a+1904, 214592, 4313472)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aZ
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = fc
	if base.I32_wrap_i64(aZ) == 0 {
		goto J
	}
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a0
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fe
	a1 = 4684026736709468160
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a0
	Fn9166(m, a+3232, a+1888, 139232, a+1872, 4313544, 1)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	a2 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	jc = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = a2
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ff
	Fn10157(m, a+2976, a+1856, 6328, 4313616)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = a3
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	jd = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = F
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = fq
	ab = 5
	Fn9120(m, a+3072, ab)
	b = m.M
	je = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	f = e + base.I32_trunc_sat_f64_u(je)
	jf = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = jf
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = jd
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(fr)
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = F
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(fm)
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(t)
	jg = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	*(*float64)(unsafe.Add(b, uint32(f)+48)) = jg
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(fs)
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*uint8)(unsafe.Add(b, uint32(f)+20)) = uint8(ft)
	jh = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	*(*float64)(unsafe.Add(b, uint32(f)+56)) = jh
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[49])))
	if ac != 0 {
		goto K
	}
	cU = Fn10115(m, 478200)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(cU)
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = a5
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fw
	Fn9394(m, a+2976, a+1840, 2292648, a+1824)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
L:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = x
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = x
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fE
	Fn9933(m, a+3136, a+1808, a+1792, a+1776, a+1760, a+1744)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if 1 < uint64(a6+-1) {
		goto M
	}
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		goto g
	}
t:
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	jj = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a8
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fK
	Fn10157(m, a+2976, a+1648, 6328, 4313760)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ba
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a9
	fL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fQ
	Fn9933(m, a+2976, a+1632, a+1616, a+1600, a+1584, a+1568)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if eg != 2 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(i0) == 0 {
		goto h
	}
N:
	fR = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fS
	Fn10157(m, a+2976, a+1552, 214592, 4313832)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bb
	Fn10157(m, a+2976, a+1536, 132024, 4313904)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = k
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bd
	if k == 0 {
		goto u
	}
	jk = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	ad = base.I32_trunc_sat_f64_u(jk)
	if k != 7 {
		goto O
	}
	if ad == 0 {
		goto u
	}
O:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(b, _consts[50]))
	c6 = Fn10113(m, c5+3979, c4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(c6)
	ae = base.I32_wrap_i64(k)
	if ae == 81 {
		goto P
	}
	if ae != 72 {
		goto Q
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(e+ad)+12))
	if c7 == 0 {
		goto R
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = be
	Fn10157(m, a+2976, a+1376, 266656, 4314120)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	jl = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = jl
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bg
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fX
	Fn9870(m, a+3168, a+1360, a+1344, a+1328)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
S:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = f5
v:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if 1 < uint64(bp+-1) {
		goto T
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto i
	}
h:
	af = 0
	ag = Fn10106(m, af, 2)
	b = m.M
	ah = e + ag
	*(*int32)(unsafe.Add(b, uint32(ah))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	bA = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	jq = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(ag)
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bA
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gV
	Fn10157(m, a+2976, a+944, 473744, 4314624)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = Q
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = P
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gX
	Fn9870(m, a+2704, a+928, a+912, a+896)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if 1 < uint64(bB+-1) {
		goto U
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto w
	}
b:
	hs = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hv
	Fn6213(m, a+2992, l1, a+672, a+656)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	if 1 < uint64(bI+-1) {
		goto V
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto x
	}
d:
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = h4
	jt = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	dP = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jt))+12))
	if dP == 0 {
		goto W
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bO
	Fn10157(m, a+2976, a+416, 111680, 4316496)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bQ
	ak = 0
	al = Fn10106(m, ak, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+al))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 72
	cb = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = cb
	h5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ie
	Fn6214(m, a+2608, l1, a+400, a+384, a+368, a+352, a+336)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ij
	Fn9212(m, a+2976, a+320, a+304)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = cb
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = D
	bS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bS
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = io
	Fn9894(m, a+2976, a+288, a+272, a+256, a+240)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
X:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = iL
	ao = 2
	Fn9120(m, a+2976, ao)
	b = m.M
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iN
	ju = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	j = e + base.I32_trunc_sat_f64_u(ju)
	jv = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = jv
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(iO)
	jw = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = jw
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(iP)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[51])))
	if ap != 0 {
		goto Y
	}
	dX = Fn10115(m, 478592)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(dX)
	bU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bU
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = iS
	Fn9394(m, a+2976, a+48, 2292864, a+32)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
Z:
	dZ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dZ == 0 {
		goto aa
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = iW
	Fn10004(m, l0, a+16, a)
	b = m.M
ab:
	m.G0 = a + 5648
	return
a:
	return
m:
	Fn10017(m, 42, 96968)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = float64(463272)
	goto D
B:
	if ar == 0 {
		goto f
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = en
	cm = Fn10003(m, a+2384)
	b = m.M
	if cm != 0 {
		goto C
	}
	goto f
G:
	cB = *(*int32)(unsafe.Add(b, uint32(G)+4))
	h = *(*int64)(unsafe.Add(b, uint32(W+cB)+8))
	if h == 0 {
		aA = 0
		*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aA
		*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aA
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2976)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Y = a + 2976
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
I:
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	i7 = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	if base.I32_trunc_sat_f64_u(i7) != 0 {
		e = l
		goto s
	}
	i8 = *(*float64)(unsafe.Add(b, uint32(l6)))
	Z = base.I32_trunc_sat_f64_u(i8)
	H = l + Z
	cG = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(cG) < 2 {
		goto ac
	}
	cH = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if 1 < uint32(cH) {
		goto ad
	}
ac:
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aI
e:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aK
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = eT
	if base.I32_wrap_i64(aK) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = base.F64_convert_i32_u(Z)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aL
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eU
	Fn9424(m, a+3264, a+2144, 1)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
ae:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aM
	Fn10157(m, a+2976, a+2128, 466240, 4313184)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aO
	e = l
	goto s
ad:
	cI = *(*int32)(unsafe.Add(b, uint32(H)+4))
	i = *(*int64)(unsafe.Add(b, uint32(l+cI)+8))
	if i == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aJ
		*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aJ
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		aa = a + 2976
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
y:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gv
	goto v
j:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = B
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = B
	Fn9629(m, a+2976, a+1424, a+1408, a+1392)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = gt
	goto y
u:
	Fn10017(m, 42, 97192)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(ac)
	goto L
g:
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	ji = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = ji
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = a7
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fH
	Fn10157(m, a+2976, a+1712, 6328, 4313688)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = L
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = K
	fI = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fJ
	Fn9870(m, a+2976, a+1696, a+1680, a+1664)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto t
M:
	if a6 == 0 {
		goto g
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fG
	cX = Fn10003(m, a+1728)
	b = m.M
	if cX != 0 {
		goto t
	}
	goto g
Q:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bl
	Fn10157(m, a+3104, a+1264, 266656, 6242856)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bn
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gk
	Fn9870(m, a+2976, a+1248, a+1232, a+1216)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gm
	goto v
P:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = f7
	Fn8778(m, a+2768, a+1520)
	b = m.M
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if 1 < uint64(bh+-1) {
		goto af
	}
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto z
	}
	goto j
R:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = A
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = f1
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = A
	Fn9195(m, a+2976, a+1312, a+1296, a+1280)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = f3
	goto S
z:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bi
	Fn10157(m, a+2976, a+1488, 266656, 4314192)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	jm = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = jm
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bk
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ge
	Fn9870(m, a+2976, a+1472, a+1456, a+1440)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = gg
	goto y
af:
	if bh == 0 {
		goto j
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f9
	db = Fn10003(m, a+1504)
	b = m.M
	if db == 0 {
		goto j
	}
	goto z
i:
	gy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gB
	Fn10157(m, a+2976, a+1184, 434816, 4314264)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = br
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(d)+144)))
	jn = *(*float64)(unsafe.Add(b, uint32(d)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bs
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gC
	Fn10157(m, a+2976, a+1168, 128816, 4314336)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = N
	Fn10157(m, a+2976, a+1152, 181432, 4314408)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 37
	jo = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	jp = *(*float64)(unsafe.Add(b, uint32(d)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = gD
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = jo
	bt = int64(*(*uint8)(unsafe.Add(b, uint32(d)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bt
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gE
	Fn10157(m, a+2976, a+1136, 128816, 4314480)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bu
	Fn10157(m, a+3056, a+1120, 181480, 4314552)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bw
	bx = 4688809199973433344
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bw
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gI
	Fn9870(m, a+3040, a+1104, a+1088, a+1072)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gO
	Fn9870(m, a+3024, a+1056, a+1040, a+1024)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = by
	bz = 4683776322936242176
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bz
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	gS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = by
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gR
	Fn9876(m, a+2976, a+1008, a+992, a+976, a+960)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto h
T:
	if bp == 0 {
		goto i
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gx
	dj = Fn10003(m, a+1200)
	b = m.M
	if dj != 0 {
		goto h
	}
	goto i
w:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if 1 < uint64(bC+-1) {
		goto ag
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		goto k
	}
	goto b
U:
	if bB == 0 {
		goto b
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gZ
	du = Fn10003(m, a+880)
	b = m.M
	if du == 0 {
		goto b
	}
	goto w
k:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = g3
	jr = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	dw = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jr))+12))
	if dw == 0 {
		goto ah
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bD
	Fn10157(m, a+2976, a+848, 111680, 4314696)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = g4
	js = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = js
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = g8
	Fn6212(m, a+2976, l1, a+832, a+816)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bG
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bF
	Fn9870(m, a+2976, a+800, a+784, a+768)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = he
	goto b
ag:
	if bC == 0 {
		goto k
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g1
	dv = Fn10003(m, a+864)
	b = m.M
	if dv != 0 {
		goto b
	}
	goto k
ah:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hi
	Fn6212(m, a+2976, l1, a+752, a+736)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = hk
	dB = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	n = Fn10049(m, dB, 72)
	b = m.M
	o = e + n
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = n + 16
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = ai
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hm
	Fn10109(m, n, ai, a+720)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = base.F64_convert_i32_u(n)
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bH
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hp
	Fn9301(m, a+2976, a+704, a+688)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hr
	goto b
ai:
	Fn10017(m, 42, 96824)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hB
	Fn10157(m, a+2976, a+624, 368, 4316208)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = hD
	dG = *(*int32)(unsafe.Add(b, uint32(a)+3272))
	if dG == 0 {
		goto ai
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hH
	Fn9166(m, a+2976, a+608, 473984, a+592, 4316280, 1)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = hJ
	dI = *(*int32)(unsafe.Add(b, uint32(ah)+12))
	if dI == 0 {
		goto aj
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bK
	bL = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bM
	Fn9303(m, a+2976, a+576, a+560, -378767545)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hN
	Fn10157(m, a+3200, a+544, 220888, 4316352)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hT
	Fn9870(m, a+2976, a+528, a+512, a+496)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto d
V:
	if bI == 0 {
		goto d
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hx
	dE = Fn10003(m, a+640)
	b = m.M
	if dE == 0 {
		goto d
	}
	goto x
aj:
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hV
	Fn10157(m, a+2976, a+480, 220888, 4316424)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = hX
	dN = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	p = Fn10049(m, dN, 72)
	b = m.M
	q = e + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	aj = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = aj
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hZ
	Fn10109(m, p, aj, a+464)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(p)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bN
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = h2
	Fn9301(m, a+2976, a+448, a+432)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto d
W:
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4680794722279620608
	am = 0
	an = Fn10106(m, am, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+an))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = 72
	cc = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = cc
	ip = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = iy
	Fn6214(m, a+2544, l1, a+224, a+208, a+192, a+176, a+160)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = iC
	Fn9212(m, a+2976, a+144, a+128)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = cc
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = E
	bT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bT
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = iH
	Fn9894(m, a+2976, a+112, a+96, a+80, a+64)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto X
Y:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(ap)
	goto Z
aa:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(l0))) = iY
	goto ab
}
func Fn8693(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	return a & 65535
}
func Fn9652(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var cy, a, cz, cA, cB, cC, cD, cE, cF, cG, P, cH, cI, cJ, am, d int32
	var Q, R, cK, cL, cM, cN, cO, cP, an, ao, S, K, cQ, cR, cS, cT int32
	var D, ap, cU, L, cV, aq, ar, g, as, T, cW, cX, cY, at, cZ, c0 int32
	var c1, c2, au, av, U, c3, c4, c5, aw, c6, c7, c8, c9, ax, ay, h int32
	var az, V, da, db, dc, aA, dd, de, df, dg, aB, aC, W, dh, di, dj int32
	var aD, dk, dl, dm, dn, do, dp, dq, dr, X, i, Y, aE, j, ds, dt int32
	var du, aF, dv, dw, aG, aH, Z, dx, dy, dz, aI, dA, dB, dC, aJ, k int32
	var dD, dE, dF, aK, dG, dH, aL, aM, aa, dI, dJ, dK, aN, dL, dM, dN int32
	var aO, aP, l, aQ, ab, dO, dP, dQ, aR, dR, dS, dT, dU, E, F, dV int32
	var aS, n, ac, dW, dX, dY, aT, dZ, d0, d1, d2, G, d3, aU, o, ad int32
	var d4, d5, d6, aV, d7, d8, d9, ea, aW, p, aX, ae, eb, ec, ed, aY int32
	var ee, ef, aZ, a0, af, eg, eh, ei, a1, ej, ek, el, ag, em, en, ah int32
	var eo, ep, eq, er, a2, a3, es, N, et, a4 int32
	var c, eu, ev, a5, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, a6, eG int64
	var eH, a7, eI, eJ, a8, a9, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, ba, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, bb, fe, q, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bc, bd, fx, be, fy, fz int64
	var fA, fB, fC, r, bf, bg, fD, fE, fF, fG, bh, bi, fH, fI, fJ, fK int64
	var bj, bk, fL, bl, fM, fN, fO, fP, fQ, fR, fS, bm, fT, s, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, bn, bo int64
	var ga, bp, gb, gc, gd, t, bq, br, ge, gf, gg, gh, bs, bt, gi, gj int64
	var gk, gl, bu, bv, gm, bw, gn, gp, gq, gr, gs, bx, gt, gu, gv, gw int64
	var gx, O, gy, gz, by, bz, bA, bB, u, gA, gB, gC, gD, gE, gF, bC int64
	var bD, gG, bE, gH, gI, gJ, gK, gL, v, bF, bG, gM, gN, gO, gP, bH int64
	var bI, gQ, gR, gS, gT, bJ, bK, gU, bL, gV, gW, gX, gY, gZ, g0, g1 int64
	var w, g2, g3, g4, g5, g6, g7, bM, bN, g8, bO, g9, ha, hb, hc, hd int64
	var x, bP, bQ, he, hf, hg, hh, bR, bS, hi, hj, hk, hl, bT, bU, hm int64
	var bV, hn, ho, hp, hq, hr, hs, y, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, bW, bX, hM, bY, hN int64
	var hO, hP, hQ, hR, bZ, b0, z, hS, hT, hU, hV, hW, hX, ai, hY, hZ int64
	var h0, h1, h2, h3, aj, h4, h5, h6, h7, h8, h9, b1, b2, ia, b3, ib int64
	var ic, id, ie, ig, A, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, b4, b5, iz, b6, iA, iB, iC, iD, iE int64
	var iF, iG, B, iH, iI, iJ, iK, iL, iM, b7, b8, iN, b9, iO, iP, iQ int64
	var iR, iS, C, ca, cb, iT, iU, iV, iW, cc, cd, iX, iY, iZ, i0, ce int64
	var cf, i1, cg, i2, i3, i4, i5, i6, ch, ci, i7, i8, i9, ja, jb, jc int64
	var cj, ck, jd, je, cl, jf, cm, cn, jg, jh, ji, jj, jk, jl, co, cp int64
	var jm, jn, cq, jo, jp, cr, jq, jr, js, jt, cs, ju, ak, ct, jv, jw int64
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, cu int64
	var cv, cw, jH, f, jI, jJ, jK, jL, jM, jN, jO, e, jP, jQ, H, jR float64
	var jS, I, jT, J, jU, jV, jW, jX, jY, jZ, j0, j1, al, j2, cx float64
	_ = dV
	cy = m.G0
	a = cy - 4592
	m.G0 = a
	if 33030144 <= uint32(a+2544) {
		goto N
	}
	cz = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cz-(a+2544)) < 131073 {
		goto N
	}
	Fn8678(m, a+2544)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
N:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 4697521386514546688
	eu = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ev
	Fn10157(m, a+2512, a+1760, 1110664, 6338184)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if 1 < uint64(a5+-1) {
		goto an
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto O
	}
b:
	am = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	Q = Fn10106(m, am, 2)
	b = m.M
	R = d + Q
	*(*int32)(unsafe.Add(b, uint32(R))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(Q)
	f = float64(0)
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = f
	eZ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = e0
	Fn10157(m, a+2224, a+1536, 1110656, 6338328)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ba
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = e1
	if base.I32_wrap_i64(ba) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 1
	jI = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	cL = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jI))))
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(cL)
aq:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if e4 != 1 {
		goto P
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	if e5 != 1 {
		goto P
	}
	jJ = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	jK = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	if base.F64_lt(jJ, jK) != 0 {
		goto Q
	}
ar:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gx
	Fn9767(m, a+2224, a+1472)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = O
	gy = *(*int64)(unsafe.Add(b, _consts[52]))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gy
	gz = *(*int64)(unsafe.Add(b, _consts[53]))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gz
	Fn9881(m, a+2224, a+1456, a+1440)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = by
	Fn10157(m, a+2224, a+1424, 1110416, 6338544)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bA
	dr = *(*int32)(unsafe.Add(b, uint32(R)))
	if dr == 0 {
		goto as
	}
	e = float64(0)
	X = Q
	i = R
at:
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = e
	Y = base.F64_gt(e, float64(-1)) & base.F64_lt(e, float64(4.294967296e+09))
	if Y != 1 {
		goto au
	}
	j = base.I32_trunc_sat_f64_u(e)
av:
	if 2147483646 < uint32(j) {
		goto R
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto R
	}
	ds = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(ds) <= uint32(j) {
		goto c
	}
	dt = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(dt) <= uint32(j) {
		goto c
	}
	du = *(*int32)(unsafe.Add(b, uint32(i)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+du+j<<3)))
	if u == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(u) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = u
d:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bD
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gG
	if base.I32_wrap_i64(bD) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(X)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bE
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gH
	Fn9424(m, a+2224, a+1376, j)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gJ
ax:
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gL
ay:
	aG = *(*int32)(unsafe.Add(b, uint32(a)+2488))
	if aG != 72 {
		goto az
	}
	jP = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	aH = base.I32_trunc_sat_f64_u(jP)
	Z = d + aH
	dx = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(dx) < 2 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(dy) <= 1 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+dz)+8))
	if v == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(v) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = v
f:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bK
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gU
	if base.I32_wrap_i64(bK) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(aH)
	bL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bL
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gV
	Fn9424(m, a+2224, a+1296, 1)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gX
aB:
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gZ
S:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = e
	if Y == 0 {
		goto aC
	}
	k = base.I32_trunc_sat_f64_u(e)
aD:
	if 2147483646 < uint32(k) {
		goto T
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto T
	}
	dD = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(dD) <= uint32(k) {
		goto g
	}
	dE = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(dE) <= uint32(k) {
		goto g
	}
	dF = *(*int32)(unsafe.Add(b, uint32(i)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+dF+k<<3)))
	if w == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(w) {
		goto aE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = w
h:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bN
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = g8
	if base.I32_wrap_i64(bN) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(X)
	bO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bO
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = g9
	Fn9424(m, a+2224, a+1248, k)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hb
aF:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hd
aG:
	aL = *(*int32)(unsafe.Add(b, uint32(a)+2488))
	if aL != 72 {
		goto aH
	}
	jQ = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	aM = base.I32_trunc_sat_f64_u(jQ)
	aa = d + aM
	dI = *(*int32)(unsafe.Add(b, uint32(aa)))
	if dI == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if dJ == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+dK)))
	if x == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(x) {
		goto aI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = x
j:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bU
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hm
	if base.I32_wrap_i64(bU) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(aM)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bV
	hn = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = hn
	Fn9424(m, a+2224, a+1168, 0)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hp
aJ:
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hr
U:
	aO = *(*int32)(unsafe.Add(b, uint32(a)+2296))
	if aO != 72 {
		goto aK
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if hs != 1 {
		goto k
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto V
	}
	l = base.I32_trunc_sat_f64_u(H)
aL:
	if 2147483646 < uint32(l) {
		goto W
	}
	if base.F64_ne(H, base.F64_convert_i32_u(l)) != 0 {
		goto W
	}
	jR = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	aQ = base.I32_trunc_sat_f64_u(jR)
	ab = d + aQ
	dO = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(dO) <= uint32(l) {
		goto l
	}
	dP = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(dP) <= uint32(l) {
		goto l
	}
	dQ = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+dQ+l<<3)))
	if y == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(y) {
		goto aM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = y
m:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bX
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hM
	if base.I32_wrap_i64(bX) != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(aQ)
	bY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bY
	hN = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hN
	Fn9424(m, a+2224, a+1056, l)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hP
aN:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hR
n:
	jS = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	E = base.I32_trunc_sat_f64_u(jS)
	bZ = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2456)))
	if bZ != 0 {
		goto aO
	}
	if E == 0 {
		goto X
	}
aO:
	F = base.I32_wrap_i64(bZ)
	dV = base.B2i32(F != 72)
	if F != 72 {
		goto aP
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if b0 != 1 {
		aj = b0
		goto o
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	n = base.I32_trunc_sat_f64_u(I)
aQ:
	if 2147483646 < uint32(n) {
		goto Z
	}
	if base.F64_ne(I, base.F64_convert_i32_u(n)) != 0 {
		goto Z
	}
	ac = d + E
	dW = *(*int32)(unsafe.Add(b, uint32(ac)))
	if uint32(dW) <= uint32(n) {
		goto p
	}
	dX = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(dX) <= uint32(n) {
		goto p
	}
	dY = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+dY+n<<3)))
	if z == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(z) {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = z
q:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = b2
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ia
	if base.I32_wrap_i64(b2) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(E)
	b3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b3
	ib = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ib
	Fn9424(m, a+2224, a+944, n)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = id
aS:
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ig
	G = 1
r:
	d3 = *(*int32)(unsafe.Add(b, uint32(a)+2504))
	if d3 != 0 {
		goto aT
	}
	jT = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if base.I32_trunc_sat_f64_u(jT) == 0 {
		goto X
	}
aT:
	if F != 72 {
		goto aU
	}
	if G == 0 {
		goto aa
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	if base.F64_gt(J, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	o = base.I32_trunc_sat_f64_u(J)
aV:
	if 2147483646 < uint32(o) {
		goto ac
	}
	if base.F64_ne(J, base.F64_convert_i32_u(o)) != 0 {
		goto ac
	}
	ad = d + E
	d4 = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(d4) <= uint32(o) {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(d5) <= uint32(o) {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+d6+o<<3)))
	if A == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(A) {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = A
t:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = b5
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = iz
	if base.I32_wrap_i64(b5) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(E)
	b6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b6
	iA = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = iA
	Fn9424(m, a+2224, a+832, o)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = iC
aX:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = iE
u:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = iG
X:
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = e
	if Y == 0 {
		goto aY
	}
	p = base.I32_trunc_sat_f64_u(e)
aZ:
	if 2147483646 < uint32(p) {
		goto ad
	}
	if base.F64_ne(e, base.F64_convert_i32_u(p)) != 0 {
		goto ad
	}
	jU = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	aX = base.I32_trunc_sat_f64_u(jU)
	ae = d + aX
	eb = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(eb) <= uint32(p) {
		goto v
	}
	ec = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if uint32(ec) <= uint32(p) {
		goto v
	}
	ed = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	B = *(*int64)(unsafe.Add(b, uint32(d+ed+p<<3)))
	if B == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(B) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = B
w:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b8
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = iN
	if base.I32_wrap_i64(b8) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(aX)
	b9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = b9
	iO = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = iO
	Fn9424(m, a+2224, a+784, p)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = iQ
a1:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = iS
a2:
	aZ = *(*int32)(unsafe.Add(b, uint32(a)+2488))
	if aZ != 72 {
		goto a3
	}
	jV = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	a0 = base.I32_trunc_sat_f64_u(jV)
	af = d + a0
	eg = *(*int32)(unsafe.Add(b, uint32(af)))
	if eg == 0 {
		goto x
	}
	eh = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if eh == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(b, uint32(af)+4))
	C = *(*int64)(unsafe.Add(b, uint32(d+ei)))
	if C == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(C) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = C
y:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cf
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = i1
	if base.I32_wrap_i64(cf) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(a0)
	cg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cg
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = i2
	Fn9424(m, a+2224, a+704, 0)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = i4
a5:
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = i6
ae:
	ag = *(*int32)(unsafe.Add(b, uint32(a)+2472))
	if ag < 6 {
		goto z
	}
	jW = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	if base.B2i32(ag == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jW) == 0) != 0 {
		goto z
	}
	if ag|128 == 195 {
		goto z
	}
	ch = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ch
	ci = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ci
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i8
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ci
	Fn9293(m, a+2224, a+688, a+672)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ja
a6:
	cj = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ck
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = je
	Fn9233(m, a+2224, a+656, a+640)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cl
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = jf
	ah = base.I32_wrap_i64(cl)
	if ah < 6 {
		goto A
	}
	jX = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	if base.B2i32(ah == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jX) == 0) != 0 {
		goto A
	}
	if ah|128 == 195 {
		goto A
	}
	cm = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cm
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cn
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cn
	Fn9293(m, a+2224, a+624, a+608)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = jj
a7:
	co = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = co
	cp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cp
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cp
	Fn9233(m, a+2224, a+592, a+576)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cq
	jo = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = jo
	if cq != 1 {
		goto af
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if jp != 1 {
		goto af
	}
	cr = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cr
	jY = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	jZ = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_add(jY, jZ)
	ak = cr
a8:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if ct&4294967167 != 67 {
		goto a9
	}
	if ak&4294967167 != 67 {
		goto B
	}
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jy
	Fn10122(m, a+2352, a+496, a+480)
	b = m.M
ag:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = jG
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 1
	al = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = al
	j2 = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	a2 = base.I32_trunc_sat_f64_u(j2)
	a3 = d + a2
	es = *(*int32)(unsafe.Add(b, uint32(a3)))
	if base.F64_lt(al, base.F64_convert_i32_u(es)) != 0 {
		e = al
		X = a2
		i = a3
		goto at
	}
as:
	cx = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if cu&-129 != 67 {
		goto ba
	}
	N = -32
bb:
	et = *(*int32)(unsafe.Add(b, uint32(N)+uint32(_consts[46])))
	if et != base.I32_trunc_sat_f64_u(cx) {
		goto bc
	}
	*(*int32)(unsafe.Add(b, uint32(N)+uint32(_consts[47]))) = 0
bc:
	a4 = N + 4
	if a4 != 0 {
		N = a4
		goto bb
	}
ba:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cu
	*(*float64)(unsafe.Add(b, uint32(l0))) = cx
	m.G0 = a + 4592
	return
a:
	return
O:
	ey = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ez
	Fn10157(m, a+2496, a+1728, 1110664, 6338256)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eB
	Fn9649(m, a+2480, a+1712)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eD
	Fn9692(m, a+2464, a+1696)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eF
	Fn9768(m, a+2448, a+1680)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+2456))
	if P < 6 {
		goto C
	}
	jH = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jH) == 0) != 0 {
		goto C
	}
	if P|128 == 195 {
		goto C
	}
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = a6
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eH
	a7 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a6
	Fn9293(m, a+2432, a+1664, a+1648)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
bd:
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a8
	a9 = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a8
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eL
	Fn9233(m, a+2416, a+1632, a+1616)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if eM&4294967167 != 67 {
		goto be
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eQ
	Fn10122(m, a+2400, a+1568, a+1552)
	b = m.M
bf:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eY
	goto b
an:
	if a5 == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ex
	cC = Fn10003(m, a+1744)
	b = m.M
	if cC == 0 {
		goto b
	}
	goto O
C:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = eJ
	goto bd
be:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eU
	Fn9559(m, a+2224, a+1600, a+1584)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eW
	goto bf
ap:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = e3
	Fn9872(m, a+2480, a+1520)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aq
Q:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fb
	cP = 2
	an = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[54]))))
	S = an * 12
	K = *(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[55])))
	cQ = *(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[56])))
	if uint32(cQ) <= uint32(K) {
		goto bg
	}
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[55]))) = K + ao
	cR = *(*int32)(unsafe.Add(b, _consts[57]))
	cS = 72
	*(*uint8)(unsafe.Add(b, uint32(cR+int32(uint32(K)>>4)))) = uint8(cS)
	D = K
bh:
	ap = 0
	cU = *(*int32)(unsafe.Add(b, _consts[1]))
	L = cU + D
	*(*int32)(unsafe.Add(b, uint32(L)+12)) = ap
	*(*int32)(unsafe.Add(b, uint32(L)+8)) = cP
	*(*int32)(unsafe.Add(b, uint32(L)+4)) = D + 16
	*(*int32)(unsafe.Add(b, uint32(L))) = ap
	fc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fd
	Fn10157(m, a+2224, a+464, 1110656, 6338400)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bb
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = f
	aq = base.I32_wrap_i64(bb)
	if aq != 72 {
		goto bi
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	g = base.I32_trunc_sat_f64_u(f)
bj:
	if 2147483646 < uint32(g) {
		goto ai
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto ai
	}
	jL = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	as = base.I32_trunc_sat_f64_u(jL)
	T = d + as
	cW = *(*int32)(unsafe.Add(b, uint32(T)))
	if uint32(cW) <= uint32(g) {
		goto D
	}
	cX = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(cX) <= uint32(g) {
		goto D
	}
	cY = *(*int32)(unsafe.Add(b, uint32(T)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+cY+g<<3)))
	if q == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(q) {
		goto bk
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = q
E:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bd
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fx
	if base.I32_wrap_i64(bd) != 0 {
		goto bl
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(as)
	be = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = be
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fy
	Fn9424(m, a+2224, a+352, g)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fA
bl:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fC
F:
	au = *(*int32)(unsafe.Add(b, uint32(a)+2424))
	if au != 72 {
		goto bm
	}
	jM = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	av = base.I32_trunc_sat_f64_u(jM)
	U = d + av
	c3 = *(*int32)(unsafe.Add(b, uint32(U)))
	if c3 == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if c4 == 0 {
		goto G
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(U)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+c5)))
	if r == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(r) {
		goto bn
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = r
H:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bk
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fL
	if base.I32_wrap_i64(bk) != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(av)
	bl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bl
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fM
	Fn9424(m, a+2368, a+272, 0)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
bo:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fO
aj:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fQ
	Fn10112(m, D, 0, a+256)
	b = m.M
	fR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fS
	Fn10157(m, a+2224, a+240, 1110656, 6338472)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bm
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = f
	ax = base.I32_wrap_i64(bm)
	if ax != 72 {
		goto bp
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	h = base.I32_trunc_sat_f64_u(f)
bq:
	if 2147483646 < uint32(h) {
		goto al
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto al
	}
	jN = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	az = base.I32_trunc_sat_f64_u(jN)
	V = d + az
	da = *(*int32)(unsafe.Add(b, uint32(V)))
	if uint32(da) <= uint32(h) {
		goto I
	}
	db = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(db) <= uint32(h) {
		goto I
	}
	dc = *(*int32)(unsafe.Add(b, uint32(V)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+dc+h<<3)))
	if s == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(s) {
		goto br
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = s
J:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bo
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ga
	if base.I32_wrap_i64(bo) != 0 {
		goto bs
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(az)
	bp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bp
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gb
	Fn9424(m, a+2320, a+128, h)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
bs:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gd
K:
	aB = *(*int32)(unsafe.Add(b, uint32(a)+2344))
	if aB != 72 {
		goto bt
	}
	jO = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	aC = base.I32_trunc_sat_f64_u(jO)
	W = d + aC
	dh = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(dh) < 2 {
		goto L
	}
	di = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(di) <= 1 {
		goto L
	}
	dj = *(*int32)(unsafe.Add(b, uint32(W)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+dj)+8))
	if t == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(t) {
		goto bu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = t
M:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bv
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gm
	if base.I32_wrap_i64(bv) != 0 {
		goto bv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(aC)
	bw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bw
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gn
	Fn9424(m, a+2304, a+48, 1)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
bv:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gq
am:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gs
	Fn10112(m, D, 1, a+32)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(D)
	bx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bx
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a))) = gv
	Fn9643(m, a+2224, a+16, a)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto ao
P:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = e9
	cN = Fn10149(m, a+1504, a+1488)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != -1 {
		goto ar
	}
	goto Q
bg:
	cT = Fn10019(m, ao, 72)
	b = m.M
	D = cT
	goto bh
D:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bc
	goto E
bi:
	if aq&-129 != 67 {
		goto bw
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fo
	Fn9060(m, a+2224, a+416, a+400)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fq
	goto F
ah:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bx
	}
	ar = 0
by:
	g = ar
	goto bj
bx:
	ar = -1
	goto by
ai:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fi
	Fn9878(m, a+2224, a+384, a+368)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fk
	goto F
bk:
	if q&4398046511104 != 0 {
		at = a + 2224
		*(*int64)(unsafe.Add(b, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto E
bw:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fu
	Fn9878(m, a+2224, a+448, a+432)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fw
	goto F
G:
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bj
	goto H
bm:
	if au&-129 != 67 {
		goto bz
	}
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bf
	bg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bg
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bg
	Fn9060(m, a+2224, a+304, a+288)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fG
	goto aj
bn:
	if r&4398046511104 != 0 {
		aw = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto H
bz:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bh
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bi
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bi
	Fn9878(m, a+2224, a+336, a+320)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fK
	goto aj
I:
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bn
	goto J
bp:
	if ax&-129 != 67 {
		goto bA
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f1
	Fn9060(m, a+2224, a+192, a+176)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = f3
	goto K
ak:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bB
	}
	ay = 0
bC:
	h = ay
	goto bq
bB:
	ay = -1
	goto bC
al:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fX
	Fn9878(m, a+2336, a+160, a+144)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto K
br:
	if s&4398046511104 != 0 {
		aA = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto J
bA:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f7
	Fn9878(m, a+2224, a+224, a+208)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = f9
	goto K
L:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bu
	goto M
bt:
	if aB&-129 != 67 {
		goto bD
	}
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bq
	br = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = br
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = br
	Fn9060(m, a+2224, a+80, a+64)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gh
	goto am
bu:
	if t&4398046511104 != 0 {
		aD = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto M
bD:
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bs
	bt = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bt
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bt
	Fn9878(m, a+2224, a+112, a+96)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gl
	goto am
au:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bE
	}
	aE = 0
bF:
	j = aE
	goto av
bE:
	aE = -1
	goto bF
c:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bC
	goto d
R:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gD
	Fn9290(m, a+2224, a+1408, a+1392)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gF
	goto ay
aw:
	if u&4398046511104 != 0 {
		aF = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto d
e:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bJ
	goto f
az:
	if aG&-129 != 67 {
		goto bG
	}
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bF
	bG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bG
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bG
	Fn9060(m, a+2224, a+1328, a+1312)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gP
	goto S
aA:
	if v&4398046511104 != 0 {
		aI = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto f
bG:
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bH
	bI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bI
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bI
	Fn9878(m, a+2224, a+1360, a+1344)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gT
	goto S
aC:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bH
	}
	aJ = 0
bI:
	k = aJ
	goto aD
bH:
	aJ = -1
	goto bI
g:
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bM
	goto h
T:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = g5
	Fn9290(m, a+2224, a+1280, a+1264)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = g7
	goto aG
aE:
	if w&4398046511104 != 0 {
		aK = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto h
i:
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bT
	goto j
aH:
	if aL&-129 != 67 {
		goto bJ
	}
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bQ
	he = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bQ
	Fn9060(m, a+2224, a+1200, a+1184)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hh
	goto U
aI:
	if x&4398046511104 != 0 {
		aN = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto j
bJ:
	bR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bR
	bS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bS
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bS
	Fn9878(m, a+2224, a+1232, a+1216)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hl
	goto U
l:
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bW
	goto m
k:
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hJ
	Fn9878(m, a+2224, a+1120, a+1104)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hL
	goto n
aK:
	if aO&-129 != 67 {
		goto k
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if hz != 1 {
		goto k
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hD
	Fn9060(m, a+2224, a+1152, a+1136)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hF
	goto n
V:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bK
	}
	aP = 0
bL:
	l = aP
	goto aL
bK:
	aP = -1
	goto bL
W:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hw
	Fn9878(m, a+2224, a+1088, a+1072)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hy
	goto n
aM:
	if y&4398046511104 != 0 {
		aR = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto m
p:
	b1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = b1
	goto q
o:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = h7
	Fn9878(m, a+2224, a+1008, a+992)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = h9
	G = base.B2i32(aj == 1)
	goto r
aP:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if F&-129 != 67 {
		aj = ai
		goto o
	}
	if ai != 1 {
		aj = ai
		goto o
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h1
	Fn9060(m, a+2224, a+1040, a+1024)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = h3
	G = 1
	goto r
Y:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bM
	}
	aS = 0
bN:
	n = aS
	goto aQ
bM:
	aS = -1
	goto bN
Z:
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hV
	Fn9878(m, a+2224, a+976, a+960)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hX
	G = 1
	goto r
aR:
	if z&4398046511104 != 0 {
		aT = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto q
s:
	b4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = b4
	goto t
aa:
	it = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = iw
	Fn9878(m, a+2224, a+896, a+880)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = iy
	goto u
aU:
	if base.B2i32(F&-129 == 67)&G != 1 {
		goto aa
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = iq
	Fn9060(m, a+2224, a+928, a+912)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = is
	goto u
ab:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bO
	}
	aU = 0
bP:
	o = aU
	goto aV
bO:
	aU = -1
	goto bP
ac:
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ik
	Fn9878(m, a+2224, a+864, a+848)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = im
	goto u
aW:
	if A&4398046511104 != 0 {
		aV = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto t
aY:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bQ
	}
	aW = 0
bR:
	p = aW
	goto aZ
bQ:
	aW = -1
	goto bR
v:
	b7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = b7
	goto w
ad:
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = iK
	Fn9290(m, a+2224, a+816, a+800)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = iM
	goto a2
a0:
	if B&4398046511104 != 0 {
		aY = a + 2224
		*(*int64)(unsafe.Add(b, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto w
x:
	ce = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ce
	goto y
a3:
	if aZ&-129 != 67 {
		goto bS
	}
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ca
	cb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = cb
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iU
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cb
	Fn9060(m, a+2224, a+736, a+720)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = iW
	goto ae
a4:
	if C&4398046511104 != 0 {
		a1 = a + 2224
		*(*int64)(unsafe.Add(b, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto y
bS:
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cc
	cd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cd
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = iY
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cd
	Fn9878(m, a+2224, a+768, a+752)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = i0
	goto ae
z:
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = jc
	goto a6
A:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = jl
	goto a7
af:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = jt
	Fn9558(m, a+2224, a+560, a+544)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cs
	ju = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ju
	ak = cs
	goto a8
B:
	jz = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jC
	Fn9559(m, a+2224, a+528, a+512)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = jE
	goto ag
a9:
	if ct != 1 {
		goto B
	}
	if ak != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	j0 = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	j1 = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_add(j0, j1)
	goto ag
}
