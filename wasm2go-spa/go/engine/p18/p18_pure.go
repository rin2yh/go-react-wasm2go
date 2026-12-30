package p18

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p17"
	"unsafe"
)

func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d4, d5, ab, d6, aM, aN, l, aO, aP, aQ, d7, aR, aS, j, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, aT, aU, ei, ej, ac, aV, aW int64
	var ek, el, aX, aY, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, aZ, eA, eB, eC, eD, eE, eF, eG, a0, a1, eH, eI, eJ, eK int64
	var eL, eM, a2, a3, a4, eN, eO, eP, eQ, eR, eS, ad, ae, af, ag, eT int64
	var eU, ah, a5, eV, eW, a6, eX, eY, eZ, ai, e0, a7, e1, e2, e3, e4 int64
	var a8, e5, e6, a9, e7, e8, ba, e9, fa, fb, fc, n, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, F, bb, fo, fp, fq, fr, fs, ft, fu int64
	var fv, bc, fw, fx, fy, fz, bd, fA, fB, fC, fD, fE, fF, be, bf, bg int64
	var fG, fH, fI, fJ, fK, fL, bh, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var bi, fV, aj, bj, fW, fX, fY, fZ, f0, bk, bl, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, bm, bn, ga, gb, bo, gc, gd, ge, gf, gg, bp, gh int64
	var gi, gj, bq, gk, gl, gm, gn, gp, gq, gr, gs, gt, G, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, ak, gE, gF, gG, gH, br, bs, H, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, bt, bu, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, bv, g2, g3, bw, g4, bx, g5, g6, g7, g8, g9 int64
	var by, bz, ha, hb, hc, hd, he, hf, hg, hh, bA, bB, hi, hj, bC, hk int64
	var hl, hm, bD, hn, ho, hp, hq, hr, bE, hs, ht, hu, hv, bF, bG, bH int64
	var bI, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int64
	var bJ, bK, I, hL, hM, hN, hO, bL, hP, hQ, bM, bN, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var bO, ib, ic, id, ie, ig, ih, ii, ij, bP, bQ, bR, ik, il, im, in int64
	var io, ip, bS, bT, iq, ir, bU, bV int64
	var is, b, it, iu, bW, bX, bY, al, J, iv, iw, ix, D, K, bZ, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO int32
	var am, iP, iQ, iR, o, d, iS, iT, b0, b1, b2, E, iU, b3, b4, iV int32
	var iW, b5, b6, b7, b8, iX, b9, ca, cb, cc, iY, iZ, i0, i1, i2, i3 int32
	var i4, cd, i5, ce, cf, an, L, i6, i7, i8, i9, N, ja, jb, O, cg int32
	var ch, ci, h, jc, jd, cj, ck, je, jf, jg, jh, ji, P, cl, jj, Q int32
	var jk, cm, cn, jl, jm, co, cp, jn, R, cq, jo, jp, jq, jr, js, cr int32
	var jt, cs, ct, ao, S, ju, jv, jw, jx, T, jy, jz, U, cu, cv, cw int32
	var f, jA, ap, cx, jB, jC, jD, jE, jF, jG, aq, jH, jI, cy, cz, cA int32
	var jJ, cB, cC, jK, jL, cD, cE, jM, cF, cG, jN, jO, ar, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, cH, j2, cI, cJ, as, V int32
	var j3, j4, j5, j6, W, j7, j8, X, cK, cL, cM, g, j9, cN, cO, ka int32
	var kb, kc, kd, ke, kf, kg, kh, cP, cQ, cR, cS, cT, cU, ki, kj, cV int32
	var cW, cX, cY, kk, kl, km, cZ, c0, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int32
	var c1, c2, at, Y, kL, kM, kN, kO, y, c3, kP, Z, kQ, kR, kS, kT int32
	var kU int32
	var kV, kW, kX, kY, p, i, z, c4, au, c5, e, c6, c7, c8, kZ, q float64
	var c9, av, da, db, aw, dc, dd, de, k0, r, df, ax, dg, dh, ay, di float64
	var dj, dk, dl, A, k1, k2, k3, k4, k5, k6, az, dm, dn, k7, s, do float64
	var aA, dp, k8, t, dq, aB, dr, aC, ds, dt, du, dv, k9, la, lb, lc float64
	var ld, le, lf, lg, B, dw, aD, dx, lh, u, dy, aE, dz, dA, li, v float64
	var dB, aF, dC, lj, w, dD, aG, dE, dF, aa, lk, ll, dG, dH, aH, dI float64
	var lm, ln, dJ, dK, lo, lp, lq, lr, C, dL, aI, dM, dN, aJ, dO, dP float64
	var ls, x, dQ, aK, dR, dS, aL, dT, dU, k, lt, dV, dW, lu, lv, dX float64
	var dY, dZ, d0, d1, d2, d3 float64
	_, _ = i0, jl
	c = 0
	is = m.G0
	b = is - 2704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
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
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d5
	Fn2612(m, b+2656, b+1952, 88816, 1273832)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ab
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d6
	switch base.I32_wrap_i64(ab) {
	case 0:
		goto w
	default:
	case 7:
		goto x
	}
y:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ed
	Fn1531(m, b+2688, b+1776, 89168, b+1760, 1273904, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eh
	Fn2612(m, b+2688, b+1744, 88800, 1273976)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aT
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ej
	Fn2612(m, b+2688, b+1728, 68600, 1274048)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ac
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aV
	aW = ac & 4294967295
	if aW != 7 {
		goto z
	}
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(kW) == 0 {
		goto A
	}
z:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if iG != 7 {
		goto B
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(kX) == 0 {
		goto C
	}
B:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = el
	Fn2612(m, b+2688, b+1712, 4208, 1274120)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aY
	em = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ep
	Fn2612(m, b+2592, b+1696, 4208, 1274192)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if iJ == 0 {
		goto D
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = et
	Fn1531(m, b+2576, b+1680, 4208, b+1664, 1274264, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if aW == 0 {
		goto E
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ex
	Fn1531(m, b+2688, b+1648, 4208, b+1632, 1274336, 1)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
C:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ez
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aZ
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eA
	if base.I32_wrap_i64(aZ) == 0 {
		goto F
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eE
	Fn1531(m, b+2688, b+1616, 88800, b+1600, 1274408, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eG
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a0
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eI
	Fn1531(m, b+2688, b+1584, 68600, b+1568, 1274480, 1)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eK
A:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eM
	Fn2612(m, b+2688, b+1552, 88784, 1274552)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a2
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	am = base.I32_trunc_sat_f64_u(kY)
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2648)))
	if a4 != 7 {
		goto k
	}
	if am != 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iP == 0 {
		goto G
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	Fn1531(m, b+2688, b+112, 87936, b+96, 1274624, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	bP = ab & 4294967295
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	if am != 0 {
		goto I
	}
	d3 = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = d3
	if am != 0 {
		goto l
	}
	if base.I32_wrap_i64(bP) == 0 {
		goto K
	}
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bR
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	Fn1531(m, b+2688, b+80, 88040, b+64, 1277000, 1)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = in
l:
	kK = 2
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1<<1)+uint32(_consts[1]))))
	at = c1 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	kL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	if uint32(kL) <= uint32(Y) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2]))) = Y + c2
	kM = *(*int32)(unsafe.Add(a, _consts[4]))
	kN = 72
	*(*uint8)(unsafe.Add(a, uint32(kM+int32(uint32(Y)>>4)))) = uint8(kN)
	y = Y
M:
	c3 = 0
	kP = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = kP + y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = kK
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ip
	Fn2612(m, b+2688, b+48, 87936, 1277072)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn2578(m, y, 0, b+32)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ir
	Fn2612(m, b+2688, b+16, 89152, 1277144)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bV
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn2578(m, y, 1, b)
	a = m.M
	kT = m.ExcPending
	if kT == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
		m.G0 = b + 2704
		return
	}
a:
	return
w:
	Fn2501(m, 42, 67560)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.I32_trunc_sat_f64_u(kV) != 0 {
		goto y
	}
	iu = *(*int32)(unsafe.Add(a, _consts[5]))
	bW = 72
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[1]))))
	al = bX * 12
	J = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	iv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if uint32(iv) <= uint32(J) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2]))) = J + bY
	iw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(J)>>4)))) = uint8(bW)
	D = J
O:
	K = iu + D
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D + 16
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	aM = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aM
	Fn2574(m, D, bZ, b+1936)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = l
	aO = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(D)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aQ
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d7
	Fn776(m, b+2688, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aS
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j
	Fn984(m, b+2240, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d9
	Fn2499(m, b+1792)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ix = Fn2503(m, bY, bW)
	a = m.M
	D = ix
	goto O
K:
	Fn2501(m, 42, 67560)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ij
	Fn2499(m, b+256)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2501(m, 42, 67560)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 67560)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2501(m, 42, 67560)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eS
	Fn2612(m, b+2688, b+1536, 4208, 1274696)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = af
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ae
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	d = o + l1
	p = base.F64_convert_i32_u(l1)
	i = float64(0)
b:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eU
	Fn2612(m, b+2688, b+1520, 90368, 1274768)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ah
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ah
	if ah == 1 {
		b0 = b + 2592
		goto P
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eW
	Fn1001(m, b+2688, b+1504)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	b0 = b + 2688
P:
	z = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
R:
	E = b2 & -536870913
	e = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a6
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eZ
	Fn2612(m, b+2688, b+1488, 90368, 1274840)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ai
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e0
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if a7 != 1 {
		goto S
	}
	if ai != 1 {
		goto c
	}
	if base.F64_eq(c6, c7) != 0 {
		goto f
	}
c:
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a8
	c8 = *(*float64)(unsafe.Add(a, uint32(d)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = c8
	if a8 == 1 {
		q = c8
		goto T
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e6
	Fn1001(m, b+2688, b+1424)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	q = kZ
T:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
V:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		b8 = E
		goto W
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		b7 = 0
		goto X
	}
	db = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), db)), e)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto Y
	}
	dc = aw
Z:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
X:
	b8 = b7
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if base.F64_eq(e, base.F64_convert_i32_s(b8&b6)) != 0 {
		goto aa
	}
	dd = float64(0)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = dd
ac:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(ba+-1) {
		goto ad
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto n
	}
o:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gT
	Fn2612(m, b+2688, b+688, 90376, 1275992)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bt
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gV
	Fn2612(m, b+2688, b+672, 90392, 1276064)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gX
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	Fn2612(m, b+2688, b+656, 73920, 1276136)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g0
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	Fn2612(m, b+2688, b+640, 90408, 1276208)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bv
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = dJ
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g3
	Fn2612(m, b+2688, b+624, 90432, 1276280)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bw
	dK = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = dK
	cH = b + 2416
	j2 = 7
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[1]))))
	as = cI * 12
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	j3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	if uint32(j3) <= uint32(V) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2]))) = V + cJ
	j4 = *(*int32)(unsafe.Add(a, _consts[4]))
	j5 = 7
	*(*uint8)(unsafe.Add(a, uint32(j4+int32(uint32(V)>>4)))) = uint8(j5)
	W = V
af:
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_convert_i32_u(W)
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[5]))
	X = j8 + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(j2)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(j7)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	cK = W + 16
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto ag
	}
	cM = cL
ah:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cM
	lo = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	g = o + base.I32_trunc_sat_f64_u(lo)
	j9 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(j9)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = e
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = lp
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(g4)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(gY)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(g1)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bv)
	cN = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(cN)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = lm
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ln
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = dJ
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = dK
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if cO != 0 {
		goto ai
	}
	ka = Fn2581(m, 101088)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(ka)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g7
	Fn1456(m, b+2688, b+608, 1065896, b+592)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
aj:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g9
	kd = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	switch kd {
	case 0:
		goto ak
	default:
	case 7:
		goto al
	}
am:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hf
	Fn1531(m, b+2400, b+576, 4208, b+560, 1276352, 1)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hh
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = p
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bA
	lr = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = lr
	if bA == 0 {
		goto ao
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bB
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hj
	bC = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	Fn1139(m, b+2352, b+544, b+528, -1595575382)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if hk == 1 {
		cP = b + 2352
		goto ap
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hm
	Fn1001(m, b+2144, b+512)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	cP = b + 2144
ap:
	C = *(*float64)(unsafe.Add(a, uint32(cP)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
ar:
	cS = base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18))
	if cS != 0 {
		cU = E
		goto as
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		cT = 0
		goto at
	}
	dN = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), dN)), e)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto au
	}
	dO = aJ
av:
	cT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dO))
at:
	cU = cT
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(cU | cR)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bD
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hp
	Fn1531(m, b+2688, b+496, 88040, b+480, 1276424, 1)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = p
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bE
	dP = *(*float64)(unsafe.Add(a, uint32(d)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = dP
	if bE == 1 {
		x = dP
		goto aw
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ht
	Fn1001(m, b+2688, b+464)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	ls = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	x = ls
aw:
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
ay:
	if cS != 0 {
		cY = E
		goto az
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		cX = 0
		goto aA
	}
	dS = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), dS)), e)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto aB
	}
	dT = aL
aC:
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dT))
aA:
	cY = cX
az:
	kk = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2608)) = uint8(kk)
	*(*float64)(unsafe.Add(a, uint32(d)+2600)) = base.F64_convert_i32_s(cY | cW)
	dU = i
aD:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hv
	Fn2612(m, b+2688, b+448, 4208, 1276496)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bF
	k = dU
d:
	km = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if km != 7 {
		goto aE
	}
	lt = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(lt) == 0 {
		goto g
	}
aE:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dV = *(*float64)(unsafe.Add(a, uint32(l3)))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if bI != 1 {
		goto aF
	}
	if bH != 1 {
		i = k
		goto b
	}
	if base.F64_ne(dW, dV) != 0 {
		i = k
		goto b
	}
g:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	switch ko {
	case 0:
		goto aG
	default:
	case 7:
		goto aH
	}
aI:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hF
	Fn1531(m, b+2688, b+400, 4208, b+384, 1276568, 1)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hH
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = p
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hI
	lv = *(*float64)(unsafe.Add(a, uint32(d)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = lv
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hK
	Fn2612(m, b+2688, b+368, 87936, 1276640)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bK
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	Fn1689(m, b+2000, b+352, b+336, b+320, b+304)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(bL+-1) {
		goto aK
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) != 1 {
		goto h
	}
e:
	kw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kw == 0 {
		goto aL
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hW
	Fn1531(m, b+2688, b+240, 87936, b+224, 1276712, 1)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h2
	Fn1531(m, b+2688, b+208, 88784, b+192, 1276784, 1)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h8
	Fn1531(m, b+2688, b+176, 88800, b+160, 1276856, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ia
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2680)))
	if bO == 0 {
		goto aM
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ie
	Fn1531(m, b+2688, b+144, 89192, b+128, 1276928, 1)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ih
	if a4 == 7 {
		bP = bO
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto l
aM:
	Fn2501(m, 42, 67560)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn2501(m, 42, 67560)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn2501(m, 42, 67560)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		b1 = 0
		goto aN
	}
	c4 = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), c4)), z)
	if base.F64_lt(au, float64(0)) != 0 {
		goto aO
	}
	c5 = au
aP:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
aN:
	b2 = b1
	goto R
aO:
	c5 = base.F64_add(au, c4)
	goto aP
f:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a9
	de = *(*float64)(unsafe.Add(a, uint32(d)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = de
	if a9 == 1 {
		r = de
		goto aQ
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e8
	Fn1001(m, b+2688, b+1440)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	r = k0
aQ:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aS:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		cc = E
		goto aT
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		cb = 0
		goto aU
	}
	dh = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), dh)), e)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto aV
	}
	di = ay
aW:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(di))
aU:
	cc = cb
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if base.F64_eq(e, base.F64_convert_i32_s(cc&ca)) != 0 {
		goto aX
	}
	dj = float64(0)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = dj
	goto ac
S:
	b3 = base.I32_wrap_i64(ai)
	b4 = base.I32_wrap_i64(a7)
	if b4&-129 != 67 {
		goto aZ
	}
	if b3&-129 == 67 {
		goto a0
	}
aZ:
	if b4 != b3 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(c6) != base.I32_trunc_sat_f64_u(c7) {
		goto c
	}
	goto f
a0:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e4
	iV = Fn2594(m, b+1472, b+1456)
	a = m.M
	if iV != 0 {
		goto f
	}
	goto c
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		b5 = 0
		goto a1
	}
	c9 = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), c9)), q)
	if base.F64_lt(av, float64(0)) != 0 {
		goto a2
	}
	da = av
a3:
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
a1:
	b6 = b5
	goto V
a2:
	da = base.F64_add(av, c9)
	goto a3
Y:
	dc = base.F64_add(aw, db)
	goto Z
aa:
	dd = float64(1)
	goto ab
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b9 = 0
		goto a4
	}
	df = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), df)), r)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto a5
	}
	dg = ax
a6:
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
a4:
	ca = b9
	goto aS
a5:
	dg = base.F64_add(ax, df)
	goto a6
aV:
	di = base.F64_add(ay, dh)
	goto aW
aX:
	dj = float64(1)
	goto aY
n:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fc
	Fn2612(m, b+2688, b+1392, 90376, 1274912)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = n
	A = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = A
	i0 = base.B2i32(n != 1)
	if n != 1 {
		goto p
	}
	if base.F64_ne(A, float64(0)) != 0 {
		goto p
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if i1 != 7 {
		goto a7
	}
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(k1) == 0 {
		goto a8
	}
a7:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fg
	Fn2612(m, b+2464, b+1376, 73920, 1274984)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fi
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	Fn2612(m, b+2688, b+1360, 90408, 1275056)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	Fn2612(m, b+2688, b+1344, 90432, 1275128)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	cd = b + 2448
	i5 = 7
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<1)+uint32(_consts[1]))))
	an = ce * 12
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	i6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if uint32(i6) <= uint32(L) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2]))) = L + cf
	i7 = *(*int32)(unsafe.Add(a, _consts[4]))
	i8 = 7
	*(*uint8)(unsafe.Add(a, uint32(i7+int32(uint32(L)>>4)))) = uint8(i8)
	N = L
ba:
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cd))) = base.F64_convert_i32_u(N)
	ja = 0
	jb = *(*int32)(unsafe.Add(a, _consts[5]))
	O = jb + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(i5)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ja)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	cg = N + 16
	ch = 2147483647
	if uint32(cg) < uint32(ch) {
		goto bb
	}
	ci = ch
bc:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ci
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	h = o + base.I32_trunc_sat_f64_u(k5)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(fn)
	jc = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jc)
	jd = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(jd)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(fj)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fm)
	cj = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(cj)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = F
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = k2
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = k3
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = k4
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = F
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if ck != 0 {
		goto bd
	}
	je = Fn2581(m, 100944)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(je)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bb
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fq
	Fn1456(m, b+2688, b+1328, 1065752, b+1312)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
be:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if jh == 0 {
		goto bf
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	Fn1531(m, b+2688, b+1296, 4208, b+1280, 1275200, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fv
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = k6
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	az = *(*float64)(unsafe.Add(a, uint32(d)+2248))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = az
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if bc != 1 {
		goto bg
	}
	Q = base.B2i32(P == 1) & base.F64_eq(dm, az)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_s(Q)
	if Q == 0 {
		aa = i
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
	aa = float64(1)
i:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gq
	Fn2612(m, b+2688, b+896, 73920, 1275776)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gr
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = lk
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2800)))
	ll = *(*float64)(unsafe.Add(a, uint32(d)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(ar) & 255
	if 1 < uint32((ar+-1)&255) {
		goto bh
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) == 1 {
		goto r
	}
j:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gD
	Fn2612(m, b+2688, b+800, 90408, 1275848)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = aH
	if 1 < uint64(ak+-1) {
		goto bi
	}
	dI = float64(0)
	if base.F64_gt(aH, dI)|base.F64_lt(aH, dI) == 1 {
		goto s
	}
t:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = H
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gP
	Fn1689(m, b+2496, b+752, b+736, b+720, b+704)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
bj:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gR
	dU = aa
	goto aD
ad:
	if ba == 0 {
		goto o
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fa
	iY = Fn2487(m, b+1408)
	a = m.M
	if iY == 0 {
		goto o
	}
	goto n
bk:
	Fn2501(m, 42, 67560)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn2501(m, 42, 67560)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bd
	dn = *(*float64)(unsafe.Add(a, uint32(d)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = dn
	if bd == 1 {
		s = dn
		goto bl
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fB
	Fn1001(m, b+2688, b+1232)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	s = k7
bl:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bn:
	jl = base.B2i32(n == 1)
	if n == 1 {
		t = A
		goto bo
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn1001(m, b+2144, b+1216)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	t = k8
bo:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bq:
	if n != 1 {
		goto u
	}
	if base.F64_ne(A, base.F64_convert_i32_s(cp&cn)) != 0 {
		goto u
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fF
	Fn2612(m, b+2688, b+1200, 4208, 1275272)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bf
	aC = *(*float64)(unsafe.Add(a, uint32(d)+2248))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = base.I64_extend_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = aC
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if bg != 1 {
		goto br
	}
	if base.B2i32(R != 1)|base.F64_ne(ds, aC) != 0 {
		goto bs
	}
	dt = float64(1)
bt:
	k = dt
	goto d
a9:
	i9 = Fn2503(m, cf, 7)
	a = m.M
	N = i9
	goto ba
bb:
	ci = cg
	goto bc
bd:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ck)
	goto be
bg:
	cl = base.I32_wrap_i64(bc)
	if cl&-129 != 67 {
		goto bu
	}
	if P&127 == 67 {
		fw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(b)+2512))
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(b)+2688))
		*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(b)+2696))
		*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fz
		jj = Fn2594(m, b+1264, b+1248)
		a = m.M
		Q = jj
		goto q
	}
bu:
	if cl != P {
		*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
		aa = i
		goto i
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(dm) == base.I32_trunc_sat_f64_u(az))
	goto q
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cm = 0
		goto bv
	}
	do = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), do)), s)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto bw
	}
	dp = aA
bx:
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
bv:
	cn = cm
	goto bn
bw:
	dp = base.F64_add(aA, do)
	goto bx
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		co = 0
		goto by
	}
	dq = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), dq)), t)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bz
	}
	dr = aB
bA:
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
by:
	cp = co
	goto bq
bz:
	dr = base.F64_add(aB, dq)
	goto bA
u:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fL
	Fn2612(m, b+2688, b+1152, 90376, 1275344)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bh
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fO
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	Fn2612(m, b+2688, b+1136, 73920, 1275416)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fQ
	la = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	Fn2612(m, b+2688, b+1120, 90408, 1275488)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fT
	lb = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	Fn2612(m, b+2688, b+1104, 90432, 1275560)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bi
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fV
	lc = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cr = b + 2432
	jt = 7
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[1]))))
	ao = cs * 12
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	ju = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	if uint32(ju) <= uint32(S) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))) = S + ct
	jv = *(*int32)(unsafe.Add(a, _consts[4]))
	jw = 7
	*(*uint8)(unsafe.Add(a, uint32(jv+int32(uint32(S)>>4)))) = uint8(jw)
	T = S
bC:
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cr))) = base.F64_convert_i32_u(T)
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[5]))
	U = jz + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(jt)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(jy)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	cu = T + 16
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto bD
	}
	cw = cv
bE:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cw
	ld = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	f = o + base.I32_trunc_sat_f64_u(ld)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(bi)
	jA = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(jA)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bh)
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fR)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = k9
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aj
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = la
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = lb
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = lc
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aj
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ap)
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if cx != 0 {
		goto bF
	}
	jB = Fn2581(m, 101016)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(jB)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bj
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fY
	Fn1456(m, b+2688, b+1088, 1065824, b+1072)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
bG:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	switch jE {
	case 0:
		goto bH
	default:
	case 7:
		goto bI
	}
bJ:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f6
	Fn1531(m, b+2688, b+1056, 4208, b+1040, 1275632, 1)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f7
	lf = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = lf
	aq = b + 2544
bK:
	f8 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f9
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	lg = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bm
	if bm == 0 {
		goto bk
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bn
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gb
	bo = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bn
	Fn1139(m, b+2368, b+1024, b+1008, -1595575382)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if gc == 1 {
		cy = b + 2368
		goto bL
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ge
	Fn1001(m, b+2688, b+992)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	cy = b + 2688
bL:
	B = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto bM
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bN:
	if n == 1 {
		u = A
		goto bO
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gg
	Fn1001(m, b+2144, b+976)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = lh
bO:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	cC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_s(cC | cA)
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bp
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bp
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gj
	Fn1531(m, b+2384, b+960, 88040, b+944, 1275704, 1)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = p
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bq
	dA = *(*float64)(unsafe.Add(a, uint32(d)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = dA
	if bq == 1 {
		v = dA
		goto bR
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gl
	Fn1001(m, b+2688, b+928)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	li = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	v = li
bR:
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bT:
	if n == 1 {
		w = A
		goto bU
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gn
	Fn1001(m, b+2144, b+912)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	w = lj
bU:
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bV
	}
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	dF = base.F64_convert_i32_s(cG | cE)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = dF
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2608)) = uint8(jN)
	*(*float64)(unsafe.Add(a, uint32(d)+2600)) = dF
	aa = i
	goto i
br:
	cq = base.I32_wrap_i64(bg)
	if cq&-129 != 67 {
		goto v
	}
	if R&127 != 67 {
		goto v
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fJ
	jo = Fn2594(m, b+1184, b+1168)
	a = m.M
	if jo == 0 {
		goto bX
	}
	du = float64(1)
bY:
	k = du
	goto d
bs:
	dt = i
	goto bt
v:
	if cq != R {
		k = i
		goto d
	}
	if base.I32_trunc_sat_f64_u(ds) != base.I32_trunc_sat_f64_u(aC) {
		goto bZ
	}
	dv = float64(1)
b0:
	k = dv
	goto d
bX:
	du = i
	goto bY
bZ:
	dv = i
	goto b0
bB:
	jx = Fn2503(m, ct, 7)
	a = m.M
	T = jx
	goto bC
bD:
	cw = cu
	goto bE
bF:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(cx)
	goto bG
bH:
	Fn2501(m, 42, 67560)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	le = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(le) != 0 {
		goto bJ
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bk
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f2
	aq = b + 2624
	goto bK
bM:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cz = 0
		goto b1
	}
	dw = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), dw)), B)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto b2
	}
	dx = aD
b3:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dx))
b1:
	cA = cz
	goto bN
b2:
	dx = base.F64_add(aD, dw)
	goto b3
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		cB = 0
		goto b4
	}
	dy = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dy)), u)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto b5
	}
	dz = aE
b6:
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dz))
b4:
	cC = cB
	goto bQ
b5:
	dz = base.F64_add(aE, dy)
	goto b6
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		cD = 0
		goto b7
	}
	dB = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), dB)), v)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto b8
	}
	dC = aF
b9:
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dC))
b7:
	cE = cD
	goto bT
b8:
	dC = base.F64_add(aF, dB)
	goto b9
bV:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		cF = 0
		goto ca
	}
	dD = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), dD)), w)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto cb
	}
	dE = aG
cc:
	cF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
ca:
	cG = cF
	goto bW
cb:
	dE = base.F64_add(aG, dD)
	goto cc
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = G
	gu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gB
	Fn1689(m, b+2688, b+864, b+848, b+832, b+816)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto j
bh:
	if ar&255 == 0 {
		goto j
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gt
	jP = Fn2487(m, b+880)
	a = m.M
	if jP == 0 {
		goto j
	}
	goto r
s:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gH
	Fn2612(m, b+2688, b+768, 90432, 1275920)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = br
	goto bj
bi:
	if ak == 0 {
		goto t
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gF
	jS = Fn2487(m, b+784)
	a = m.M
	if jS == 0 {
		goto t
	}
	goto s
ae:
	j6 = Fn2503(m, cJ, 7)
	a = m.M
	W = j6
	goto af
ag:
	cM = cK
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cO)
	goto aj
ak:
	Fn2501(m, 42, 67560)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(lq) != 0 {
		goto am
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = by
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hb
	goto an
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cQ = 0
		goto cd
	}
	dL = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), dL)), C)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto ce
	}
	dM = aI
cf:
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dM))
cd:
	cR = cQ
	goto ar
ce:
	dM = base.F64_add(aI, dL)
	goto cf
au:
	dO = base.F64_add(aJ, dN)
	goto av
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cV = 0
		goto cg
	}
	dQ = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), dQ)), x)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto ch
	}
	dR = aK
ci:
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dR))
cg:
	cW = cV
	goto ay
ch:
	dR = base.F64_add(aK, dQ)
	goto ci
aB:
	dT = base.F64_add(aL, dS)
	goto aC
aF:
	cZ = base.I32_wrap_i64(bH)
	c0 = base.I32_wrap_i64(bI)
	if c0&-129 != 67 {
		goto cj
	}
	if cZ&-129 == 67 {
		goto ck
	}
cj:
	if c0 != cZ {
		i = k
		goto b
	}
	if base.I32_trunc_sat_f64_u(dW) != base.I32_trunc_sat_f64_u(dV) {
		i = k
		goto b
	}
	goto g
ck:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hz
	kn = Fn2594(m, b+432, b+416)
	a = m.M
	if kn == 0 {
		i = k
		goto b
	}
	goto g
aG:
	Fn2501(m, 42, 67560)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	lu = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(lu) != 0 {
		goto aI
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hB
	goto aJ
h:
	ku = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(ku)
	*(*int64)(unsafe.Add(a, uint32(d)+2920)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = k
	dZ = float64(0)
	if base.F64_gt(k, dZ)|base.F64_lt(k, dZ) != 1 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = p
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2272)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bM
	d0 = *(*float64)(unsafe.Add(a, uint32(d)+2264))
	*(*float64)(unsafe.Add(a, uint32(l4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.B2i32(bM != 7) | base.B2i32(base.I32_trunc_sat_f64_u(d0) != 0))
cl:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(bN+-1) {
		goto cm
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) != 1 {
		goto e
	}
	goto m
aK:
	if bL == 0 {
		goto h
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hQ
	kt = Fn2487(m, b+288)
	a = m.M
	if kt != 0 {
		goto e
	}
	goto h
cm:
	if bN == 0 {
		goto e
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hS
	kv = Fn2487(m, b+272)
	a = m.M
	if kv != 0 {
		goto m
	}
	goto e
I:
	d3 = float64(0)
	goto J
L:
	kO = Fn2503(m, c2, 72)
	a = m.M
	y = kO
	goto M
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, ag, cX, ah, ai, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aj int64
	var c8, c9, ak, da, db, al, dc, am, dd, de, df, dg, dh, an, di, dj int64
	var ao, dk, dl, ap, aq, dm, dn, ar, do, as, dp, dq, at, dr, ds, au int64
	var dt, du, av, dv, dw, aw, dx, dy, dz, dA, A, dB, dC, dD, dE, dF int64
	var B, dG, dH, ax, dI, dJ, dK, dL, dM, ay, dN, az, dO, dP, aA, dQ int64
	var dR, aB, aC, dS, dT, aD, dU, dV, aE, dW, dX, aF, dY, dZ, aG, aH int64
	var aI, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, o, eb, ec, ed int64
	var aJ, ee, ef, aK, eg, aL, eh, ei, ej, ek, el, aM, em, en, aN, eo int64
	var ep, aO, aP, eq, er, aQ, es, et, aR, eu, ev, aS, ew, ex, aT, aU int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, s, aV, aW, aX, eJ int64
	var aY, eK, eL, eM, eN, eO, aZ, eP, a0, a1, eQ, eR, eS, eT, eU, eV int64
	var a2, a3, eW, eX, a4, eY, a5, a6, eZ, e0, e1, e2, e3, e4, a7, a8 int64
	var e5, e6, C, e7, a9, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, t, ba, fl, bb, fm, fn, fo, fp, fq, bc, fr, bd, be, fs int64
	var ft, fu, fv, fw, fx, bf, bg, fy, fz, bh, fA, bi, bj, fB, fC, fD int64
	var fE, fF, fG, bk, bl, fH, fI, D, fJ, bm, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, u, bn, fX, fY, p, bo, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, bp, f9, ga, gb, bq, gc, gd, ge, gf int64
	var gg, br, gh, gi, gj, gk, E, gl, gm, gn, bs, gp, gq, gr, gs, gt int64
	var gu, gv, gw, gx, gy, bt, gz, gA, gB, gC, v, gD, gE, gF, gG, gH int64
	var bu, gI, gJ, gK, gL, gM, gN, gO, bv, bw, gP, gQ, gR, gS, gT, gU int64
	var gV, bx, by, bz, bA, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, F, g8, g9, ha, hb, hc, bB, bC, hd, he, bD, bE, hf, hg, bF int64
	var hh, hi, bG, bH, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var bI, hv, hw, bJ, bK, G, H, bL, bM, hx, hy, bN, hz, hA, bO, bP int64
	var hB, hC, hD, hE, hF, hG, bQ, bR, bS, hH, hI, hJ, bT, bU, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bV, bW, bX, hW, hX, hY int64
	var hZ, h0, I, J, K, L, h1, h2, h3, h4, h5, h6, bY int64
	var h7, b, e, bZ, b0, N, w, h8, h9, ia, ib, f, ic, b1, id, b2 int32
	var ie, d, ig, b3, ih, ii, b4, b5, O, ij, ik, il, im, b6, in, b7 int32
	var q, io, ip, iq, P, ir, is, Q, it, iu, iv, iw, ix, iy, iz, iA int32
	var b8, iB, iC, iD, R, iE, iF, S, iG, iH, iI, g, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, b9 int32
	var i2, i3, i4, T, i5, i6, U, i7, i8, i9, h, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, ca, jr, js, jt int32
	var V, ju, jv, W, jw, jx, jy, i, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, cb, jV int32
	var jW, jX, X, jY, jZ, Y, j0, j1, j2, j, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, k, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, cc, cd, kF, kG, ce, cf, kH, kI, kJ, kK, cg, kL, ch, ci, Z int32
	var x, kM, kN, kO, kP, y, kQ, kR, z, cj, ck, cl, l, kS, kT, cm int32
	var kU, kV, kW, kX, cn, co, kY, kZ, n, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, cp, li, lj, lk, ll int32
	var cq, lm, aa, ln, lo, lp, lq, lr, ls, lt, cr, lu, cs, ct, lv, lw int32
	var lx, ly, cu, cv, cw, lz, lA, lB, lC, lD, lE, lF, lG, cx, lH, lI int32
	var lJ, lK, lL, lM, lN int32
	var lO, lP, cy, cz, cA, cB, cC, cD, lQ, lR, lS, lT, cE, cF, cG, cH float64
	var lU, lV, lW, lX, lY, lZ, ab, cI, l7, l8, l9, ma, mb, ac, cJ, cK float64
	var mc, md, me, mf, mg, mh, ad, mi, mj, mk, ml, mm, mn, ae, cL, r float64
	var mo, cM, cN, mp, cO, cP, cQ, cR, mq, mr, ms, mt, mu, af, cS, cT float64
	var cU, mv, cV, cW, mw, mx, my float64
	c = 0
	h7 = m.G0
	b = h7 - 3280
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[1]))))
	N = bZ * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	h8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if uint32(h8) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = w + b0
	h9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ia = 37
	*(*uint8)(unsafe.Add(a, uint32(h9+int32(uint32(w)>>4)))) = uint8(ia)
	f = w
W:
	ic = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ic+f))) = l1
	b1 = 0
	id = *(*int32)(unsafe.Add(a, _consts[5]))
	b2 = id + f + b1
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b2)+16)) = uint8(b1)
	ie = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ie+f)+4)) = 1
	d = e + f
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = e + ig
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[11]))))
	lO = *(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ag
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cX
	Fn2612(m, b+3184, b+2400, 72288, 1302416)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ai
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ah
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c5
	Fn2439(m, b+3264, b+2384, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	b5 = e + b4
	lP = *(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = lP
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto X
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto x
	}
b:
	lL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lL == 0 {
		goto Y
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h6
Z:
	m.G0 = b + 3280
	return
V:
	ib = Fn2503(m, b0, 37)
	a = m.M
	f = ib
	goto W
a:
	return
aa:
	Fn2501(m, 42, 67560)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2501(m, 42, 67560)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aj+-1) {
		goto ac
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l4)))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto y
	}
	goto b
X:
	if O&255 == 0 {
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c7
	ij = Fn2487(m, b+2304)
	a = m.M
	if ij == 0 {
		goto b
	}
	goto x
y:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ak+-1) {
		goto ad
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto z
	}
	goto b
ac:
	if aj == 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c9
	ik = Fn2487(m, b+2288)
	a = m.M
	if ik == 0 {
		goto b
	}
	goto y
z:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if al == 0 {
		goto A
	}
	im = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 7 {
		goto ae
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(lQ) == 0 {
		goto A
	}
ae:
	b6 = e + im
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(b6)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dc
	lR = *(*float64)(unsafe.Add(a, uint32(b6)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = lR
	in = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[15]))
	q = b7 + 207
	io = Fn2579(m, q, in)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(io)
	dd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = am
	Fn1694(m, b+3216, b+2256, b+2240, b+2224)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if P < 6 {
		goto e
	}
	lS = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lS) == 0) != 0 {
		goto e
	}
	if P|128 == 195 {
		goto e
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = an
	di = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dj
	ao = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = an
	Fn1127(m, b+3200, b+2208, b+2192)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
af:
	ap = 4681892584639954944
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aq
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dn
	Fn1168(m, b+3264, b+2176, b+2160)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ar
	do = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = do
	Q = base.I32_wrap_i64(ar)
	if Q < 6 {
		goto f
	}
	lT = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(Q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lT) == 0) != 0 {
		goto f
	}
	if Q|128 == 195 {
		goto f
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = as
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dq
	at = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = as
	Fn1127(m, b+3168, b+2144, b+2128)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
ag:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = au
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = du
	av = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = au
	Fn1168(m, b+3136, b+2112, b+2096)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dw
	iv = Fn2593(m, b+2080, 97496, 5)
	a = m.M
	if iv == 0 {
		goto ah
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aw+-1) {
		goto ai
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l6)))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto B
	}
d:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ba == 0 {
		goto aj
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba != 7 {
		goto C
	}
	mi = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(mi) != 0 {
		goto C
	}
aj:
	Fn2501(m, 42, 68376)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if ak == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = db
	il = Fn2487(m, b+2272)
	a = m.M
	if il == 0 {
		goto b
	}
	goto z
D:
	bo = p & -129
	if bo != 67 {
		goto E
	}
	k = base.I32_trunc_sat_f64_u(r)
	kj = *(*int32)(unsafe.Add(a, _consts[16]))
	if kj != k {
		goto ak
	}
	kk = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = kk
ak:
	kl = *(*int32)(unsafe.Add(a, _consts[18]))
	if kl != k {
		goto al
	}
	km = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = km
al:
	kn = *(*int32)(unsafe.Add(a, _consts[20]))
	if kn != k {
		goto am
	}
	ko = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ko
am:
	kp = *(*int32)(unsafe.Add(a, _consts[22]))
	if kp != k {
		goto an
	}
	kq = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = kq
an:
	kr = *(*int32)(unsafe.Add(a, _consts[24]))
	if kr != k {
		goto ao
	}
	ks = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ks
ao:
	kt = *(*int32)(unsafe.Add(a, _consts[26]))
	if kt != k {
		goto ap
	}
	ku = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ku
ap:
	kv = *(*int32)(unsafe.Add(a, _consts[28]))
	if kv != k {
		goto aq
	}
	kw = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = kw
aq:
	kx = *(*int32)(unsafe.Add(a, _consts[30]))
	if kx != k {
		goto E
	}
	ky = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ky
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = r
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f0
	kz = Fn2593(m, b+1008, 72952, 5)
	a = m.M
	if kz != 0 {
		goto ar
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f2
	kA = Fn2593(m, b+976, 73024, 6)
	a = m.M
	if kA == 0 {
		goto F
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f4
	Fn176(m, b+3264, kB, b+960)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f6
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(cc)
	cd = e + cc
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[32]))))
	mo = *(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bp
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gb
	Fn1686(m, b+2512, b+944, b+928)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(bq+-1) {
		goto as
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto g
	}
	goto b
G:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fY
	p = bn
	r = cL
	goto D
H:
	Fn2501(m, 42, 68376)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 68376)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2501(m, 42, 68376)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2501(m, 42, 68376)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dl
	goto af
f:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ds
	goto ag
ah:
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aX == 0 {
		goto H
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX != 7 {
		goto at
	}
	mc = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(mc) == 0 {
		goto H
	}
at:
	ca = e + jq
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(ca)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eJ
	md = *(*float64)(unsafe.Add(a, uint32(ca)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = md
	jr = Fn2579(m, q, 0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	aY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(jr)
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aY
	Fn1694(m, b+3232, b+1248, b+1232, b+1216)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aZ
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eP
	V = base.I32_wrap_i64(aZ)
	if V < 6 {
		goto h
	}
	me = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(me) == 0) != 0 {
		goto h
	}
	if V|128 == 195 {
		goto h
	}
	a0 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a1
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a1
	Fn1127(m, b+3264, b+1200, b+1184)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = eT
au:
	a2 = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eX
	Fn1168(m, b+3264, b+1168, b+1152)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = a4
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eY
	W = base.I32_wrap_i64(a4)
	if W < 6 {
		goto i
	}
	mf = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mf) == 0) != 0 {
		goto i
	}
	if W|128 == 195 {
		goto i
	}
	a5 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a6
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a6
	Fn1127(m, b+3264, b+1136, b+1120)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e2
av:
	a7 = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a8
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a8
	Fn1168(m, b+3264, b+1104, b+1088)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = C
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e7
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if a9&4294967167 != 67 {
		goto aw
	}
	if C&4294967167 != 67 {
		goto j
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fb
	Fn2587(m, b+3264, b+1040, b+1024)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fd
K:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fk
	t = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = t
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if t&-129 != 67 {
		goto L
	}
	i = base.I32_trunc_sat_f64_u(ad)
	jz = *(*int32)(unsafe.Add(a, _consts[16]))
	if jz != i {
		goto ax
	}
	jA = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jA
ax:
	jB = *(*int32)(unsafe.Add(a, _consts[18]))
	if jB != i {
		goto ay
	}
	jC = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jC
ay:
	jD = *(*int32)(unsafe.Add(a, _consts[20]))
	if jD != i {
		goto az
	}
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jE
az:
	jF = *(*int32)(unsafe.Add(a, _consts[22]))
	if jF != i {
		goto aA
	}
	jG = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = jG
aA:
	jH = *(*int32)(unsafe.Add(a, _consts[24]))
	if jH != i {
		goto aB
	}
	jI = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = jI
aB:
	jJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if jJ != i {
		goto aC
	}
	jK = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = jK
aC:
	jL = *(*int32)(unsafe.Add(a, _consts[28]))
	if jL != i {
		goto aD
	}
	jM = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = jM
aD:
	jN = *(*int32)(unsafe.Add(a, _consts[30]))
	if jN != i {
		goto L
	}
	jO = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = jO
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ad
	p = t
	r = ad
	goto D
B:
	dz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dA
	Fn2612(m, b+3264, b+2048, 73216, 1302488)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = A
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dB
	if 1 < uint64(A+-1) {
		goto aE
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) != 1 {
		goto d
	}
aF:
	dE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dF
	Fn2612(m, b+3264, b+2016, 73216, 1302560)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = B
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dG
	if B == 0 {
		goto J
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 7 {
		goto aG
	}
	lU = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(lU) == 0 {
		goto J
	}
aG:
	b8 = e + iA
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dH
	lV = *(*float64)(unsafe.Add(a, uint32(b8)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = lV
	iB = Fn2579(m, q, 0)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(iB)
	ax = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ax
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dM
	Fn1694(m, b+3232, b+2000, b+1984, b+1968)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ay
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dN
	R = base.I32_wrap_i64(ay)
	if R < 6 {
		goto k
	}
	lW = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lW) == 0) != 0 {
		goto k
	}
	if R|128 == 195 {
		goto k
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = az
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dP
	aA = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = az
	Fn1127(m, b+3120, b+1952, b+1936)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
aH:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aB
	aC = 4681894783663210496
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aB
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dT
	Fn1168(m, b+3104, b+1920, b+1904)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if S < 6 {
		goto l
	}
	lX = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lX) == 0) != 0 {
		goto l
	}
	if S|128 == 195 {
		goto l
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aD
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dV
	aE = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aD
	Fn1127(m, b+3088, b+1888, b+1872)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
aI:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aF
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dZ
	aG = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aF
	Fn1168(m, b+3072, b+1856, b+1840)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if aI&4294967167 != 67 {
		goto aJ
	}
	if aH&4294967167 != 67 {
		goto m
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d3
	Fn2587(m, b+3056, b+1792, b+1776)
	a = m.M
M:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ea
	o = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o
	ab = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if o&-129 != 67 {
		goto N
	}
	g = base.I32_trunc_sat_f64_u(ab)
	iJ = *(*int32)(unsafe.Add(a, _consts[16]))
	if iJ != g {
		goto aK
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = iK
aK:
	iL = *(*int32)(unsafe.Add(a, _consts[18]))
	if iL != g {
		goto aL
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = iM
aL:
	iN = *(*int32)(unsafe.Add(a, _consts[20]))
	if iN != g {
		goto aM
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iO
aM:
	iP = *(*int32)(unsafe.Add(a, _consts[22]))
	if iP != g {
		goto aN
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = iQ
aN:
	iR = *(*int32)(unsafe.Add(a, _consts[24]))
	if iR != g {
		goto aO
	}
	iS = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = iS
aO:
	iT = *(*int32)(unsafe.Add(a, _consts[26]))
	if iT != g {
		goto aP
	}
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = iU
aP:
	iV = *(*int32)(unsafe.Add(a, _consts[28]))
	if iV != g {
		goto aQ
	}
	iW = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = iW
aQ:
	iX = *(*int32)(unsafe.Add(a, _consts[30]))
	if iX != g {
		goto N
	}
	iY = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = iY
N:
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ec
	Fn2612(m, b+3040, b+1760, 73232, 1302632)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	aJ = ed & 4294967167
	if aJ == 67 {
		goto aR
	}
	if aJ == 67 {
		goto aS
	}
	cI = float64(0)
aT:
	aV = o
	aW = 2
	cJ = ab
	cK = cI
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = cK
	bn = aV
	cL = cJ
	goto G
ai:
	if aw == 0 {
		goto d
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dy
	iw = Fn2487(m, b+2064)
	a = m.M
	if iw == 0 {
		goto d
	}
	goto B
aE:
	if A == 0 {
		goto d
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dD
	iy = Fn2487(m, b+2032)
	a = m.M
	if iy == 0 {
		goto d
	}
	goto aF
k:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dR
	goto aH
l:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dX
	goto aI
m:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d7
	Fn1004(m, b+3264, b+1824, b+1808)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d9
	goto M
aJ:
	if aI != 1 {
		goto m
	}
	if aH != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	lY = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(lY, lZ)
	goto M
aR:
	ee = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ef
	Fn2612(m, b+3024, b+1744, 73232, 1302704)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if aK == 0 {
		goto I
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK != 7 {
		goto aV
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(l7) == 0 {
		goto I
	}
aV:
	b9 = e + i1
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eg
	l8 = *(*float64)(unsafe.Add(a, uint32(b9)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = l8
	i2 = Fn2579(m, q, 0)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(i2)
	aL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aL
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = el
	Fn1694(m, b+3008, b+1728, b+1712, b+1696)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if T < 6 {
		goto n
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(l9) == 0) != 0 {
		goto n
	}
	if T|128 == 195 {
		goto n
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aM
	em = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = en
	aN = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aM
	Fn1127(m, b+2992, b+1680, b+1664)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
aW:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aO
	aP = 4681896432930652160
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aO
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = er
	Fn1168(m, b+2976, b+1648, b+1632)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if U < 6 {
		goto o
	}
	ma = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ma) == 0) != 0 {
		goto o
	}
	if U|128 == 195 {
		goto o
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aQ
	es = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = et
	aR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aQ
	Fn1127(m, b+2960, b+1616, b+1600)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
aX:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aS
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ex
	aT = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aS
	Fn1168(m, b+2944, b+1584, b+1568)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if o&4294967167 != 67 {
		goto aY
	}
	if aU&4294967167 != 67 {
		goto p
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eB
	Fn2587(m, b+2928, b+1520, b+1504)
	a = m.M
O:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eI
	s = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = s
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if s&-129 != 67 {
		goto P
	}
	h = base.I32_trunc_sat_f64_u(ac)
	ja = *(*int32)(unsafe.Add(a, _consts[16]))
	if ja != h {
		goto aZ
	}
	jb = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jb
aZ:
	jc = *(*int32)(unsafe.Add(a, _consts[18]))
	if jc != h {
		goto a0
	}
	jd = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jd
a0:
	je = *(*int32)(unsafe.Add(a, _consts[20]))
	if je != h {
		goto a1
	}
	jf = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jf
a1:
	jg = *(*int32)(unsafe.Add(a, _consts[22]))
	if jg != h {
		goto a2
	}
	jh = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = jh
a2:
	ji = *(*int32)(unsafe.Add(a, _consts[24]))
	if ji != h {
		goto a3
	}
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = jj
a3:
	jk = *(*int32)(unsafe.Add(a, _consts[26]))
	if jk != h {
		goto a4
	}
	jl = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = jl
a4:
	jm = *(*int32)(unsafe.Add(a, _consts[28]))
	if jm != h {
		goto a5
	}
	jn = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = jn
a5:
	jo = *(*int32)(unsafe.Add(a, _consts[30]))
	if jo != h {
		goto P
	}
	jp = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = jp
P:
	aV = s
	aW = s
	cJ = ac
	cK = ac
	goto aU
aS:
	cI = float64(1)
	goto aT
n:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ep
	goto aW
o:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ev
	goto aX
p:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eF
	Fn1004(m, b+3264, b+1552, b+1536)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eH
	goto O
aY:
	if o != 1 {
		goto p
	}
	if aU != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	mb = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(ab, mb)
	goto O
h:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = eV
	goto au
i:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e4
	goto av
j:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fh
	Fn1004(m, b+3264, b+1072, b+1056)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fj
	goto K
aw:
	if a9 != 1 {
		goto j
	}
	if C != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	mg = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	mh = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_add(mg, mh)
	goto K
C:
	cb = e + jT
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fl
	mj = *(*float64)(unsafe.Add(a, uint32(cb)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = mj
	jV = Fn2579(m, q, 0)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(jV)
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bb
	Fn1694(m, b+3232, b+1488, b+1472, b+1456)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bc
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fr
	X = base.I32_wrap_i64(bc)
	if X < 6 {
		goto q
	}
	mk = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mk) == 0) != 0 {
		goto q
	}
	if X|128 == 195 {
		goto q
	}
	bd = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = be
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = be
	Fn1127(m, b+3264, b+1440, b+1424)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fv
a6:
	bf = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bg
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fz
	Fn1168(m, b+3264, b+1408, b+1392)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bh
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fA
	Y = base.I32_wrap_i64(bh)
	if Y < 6 {
		goto r
	}
	ml = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ml) == 0) != 0 {
		goto r
	}
	if Y|128 == 195 {
		goto r
	}
	bi = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bj
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bj
	Fn1127(m, b+3264, b+1376, b+1360)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fE
a7:
	bk = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bl
	Fn1168(m, b+3264, b+1344, b+1328)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = D
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fJ
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if bm&4294967167 != 67 {
		goto a8
	}
	if D&4294967167 != 67 {
		goto s
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fN
	Fn2587(m, b+3264, b+1280, b+1264)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fP
Q:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fW
	u = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = u
	ae = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if u&-129 != 67 {
		goto R
	}
	j = base.I32_trunc_sat_f64_u(ae)
	j3 = *(*int32)(unsafe.Add(a, _consts[16]))
	if j3 != j {
		goto a9
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = j4
a9:
	j5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if j5 != j {
		goto ba
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = j6
ba:
	j7 = *(*int32)(unsafe.Add(a, _consts[20]))
	if j7 != j {
		goto bb
	}
	j8 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = j8
bb:
	j9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if j9 != j {
		goto bc
	}
	ka = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ka
bc:
	kb = *(*int32)(unsafe.Add(a, _consts[24]))
	if kb != j {
		goto bd
	}
	kc = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = kc
bd:
	kd = *(*int32)(unsafe.Add(a, _consts[26]))
	if kd != j {
		goto be
	}
	ke = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ke
be:
	kf = *(*int32)(unsafe.Add(a, _consts[28]))
	if kf != j {
		goto bf
	}
	kg = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = kg
bf:
	kh = *(*int32)(unsafe.Add(a, _consts[30]))
	if kh != j {
		goto R
	}
	ki = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ki
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = ae
	bn = u
	cL = ae
	goto G
q:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fx
	goto a6
r:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fG
	goto a7
s:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fT
	Fn1004(m, b+3264, b+1312, b+1296)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fV
	goto Q
a8:
	if bm != 1 {
		goto s
	}
	if D != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	mm = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	mn = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(mm, mn)
	goto Q
ar:
	kD = *(*int32)(unsafe.Add(a, uint32(d)))
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f8
	Fn167(m, b+2912, kD, b+992)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto F
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(ce)
	cf = e + ce
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(cf)+1136)))
	mp = *(*float64)(unsafe.Add(a, uint32(cf)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gg
	kH = Fn2593(m, b+896, 97496, 5)
	a = m.M
	if kH == 0 {
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(br+-1) {
		goto bg
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l6)))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto S
	}
c:
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gq
bh:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gu
	cg = b + 3264
	kL = 3
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<1)+uint32(_consts[1]))))
	Z = ch * 12
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	kM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	if uint32(kM) <= uint32(x) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2]))) = x + ci
	kN = *(*int32)(unsafe.Add(a, _consts[4]))
	kO = 7
	*(*uint8)(unsafe.Add(a, uint32(kN+int32(uint32(x)>>4)))) = uint8(kO)
	y = x
bj:
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_convert_i32_u(y)
	kQ = 0
	kR = *(*int32)(unsafe.Add(a, _consts[5]))
	z = kR + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(kL)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(kQ)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	cj = y + 16
	ck = 2147483647
	if uint32(cj) < uint32(ck) {
		goto bk
	}
	cl = ck
bl:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cl
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gw
	mq = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	l = e + base.I32_trunc_sat_f64_u(mq)
	kS = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(kS)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4679765029640208384
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = mr
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(gx)
	ms = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = ms
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(gy)
	kT = 3
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(kT)
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if cm != 0 {
		goto bm
	}
	kU = Fn2581(m, 104232)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(kU)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bt
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gB
	Fn1456(m, b+3264, b+832, 1067192, b+816)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
bn:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gC
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = v
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gH
	Fn1689(m, l4, b+800, b+784, b+768, b+752)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cn)
	co = e + cn
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[32]))))
	mt = *(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gM
	Fn1687(m, b+3264, b+736, b+720, b+704)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gO
	Fn2612(m, b+3264, b+688, 97888, 1302848)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bv
	if bo != 67 {
		goto T
	}
	n = base.I32_trunc_sat_f64_u(r)
	k0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if k0 != n {
		goto bo
	}
	k1 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = k1
bo:
	k2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if k2 != n {
		goto bp
	}
	k3 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = k3
bp:
	k4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if k4 != n {
		goto bq
	}
	k5 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = k5
bq:
	k6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if k6 != n {
		goto br
	}
	k7 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = k7
br:
	k8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if k8 != n {
		goto bs
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = k9
bs:
	la = *(*int32)(unsafe.Add(a, _consts[26]))
	if la != n {
		goto bt
	}
	lb = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = lb
bt:
	lc = *(*int32)(unsafe.Add(a, _consts[28]))
	if lc != n {
		goto bu
	}
	ld = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ld
bu:
	le = *(*int32)(unsafe.Add(a, _consts[30]))
	if le != n {
		goto T
	}
	lf = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = lf
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = p
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gT
	Fn1682(m, b+2464, b+672, b+656, b+640)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	lh = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	mu = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	af = base.F64_convert_i32_u(base.B2i32(lh != 7) | base.B2i32(base.I32_trunc_sat_f64_u(mu) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = af
	cS = float64(0)
	if base.F64_gt(af, cS)|base.F64_lt(af, cS) != 0 {
		goto bv
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gV
	cp = Fn2593(m, b+624, 72952, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(cp)
	if cp == 0 {
		goto bw
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	Fn2612(m, b+3264, b+608, 97888, 1302920)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bz
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gX
	Fn168(m, b+2880, b+592)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g3
	Fn1682(m, b+3264, b+576, b+560, b+544)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g5
bw:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g7
bv:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = F
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g8
	if 1 < uint64(F+-1) {
		goto bx
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		goto t
	}
U:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(bI+-1) {
		goto by
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) != 1 {
		goto u
	}
	goto b
as:
	if bq == 0 {
		goto g
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gd
	kG = Fn2487(m, b+912)
	a = m.M
	if kG != 0 {
		goto b
	}
	goto g
S:
	gj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gk
	Fn2612(m, b+3264, b+864, 73216, 1302776)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = E
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gl
	if 1 < uint64(E+-1) {
		goto bz
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto c
	}
bA:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bs
	goto bh
bg:
	if br == 0 {
		goto c
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gi
	kI = Fn2487(m, b+880)
	a = m.M
	if kI == 0 {
		goto c
	}
	goto S
bz:
	if E == 0 {
		goto c
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gn
	kK = Fn2487(m, b+848)
	a = m.M
	if kK == 0 {
		goto c
	}
	goto bA
bi:
	kP = Fn2503(m, ci, 7)
	a = m.M
	y = kP
	goto bj
bk:
	cl = cj
	goto bl
bm:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(cm)
	goto bn
t:
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hc
	cq = Fn2593(m, b+512, 73024, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_s(cq)
	if cq == 0 {
		goto bB
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	Fn2612(m, b+2896, b+496, 97888, 1302992)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = he
	mv = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bD
	if aa < 6 {
		goto v
	}
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mv) == 0) != 0 {
		goto v
	}
	if aa|128 == 195 {
		goto v
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bE
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hg
	bF = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn1127(m, b+3264, b+480, b+464)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
bC:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bG
	bH = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hk
	Fn1168(m, b+2864, b+448, b+432)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hq
	Fn1682(m, b+3264, b+416, b+400, b+384)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hs
bB:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hu
	goto U
bx:
	if F == 0 {
		goto t
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ha
	ll = Fn2487(m, b+528)
	a = m.M
	if ll != 0 {
		goto U
	}
	goto t
v:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hi
	goto bC
u:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	Fn2612(m, b+3264, b+352, 69736, 1303064)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = H
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hy
	Fn1682(m, b+2848, b+336, b+320, b+304)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	mw = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = mw
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bN)
	if uint32(base.I32_wrap_i64(bN)) < 3 {
		goto w
	}
	lt = 0
	cr = *(*int32)(unsafe.Add(a, _consts[36]))
	if cr == lt {
		goto w
	}
	if uint32(f) < uint32(cr) {
		goto bD
	}
	lu = *(*int32)(unsafe.Add(a, _consts[37]))
	cs = int32(uint32(f) >> 5)
	ct = lu + cs&134217472 + cs&224
	hz = *(*int64)(unsafe.Add(a, uint32(ct)))
	hA = *(*int64)(unsafe.Add(a, uint32(ct)+16))
	if hz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(hA^-1) == 0 {
		goto w
	}
bD:
	lv = *(*int32)(unsafe.Add(a, _consts[38]))
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(f)>>9)))) = uint8(lw)
w:
	bO = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bP
	lx = *(*int32)(unsafe.Add(a, uint32(d)))
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	hD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hE
	Fn283(m, b+3264, lx, b+288, b+272, b+256)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hG
	cu = Fn2593(m, b+240, 72952, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_s(cu)
	if cu == 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(cv)
	cw = e + cv
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+800)))
	mx = *(*float64)(unsafe.Add(a, uint32(cw)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = mx
	bR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bR
	bS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bQ
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hJ
	Fn1685(m, b+3264, b+224, b+208, b+192)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bU
	lA = Fn2579(m, b7+798, f)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(lA)
	lC = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if lC == 0 {
		goto ab
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hN
	Fn1531(m, b+3264, b+176, 98336, b+160, 1303136, 1)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hP
	lE = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if lE == 0 {
		goto aa
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hT
	Fn1531(m, b+3264, b+144, 98320, b+128, 1303208, 1)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hV
bE:
	lG = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = e + lG
	my = *(*float64)(unsafe.Add(a, uint32(cx)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = my
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bV
	bW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bW
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bX
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hY
	Fn1685(m, b+3232, b+112, b+96, b+80)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h0
	Fn2612(m, b+3264, b+64, 88264, 1303280)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn2612(m, b+3264, b+48, 97288, 1303352)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b))) = h4
	Fn1682(m, b+3264, b+32, b+16, b)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto b
by:
	if bI == 0 {
		goto u
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hw
	lq = Fn2487(m, b+368)
	a = m.M
	if lq != 0 {
		goto b
	}
	goto u
Y:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto Z
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aK, dd, de, ae, df, dg, dh, aL, di, dj, dk, aM, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, aN, dy, dz, aO, dA, dB int64
	var dC, dD, dE, r, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, aP, aQ, dV, aR, dW, dX, dY, dZ, j, d0, aS, aT int64
	var d1, d2, d3, d4, aU, d5, d6, aV, d7, d8, aW, d9, ea, aX, eb, ec int64
	var ed, ee, ef, aY, s, aZ, a0, eg, a1, eh, ei, ej, ek, el, a2, a3 int64
	var em, en, eo, ep, a4, a5, eq, er, es, et, a6, a7, a8, eu, ev, ew int64
	var ex, ey, a9, ez, ba, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, af, eQ, eR, eS, eT, eU, eV, K, bb, bc, eW int64
	var eX, bd, eY, eZ, e0, e1, e2, t, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, be, bf, fl, bg, fm, fn int64
	var fo, fp, fq, bh, u, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, bi, bj, fJ, bk, fK, fL, fM, fN, fO int64
	var fP, fQ, v, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, bl, bm, f9, bn, ga, gb, gc, gd, ge, ag, gf int64
	var gg, gh, gi, gj, gk, gl, bo, w, bp, bq, gm, gn, gp, gq, gr, ah int64
	var gs, gt, gu, gv, gw, br, gx, gy, bs, gz, gA, bt, bu, ai, aj, bv int64
	var bw, gB, gC, bx, gD, gE, gF, gG, x, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, by, bz, gZ, bA, g0 int64
	var g1, g2, g3, g4, ak, g5, g6, g7, al, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, bB, y, bC, bD, hp, hq int64
	var hr, hs, ht, P, am, hu, hv, an, Q, bE, hw, hx, hy, hz, hA, hB int64
	var hC, hD, bF, bG, R, bH, bI, hE, hF, hG, hH, hI, hJ, hK, bJ, hL int64
	var hM, bK, bL, hN, hO, bM, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, bN int64
	var is, b, d, bO, bP, ao, S, it, iu, iv, iw, h, ix, bQ, iy, bR int32
	var iz, g, iA, bS, iB, bT, bU, iC, iD, T, ap, iE, iF, U, V, iG int32
	var iH, iI, L, W, iJ, iK, iL, bV, bW, iM, iN, iO, iP, iQ, iR, bX int32
	var iS, iT, iU, iV, iW, iX, bY, iY, iZ, i0, i1, bZ, b0, aq, b1, z int32
	var b2, ar, i2, i3, i4, b3, i5, i6, i7, i8, i9, k, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, b4, b5, jr int32
	var X, l, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, b6, jL, jM, jN, jO, b7, b8, as, b9, at, jP int32
	var jQ, jR, ca, jS, jT, jU, jV, jW, jX, jY, cb, cc, cd, jZ, j0, j1 int32
	var j2, j3, j4, ce, E, j5, j6, j7, j8, j9, cf, A, cg, au, ka, kb int32
	var kc, ch, kd, ke, kf, kg, ci, B, cj, av, kh, ki, kj, ck, kk, kl int32
	var km, kn, cl, cm, aw, cn, co, C, cp, ax, ko, kp, kq, cq, kr, ks int32
	var kt, ku, kv, Y, F, kw, kx, e, cr, ay, ky, kz, kA, cs, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, ct, cu, az, cv, D, cw, aA, kK, kL int32
	var kM, cx, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, aB, cy, G int32
	var kY, kZ, f, cz, aC, k0, k1, k2, cA, k3, n, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, o, ll, lm, ln int32
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, aD, lB, aE int32
	var Z, lC, N, cB, lD, lE, lF, p, lG, lH, lI, lJ, lK, lL, lM, lN int32
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, cC, l4, cD int32
	var aa, l5, l6, l7, ab, aF, l8, l9, ma int32
	var mb, mc, cE, cF, md, cG, cH, me, cI, cJ, mf, mg, q, cK, mh, cL float64
	var ac, cM, cN, mi, cO, cP, mj, cQ, mk, ml, cR, mm, mn, cS, cT, mo float64
	var i, mp, mq, mr, H, ms, I, mt, cU, cV, mu, mv, cW, aG, cX, cY float64
	var cZ, c0, c1, c2, c3, c4, J, mw, c5, c6, c7, c8, mx, my, mz, c9 float64
	var aH, ad, aI, aJ, da, mA, db, mB, O, mC, dc float64
	_, _ = i9, j5
	c = 0
	is = m.G0
	b = is - 2496
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[1]))))
	ao = bO * 12
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	it = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	if uint32(it) <= uint32(S) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))) = S + bP
	iu = *(*int32)(unsafe.Add(a, _consts[4]))
	iv = 37
	*(*uint8)(unsafe.Add(a, uint32(iu+int32(uint32(S)>>4)))) = uint8(iv)
	h = S
an:
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ix+h))) = l1
	bQ = 0
	iy = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = iy + h + bQ
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bR)+16)) = uint8(bQ)
	iz = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(iz+h)+4)) = 1
	g = d + h
	mb = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = mb
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto h
	}
	iA = 0
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	if bS == iA {
		goto h
	}
	if uint32(h) < uint32(bS) {
		goto ao
	}
	iB = *(*int32)(unsafe.Add(a, _consts[37]))
	bT = int32(uint32(h) >> 5)
	bU = iB + bT&134217472 + bT&224
	dd = *(*int64)(unsafe.Add(a, uint32(bU)))
	de = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	if dd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(de^-1) == 0 {
		goto h
	}
ao:
	iC = *(*int32)(unsafe.Add(a, _consts[38]))
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(iC+int32(uint32(h)>>9)))) = uint8(iD)
h:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = d + T
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[39]))))
	if ae == 7 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	mc = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	cF = mc
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ae
	df = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dh
	Fn623(m, b+2480, T, b+1872, b+1856)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)))
	U = iF
ar:
	V = d + U
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[41]))))
	if iG == 7 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	md = *(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	cH = md
at:
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aL
	di = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dk
	Fn623(m, b+2480, U, b+1840, b+1824)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g)))
	L = iI
au:
	W = d + L
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[43]))))
	if iJ == 7 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	me = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	cJ = me
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(L)
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aM
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dn
	Fn623(m, b+2480, L, b+1808, b+1792)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = iL
ax:
	bW = d + bV
	do = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = do
	mf = *(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = mf
	iM = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if iM == 6 {
		goto ay
	}
	iN = *(*int32)(unsafe.Add(a, _consts[15]))
	iO = Fn2579(m, iN+866, h)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(iO)
ay:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ds
	Fn1700(m, b+2480, b+1776, b+1760)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = d + iR
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dt
	mg = *(*float64)(unsafe.Add(a, uint32(bX)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = mg
	iS = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if iS == 6 {
		goto az
	}
	iT = *(*int32)(unsafe.Add(a, _consts[15]))
	iU = Fn2579(m, iT+866, h)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(iU)
az:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dx
	Fn1700(m, b+2480, b+1744, b+1728)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 0
	q = float64(0)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	iX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = d + iX
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[49]))))
	cK = *(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aN
	if aN != 72 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	iY = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cK))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(iY)
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = q
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aO
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if dA != aO {
		goto aD
	}
	mh = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_lt(q, mh) != 0 {
		goto F
	}
d:
	jK = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = d + jK
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aW
	cP = *(*float64)(unsafe.Add(a, uint32(b6)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cP
	if aW != 72 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cP))))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(jL)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aX
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if eb != aX {
		goto aG
	}
	mj = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.F64_gt(mj, float64(0)) != 0 {
		goto G
	}
i:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eP
	Fn2612(m, b+2480, b+1520, 94816, 1188224)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = af
	mn = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = mn
	if 1 < uint64(af+-1) {
		goto aH
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto j
	}
H:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eV
	Fn2612(m, b+2480, b+1488, 97040, 1188296)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bb
	if K == 0 {
		goto k
	}
	if K != 7 {
		goto aI
	}
	mo = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(mo) == 0 {
		goto k
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	bc = K
	i = float64(0)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	E = base.I32_wrap_i64(bc)
	j5 = base.B2i32(E != 72)
	if E != 72 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	j6 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mp))))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(j6)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bd
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if eY != bd {
		goto aM
	}
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_lt(i, mq) != 0 {
		goto I
	}
k:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	m.G0 = b + 2496
	return
am:
	iw = Fn2503(m, bP, 37)
	a = m.M
	h = iw
	goto an
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cE = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	if base.I32_trunc_sat_f64_u(cE) == 0 {
		U = T
		goto ar
	}
	cF = cE
	goto aq
a:
	return
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cG = *(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		L = U
		goto au
	}
	cH = cG
	goto at
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cI = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		bV = L
		goto ax
	}
	cJ = cI
	goto aw
aN:
	Fn2501(m, 42, 67560)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dz
	Fn1690(m, b+2432, b+1712)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto aC
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(bZ)
	b0 = d + bZ
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[49]))))
	cL = *(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(aq)
	if aq != 72 {
		goto aO
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto J
	}
	z = base.I32_trunc_sat_f64_u(q)
aP:
	if 2147483646 < uint32(z) {
		goto K
	}
	if base.F64_ne(q, base.F64_convert_i32_u(z)) != 0 {
		goto K
	}
	b2 = base.I32_trunc_sat_f64_u(cL)
	ar = d + b2
	i2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(i2) <= uint32(z) {
		goto l
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(i3) <= uint32(z) {
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+i4+z<<3)))
	if r == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(r) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = r
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aQ
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dV
	if base.I32_wrap_i64(aQ) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(b2)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	Fn1583(m, b+2320, b+80, z)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
aR:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dY
n:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dZ
	j = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	i9 = base.B2i32(j&-129 != 67)
	if j&-129 != 67 {
		goto L
	}
	k = base.I32_trunc_sat_f64_u(ac)
	ja = *(*int32)(unsafe.Add(a, _consts[16]))
	if ja != k {
		goto aS
	}
	jb = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jb
aS:
	jc = *(*int32)(unsafe.Add(a, _consts[18]))
	if jc != k {
		goto aT
	}
	jd = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jd
aT:
	je = *(*int32)(unsafe.Add(a, _consts[20]))
	if je != k {
		goto aU
	}
	jf = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jf
aU:
	jg = *(*int32)(unsafe.Add(a, _consts[22]))
	if jg != k {
		goto aV
	}
	jh = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = jh
aV:
	ji = *(*int32)(unsafe.Add(a, _consts[24]))
	if ji != k {
		goto aW
	}
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = jj
aW:
	jk = *(*int32)(unsafe.Add(a, _consts[26]))
	if jk != k {
		goto aX
	}
	jl = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = jl
aX:
	jm = *(*int32)(unsafe.Add(a, _consts[28]))
	if jm != k {
		goto aY
	}
	jn = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = jn
aY:
	jo = *(*int32)(unsafe.Add(a, _consts[30]))
	if jo != k {
		goto L
	}
	jp = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = jp
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	Fn2612(m, b+2352, b+64, 96392, 1186496)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if aT != 1 {
		goto aZ
	}
	X = base.B2i32(aS == 1) & base.F64_eq(cN, cM)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_s(X)
	if X == 0 {
		goto N
	}
	if j&-129 != 67 {
		goto O
	}
	l = base.I32_trunc_sat_f64_u(ac)
	js = *(*int32)(unsafe.Add(a, _consts[16]))
	if js != l {
		goto a0
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jt
a0:
	ju = *(*int32)(unsafe.Add(a, _consts[18]))
	if ju != l {
		goto a1
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jv
a1:
	jw = *(*int32)(unsafe.Add(a, _consts[20]))
	if jw != l {
		goto a2
	}
	jx = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jx
a2:
	jy = *(*int32)(unsafe.Add(a, _consts[22]))
	if jy != l {
		goto a3
	}
	jz = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = jz
a3:
	jA = *(*int32)(unsafe.Add(a, _consts[24]))
	if jA != l {
		goto a4
	}
	jB = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = jB
a4:
	jC = *(*int32)(unsafe.Add(a, _consts[26]))
	if jC != l {
		goto a5
	}
	jD = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = jD
a5:
	jE = *(*int32)(unsafe.Add(a, _consts[28]))
	if jE != l {
		goto a6
	}
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = jF
a6:
	jG = *(*int32)(unsafe.Add(a, _consts[30]))
	if jG != l {
		goto O
	}
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = jH
O:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j
	if base.I32_wrap_i64(j) == 0 {
		goto aN
	}
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aU
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aV
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn1531(m, b+2304, b+16, 96392, b, 1186568, 1)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
N:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d8
	mi = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cO = base.F64_add(mi, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = cO
	q = cO
	goto aA
aD:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dE
	i0 = Fn2606(m, b+1696, b+1680)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if i0 != -1 {
		goto d
	}
	goto F
l:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aP
	goto m
aO:
	if aq&127 != 67 {
		goto a7
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	Fn1086(m, b+2480, b+144, b+128)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dO
	goto n
J:
	if base.F64_gt(q, float64(0)) != 0 {
		goto a8
	}
	b1 = 0
a9:
	z = b1
	goto aP
a8:
	b1 = -1
	goto a9
K:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	Fn1683(m, b+2336, b+112, b+96)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto n
aQ:
	if r&4398046511104 != 0 {
		b3 = b + 2480
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
a7:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dS
	Fn1683(m, b+2480, b+176, b+160)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dU
	goto n
aZ:
	b4 = base.I32_wrap_i64(aS)
	b5 = base.I32_wrap_i64(aT)
	if b5&-129 != 67 {
		goto ba
	}
	if b4&-129 == 67 {
		d1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
		jr = Fn2594(m, b+48, b+32)
		a = m.M
		X = jr
		goto M
	}
ba:
	if b5 != b4 {
		*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
		goto N
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(cN) == base.I32_trunc_sat_f64_u(cM))
	goto M
aE:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ea
	Fn1690(m, b+2448, b+1664)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto aF
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(b7)
	b8 = d + b7
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[49]))))
	cQ = *(*float64)(unsafe.Add(a, uint32(b8)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(as)
	if as != 72 {
		goto bb
	}
	b9 = base.I32_trunc_sat_f64_u(cQ)
	at = d + b9
	jP = *(*int32)(unsafe.Add(a, uint32(at)))
	if jP == 0 {
		goto bc
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if jQ != 0 {
		goto bd
	}
bc:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aY
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a0
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eg
	if base.I32_wrap_i64(a0) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(b9)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a1
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eh
	Fn1583(m, b+2480, b+1552, 0)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ej
be:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = el
P:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a6
	Fn2612(m, b+2480, b+1536, 96392, 1186640)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a8
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eu
	if base.I32_wrap_i64(a8) != 7 {
		goto i
	}
	mk = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(mk) != 0 {
		goto i
	}
	jW = *(*int32)(unsafe.Add(a, uint32(g)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ew
	Fn754(m, b+2480, jW, b+272)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ey
	Fn2612(m, b+2480, b+256, 96392, 1188152)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a9
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ez
	if base.I32_wrap_i64(a9) == 7 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	goto d
aG:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ef
	jN = Fn2606(m, b+1648, b+1632)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if jN != -1 {
		goto i
	}
	goto G
bb:
	if as&127 != 67 {
		goto bg
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a3
	em = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a3
	Fn1086(m, b+2480, b+1584, b+1568)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ep
	goto P
bd:
	jR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+jR)))
	if s == 0 {
		aZ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aZ
		*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aZ
		goto e
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2480)) = s
		goto e
	}
	if s&4398046511104 != 0 {
		ca = b + 2480
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
bg:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a5
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a5
	Fn1683(m, b+2480, b+1616, b+1600)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = et
	goto P
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	ml = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cb = base.I32_trunc_sat_f64_u(ml)
	if cb != 0 {
		goto bh
	}
	cR = float64(1)
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = cR
	if cb != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(cc)
	cd = d + cc
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[49]))))
	mm = *(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ba
	if ba != 72 {
		goto bj
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eB
	Fn1231(m, b+2480, b+192)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eD
bk:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eN
	goto d
bh:
	cR = float64(0)
	goto bi
bj:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eF
	Fn2612(m, b+2224, b+240, 112184, 1471184)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eJ
	Fn1693(m, b+2480, b+224, b+208)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eL
	goto bk
j:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eT
	goto H
aH:
	if af == 0 {
		goto j
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eR
	j3 = Fn2487(m, b+1504)
	a = m.M
	if j3 != 0 {
		goto H
	}
	goto j
bl:
	Fn2501(m, 42, 67560)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eX
	Fn1690(m, b+2464, b+1472)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto aL
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	if E != 72 {
		goto bm
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	A = base.I32_trunc_sat_f64_u(i)
bn:
	if 2147483646 < uint32(A) {
		goto R
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto R
	}
	mr = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	cg = base.I32_trunc_sat_f64_u(mr)
	au = d + cg
	ka = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(ka) <= uint32(A) {
		goto o
	}
	kb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(kb) <= uint32(A) {
		goto o
	}
	kc = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+kc+A<<3)))
	if t == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(t) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = t
p:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bf
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fl
	if base.I32_wrap_i64(bf) != 0 {
		goto bp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(cg)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bg
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fm
	Fn1583(m, b+2384, b+1328, A)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
bp:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fo
q:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fq
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	H = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = H
	if E != 72 {
		goto bq
	}
	if base.F64_gt(H, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto S
	}
	B = base.I32_trunc_sat_f64_u(H)
br:
	if 2147483646 < uint32(B) {
		goto T
	}
	if base.F64_ne(H, base.F64_convert_i32_u(B)) != 0 {
		goto T
	}
	ms = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	cj = base.I32_trunc_sat_f64_u(ms)
	av = d + cj
	kh = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(kh) <= uint32(B) {
		goto r
	}
	ki = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(ki) <= uint32(B) {
		goto r
	}
	kj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+kj+B<<3)))
	if u == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(u) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = u
s:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bj
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fJ
	if base.I32_wrap_i64(bj) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(cj)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bk
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fK
	Fn1583(m, b+2480, b+1216, B)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fM
bt:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fO
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(cl)
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fQ
	cm = d + cl
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+704)))
	I = *(*float64)(unsafe.Add(a, uint32(cm)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(aw) & 255
	cn = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if cn != 72 {
		goto bu
	}
	if aw&255 != 1 {
		goto u
	}
	if base.F64_gt(I, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto U
	}
	C = base.I32_trunc_sat_f64_u(I)
bv:
	if 2147483646 < uint32(C) {
		goto V
	}
	if base.F64_ne(I, base.F64_convert_i32_u(C)) != 0 {
		goto V
	}
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	cp = base.I32_trunc_sat_f64_u(mt)
	ax = d + cp
	ko = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ko) <= uint32(C) {
		goto v
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(kp) <= uint32(C) {
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+kq+C<<3)))
	if v == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(v) {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = v
w:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bm
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f9
	if base.I32_wrap_i64(bm) != 0 {
		goto bx
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(cp)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bn
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ga
	Fn1583(m, b+2480, b+1104, C)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gc
bx:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ge
x:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ag
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gf
	if 1 < uint64(ag+-1) {
		goto by
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		goto y
	}
W:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gj
	Y = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if Y != 33 {
		goto bz
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gl
	F = b + 2048
	kw = 0
	kx = m.G0
	e = kx - 48
	m.G0 = e
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	mu = *(*float64)(unsafe.Add(a, uint32(b+1072)))
	ay = cr + base.I32_trunc_sat_f64_u(mu)
	ky = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ky == kw {
		goto bA
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if kz != 0 {
		goto bB
	}
bA:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bo
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bo
f:
	bq = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bq
	gm = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gm
	cs = base.I32_wrap_i64(bq)
	if cs == 33 {
		goto bC
	}
	if cs != 6 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665034322607079424
X:
	m.G0 = e + 48
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gr
	kB = Fn2593(m, b+1056, 7560, 8)
	a = m.M
	aG = base.F64_convert_i32_s(kB)
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aG
	if base.F64_eq(aG, float64(0)) != 0 {
		goto bF
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ah
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gs
	if 1 < uint64(ah+-1) {
		goto bG
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) != 1 {
		goto z
	}
b:
	mC = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dc = base.F64_add(mC, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = dc
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	bc = ir
	i = dc
	goto aJ
aM:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e2
	j8 = Fn2606(m, b+1456, b+1440)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if j8 != -1 {
		goto k
	}
	goto I
o:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = be
	goto p
bm:
	if E&-129 != 67 {
		goto bH
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fc
	Fn1086(m, b+2480, b+1392, b+1376)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fe
	goto q
Q:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bI
	}
	cf = 0
bJ:
	A = cf
	goto bn
bI:
	cf = -1
	goto bJ
R:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e6
	Fn1683(m, b+2480, b+1360, b+1344)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e8
	goto q
bo:
	if t&4398046511104 != 0 {
		ch = b + 2480
		*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
bH:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fi
	Fn1683(m, b+2480, b+1424, b+1408)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fk
	goto q
r:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bi
	goto s
bq:
	if E&-129 != 67 {
		goto bK
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fA
	Fn1086(m, b+2480, b+1280, b+1264)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fC
	goto t
S:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bL
	}
	ci = 0
bM:
	B = ci
	goto br
bL:
	ci = -1
	goto bM
T:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fu
	Fn1683(m, b+2480, b+1248, b+1232)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fw
	goto t
bs:
	if u&4398046511104 != 0 {
		ck = b + 2480
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto s
bK:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fG
	Fn1683(m, b+2480, b+1312, b+1296)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fI
	goto t
v:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bl
	goto w
u:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f6
	Fn1683(m, b+2480, b+1168, b+1152)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f8
	goto x
bu:
	if cn&-129 != 67 {
		goto u
	}
	if aw&255 != 1 {
		goto u
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f0
	Fn1086(m, b+2480, b+1200, b+1184)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f2
	goto x
U:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bN
	}
	co = 0
bO:
	C = co
	goto bv
bN:
	co = -1
	goto bO
V:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fU
	Fn1683(m, b+2480, b+1136, b+1120)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fW
	goto x
bw:
	if v&4398046511104 != 0 {
		cq = b + 2480
		*(*int64)(unsafe.Add(a, uint32(cq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto w
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	goto W
by:
	if ag == 0 {
		goto y
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gh
	kv = Fn2487(m, b+1088)
	a = m.M
	if kv != 0 {
		goto W
	}
	goto y
bz:
	if Y == 6 {
		goto bP
	}
	cW = float64(0)
bQ:
	aG = cW
	goto bE
bB:
	kA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	w = *(*int64)(unsafe.Add(a, uint32(cr+kA)))
	if w == 0 {
		bp = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bp
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bp
		goto f
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
		goto f
	}
	if w&4398046511104 != 0 {
		Fn2482(m, e+32, w)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto f
bD:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665051914793123840
	goto X
bC:
	gn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gp
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	mv = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mv))
	goto X
bP:
	cW = float64(1)
	goto bQ
bF:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(br+-1) {
		goto bR
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto Y
	}
	goto b
z:
	kD = *(*int32)(unsafe.Add(a, uint32(g)))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gw
	Fn624(m, b+2480, kD, b+288)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto b
bG:
	if ah == 0 {
		goto z
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gu
	kC = Fn2487(m, b+304)
	a = m.M
	if kC != 0 {
		goto b
	}
	goto z
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(bs+-1) {
		goto bS
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto Z
	}
c:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hi
	Fn2612(m, b+2480, b+752, 73920, 1188728)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hk
	aB = b + 2432
bT:
	hl = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hm
bU:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if cy != 33 {
		goto bV
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ho
	G = b + 1968
	kY = 0
	kZ = m.G0
	f = kZ - 48
	m.G0 = f
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	my = *(*float64)(unsafe.Add(a, uint32(b+736)))
	aC = cz + base.I32_trunc_sat_f64_u(my)
	k0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if k0 == kY {
		goto bW
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if k1 != 0 {
		goto bX
	}
bW:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bB
g:
	bD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bD
	hp = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hp
	cA = base.I32_wrap_i64(bD)
	if cA == 33 {
		goto bY
	}
	if cA != 6 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(G))) = 4665034322607079424
aa:
	m.G0 = f + 48
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ht
	k3 = Fn2593(m, b+720, 7560, 8)
	a = m.M
	aH = base.F64_convert_i32_s(k3)
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aH
	if base.F64_eq(aH, float64(0)) != 0 {
		goto b1
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if P&-129 != 67 {
		goto b2
	}
	n = base.I32_trunc_sat_f64_u(ad)
	k4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if k4 != n {
		goto b3
	}
	k5 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = k5
b3:
	k6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if k6 != n {
		goto b4
	}
	k7 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = k7
b4:
	k8 = *(*int32)(unsafe.Add(a, _consts[20]))
	if k8 != n {
		goto b5
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = k9
b5:
	la = *(*int32)(unsafe.Add(a, _consts[22]))
	if la != n {
		goto b6
	}
	lb = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = lb
b6:
	lc = *(*int32)(unsafe.Add(a, _consts[24]))
	if lc != n {
		goto b7
	}
	ld = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ld
b7:
	le = *(*int32)(unsafe.Add(a, _consts[26]))
	if le != n {
		goto b8
	}
	lf = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = lf
b8:
	lg = *(*int32)(unsafe.Add(a, _consts[28]))
	if lg != n {
		goto b9
	}
	lh = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = lh
b9:
	li = *(*int32)(unsafe.Add(a, _consts[30]))
	if li != n {
		goto ca
	}
	lj = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = lj
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = ad
cb:
	bK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bL
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	Fn1501(m, b+2480, b+512, b+496)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bM
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hP
	if base.I32_wrap_i64(bM) == 1 {
		goto ab
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if lZ == 0 {
		goto bl
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hV
	Fn1126(m, b+2480, b+480, b+464, b+448)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hX
	ab = b + 2224
ac:
	il = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = il
	im = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = im
	aF = b + 2320
cc:
	in = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = in
	io = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = io
	l8 = *(*int32)(unsafe.Add(a, uint32(g)))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iq
	Fn624(m, b+2480, l8, b+320)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto b
bR:
	if br == 0 {
		goto b
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gy
	kF = Fn2487(m, b+1040)
	a = m.M
	if kF == 0 {
		goto b
	}
	goto Y
Z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bt
	Fn2612(m, b+2480, b+1008, 97112, 1188584)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aj
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bv
	bw = 4681110831872606208
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gC
	Fn1682(m, b+2032, b+992, b+976, b+960)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(bx+-1) {
		goto cd
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto c
	}
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ct)
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gG
	cu = d + ct
	az = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+704)))
	J = *(*float64)(unsafe.Add(a, uint32(cu)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(az) & 255
	if Y != 72 {
		goto cf
	}
	if az&255 != 1 {
		goto A
	}
	if base.F64_gt(J, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	D = base.I32_trunc_sat_f64_u(J)
cg:
	if 2147483646 < uint32(D) {
		goto ae
	}
	if base.F64_ne(J, base.F64_convert_i32_u(D)) != 0 {
		goto ae
	}
	mw = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cw = base.I32_trunc_sat_f64_u(mw)
	aA = d + cw
	kK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(kK) <= uint32(D) {
		goto B
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(kL) <= uint32(D) {
		goto B
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+kM+D<<3)))
	if x == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(x) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = x
C:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bz
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gZ
	if base.I32_wrap_i64(bz) != 0 {
		goto ci
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(cw)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g0
	Fn1583(m, b+2480, b+832, D)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g2
ci:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g4
D:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ak
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g5
	if 1 < uint64(ak+-1) {
		goto cj
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) != 1 {
		goto E
	}
af:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = al
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g8
	if 1 < uint64(al+-1) {
		goto ck
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto ag
	}
ah:
	kU = *(*int32)(unsafe.Add(a, uint32(g)))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hg
	Fn753(m, b+1984, kU, b+768)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if kW != 7 {
		goto b
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(mx) == 0 {
		goto bU
	}
	goto b
bS:
	if bs == 0 {
		goto c
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gA
	kG = Fn2487(m, b+1024)
	a = m.M
	if kG == 0 {
		goto c
	}
	goto Z
cd:
	if bx == 0 {
		goto c
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gE
	kJ = Fn2487(m, b+944)
	a = m.M
	if kJ == 0 {
		goto c
	}
	goto ce
B:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = by
	goto C
A:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gW
	Fn1683(m, b+2480, b+896, b+880)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gY
	goto D
cf:
	if Y&-129 != 67 {
		goto A
	}
	if az&255 != 1 {
		goto A
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gQ
	Fn1086(m, b+2480, b+928, b+912)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gS
	goto D
ad:
	if base.F64_gt(J, float64(0)) != 0 {
		goto cl
	}
	cv = 0
cm:
	D = cv
	goto cg
cl:
	cv = -1
	goto cm
ae:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gK
	Fn1683(m, b+2480, b+864, b+848)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gM
	goto D
ch:
	if x&4398046511104 != 0 {
		cx = b + 2480
		*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto af
cj:
	if ak == 0 {
		goto E
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g7
	kR = Fn2487(m, b+816)
	a = m.M
	if kR != 0 {
		goto af
	}
	goto E
ag:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hc
	Fn2612(m, b+2480, b+784, 92760, 1188656)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = he
	aB = b + 2320
	goto bT
ck:
	if al == 0 {
		goto ah
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ha
	kS = Fn2487(m, b+800)
	a = m.M
	if kS == 0 {
		goto ah
	}
	goto ag
bV:
	if cy == 6 {
		goto cn
	}
	c9 = float64(0)
co:
	aH = c9
	goto b0
bX:
	k2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	y = *(*int64)(unsafe.Add(a, uint32(cz+k2)))
	if y == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = bC
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bC
		goto g
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
		goto g
	}
	if y&4398046511104 != 0 {
		Fn2482(m, f+32, y)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
bZ:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(G))) = 4665051914793123840
	goto aa
bY:
	hq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hr
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	mz = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mz))
	goto aa
cn:
	c9 = float64(1)
	goto co
ab:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if cC == 72 {
		goto cp
	}
	if cC != 0 {
		goto cq
	}
	Fn2501(m, 42, 67560)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if lk != 72 {
		goto cr
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if am&-129 != 67 {
		goto ai
	}
	o = base.I32_trunc_sat_f64_u(aI)
	ll = *(*int32)(unsafe.Add(a, _consts[16]))
	if ll != o {
		goto cs
	}
	lm = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = lm
cs:
	ln = *(*int32)(unsafe.Add(a, _consts[18]))
	if ln != o {
		goto ct
	}
	lo = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = lo
ct:
	lp = *(*int32)(unsafe.Add(a, _consts[20]))
	if lp != o {
		goto cu
	}
	lq = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = lq
cu:
	lr = *(*int32)(unsafe.Add(a, _consts[22]))
	if lr != o {
		goto cv
	}
	ls = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ls
cv:
	lt = *(*int32)(unsafe.Add(a, _consts[24]))
	if lt != o {
		goto cw
	}
	lu = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = lu
cw:
	lv = *(*int32)(unsafe.Add(a, _consts[26]))
	if lv != o {
		goto cx
	}
	lw = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = lw
cx:
	lx = *(*int32)(unsafe.Add(a, _consts[28]))
	if lx != o {
		goto cy
	}
	ly = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ly
cy:
	lz = *(*int32)(unsafe.Add(a, _consts[30]))
	if lz != o {
		goto ai
	}
	lA = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = lA
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aI
	aD = Fn2481(m, ce, 72)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	aE = d + aD
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aD + 16
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	Z = Fn2481(m, ce, 72)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	N = d + Z
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Z + 16
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = cB
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hv
	Fn2575(m, Z, cB, b+624)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	an = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aD)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Q
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hB
	Fn1234(m, b+2480, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hD
	bJ = am
	da = aI
cz:
	if bJ == 1 {
		db = da
		goto cA
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hM
	Fn1001(m, b+2480, b+528)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	mA = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	db = mA
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(db, float64(-3))
	aF = b + 2368
	goto cc
b2:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = P
	if P != 1 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_add(ad, float64(1))
	goto ab
cr:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	Fn2612(m, b+2208, b+704, 112200, 1471328)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if R&-129 != 67 {
		goto aj
	}
	p = base.I32_trunc_sat_f64_u(aJ)
	lG = *(*int32)(unsafe.Add(a, _consts[16]))
	if lG != p {
		goto cB
	}
	lH = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = lH
cB:
	lI = *(*int32)(unsafe.Add(a, _consts[18]))
	if lI != p {
		goto cC
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = lJ
cC:
	lK = *(*int32)(unsafe.Add(a, _consts[20]))
	if lK != p {
		goto cD
	}
	lL = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = lL
cD:
	lM = *(*int32)(unsafe.Add(a, _consts[22]))
	if lM != p {
		goto cE
	}
	lN = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = lN
cE:
	lO = *(*int32)(unsafe.Add(a, _consts[24]))
	if lO != p {
		goto cF
	}
	lP = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = lP
cF:
	lQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if lQ != p {
		goto cG
	}
	lR = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = lR
cG:
	lS = *(*int32)(unsafe.Add(a, _consts[28]))
	if lS != p {
		goto cH
	}
	lT = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = lT
cH:
	lU = *(*int32)(unsafe.Add(a, _consts[30]))
	if lU != p {
		goto aj
	}
	lV = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = lV
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = R
	bH = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bH
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bI
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hI
	Fn1689(m, b+2480, b+688, b+672, b+656, b+640)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hK
	bJ = R
	da = aJ
	goto cz
cq:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ii
	Fn1126(m, b+2480, b+368, b+352, b+336)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ik
	ab = b + 2304
	goto ac
cp:
	mB = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	O = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	aa = base.I32_trunc_sat_f64_u(O)
cI:
	if 2147483646 < uint32(aa) {
		goto al
	}
	if base.F64_ne(O, base.F64_convert_i32_u(aa)) != 0 {
		goto al
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hZ
	Fn2578(m, base.I32_trunc_sat_f64_u(mB), aa, b+384)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h1
cJ:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ib
	ab = b + 2304
	goto ac
ak:
	if base.F64_gt(O, float64(0)) != 0 {
		goto cK
	}
	cD = 0
cL:
	aa = cD
	goto cI
cK:
	cD = -1
	goto cL
al:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h7
	Fn1126(m, b+2480, b+432, b+416, b+400)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h9
	goto cJ
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, X, aB, c4, c5, B, c6, c7, c8, c9, aC, aD, i, aE, aF, aG int64
	var da, e, db, dc, dd, de, C, df, dg, aH, dh, di, dj, dk, dl, dm int64
	var dn, D, do, dp, dq, dr, ds, dt, aI, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, aJ, dD, dE, aK, dF, dG, aL, dH, dI, aM, aN, aO, aP, aQ int64
	var aR, dJ, dK, dL, dM, dN, dO, dP, dQ, aS, aT, aU, aV, aW, aX, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aY int64
	var aZ, a0, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, E, a1, ei int64
	var ej, ek, el, em, en, eo, Y, ep, a2, eq, er, es, et, Z, eu, ev int64
	var ew, aa, ex, a3, a4, ey, ez, eA, eB, eC, ab, eD, eE, eF, a5, eG int64
	var a6, eH, eI, eJ, eK, eL, a7, eM, eN, a8, eO, eP, a9, ba, bb, bc int64
	var bd, be, bf, eQ, ac, bg, bh, bi, bj, eR, ad, bk, bl, bm, bn, eS int64
	var ae, bo, bp, bq, br, eT, af, eU, eV, eW, eX, eY, eZ, e0, e1, bs int64
	var bt, bu, bv, bw, e2, ag, bx, by, bz, bA, e3, ah, bB, bC, bD, bE int64
	var e4, ai, bF, bG, bH, bI, e5, aj, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, bJ, bK, bL, fk, fl, fm, fn, fo, fp, fq int64
	var bM, bN, fr, fs, ft, fu, fv, fw, bO, fx, fy, bP, fz, fA, bQ, fB int64
	var fC, fD, bR, fE, fF, fG, fH, fI, bS, fJ, fK, ak, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bT, bU, j int64
	var bV, bW, bX, f2, bY, bZ, f, f3, f4 int64
	var f5, b, k, c, F, f6, s, f7, f8, f9, b0, b1, b2, al, G, ga int32
	var gb, gc, t, H, b3, gd, ge, gf, gg, gh, am, gi, gj, gk, b4, b5 int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, o, gx, I, b6, gy int32
	var gz, gA, gB, b7, b8, an, J, gC, gD, gE, gF, p, gG, b9, K, ca int32
	var gH, gI, gJ, cb, cc, gK, L, gL, cd, gM, gN, gO, ce, cf, cg, gP int32
	var ch, gQ, ci, cj, ao, N, gR, gS, gT, gU, O, gV, gW, P, ck, cl int32
	var cm, Q, gX, gY, cn, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, l, hg, R, co, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, cp, cq, cr, hq, hr, hs, ht, cs, ct, hu, hv, hw, ap int32
	var aq, ar, hx, cu, cv, cw, as, S, hy, hz, hA, u, T, cx, hB, hC int32
	var hD, hE int32
	var g, h, U, cy, hF, hG, hH, cz, cA, at, cB, V, W, au, av, hI float64
	var hJ, cC, cD, cE, cF, aw, cG, cH, cI, hK, cJ, cK, cL, q, cM, ax float64
	var cN, cO, cP, ay, hL, hM, cQ, cR, v, w, x, y, z, A, cS, cT float64
	var r, cU, az, cV, hN, cW, cX, cY, hO, n, cZ, aA, c0, c1, c2, c3 float64
	var hP float64
	d = 0
	f5 = m.G0
	b = f5 - 2640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	c = k + l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = g
	X = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = X
	Fn319(m, b+2576, l1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	U = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = U
	aB = base.I64_extend_i32_u(s) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aB
	if 1 < uint32((s+-1)&255) {
		goto K
	}
	cy = float64(0)
	if base.F64_gt(U, cy)|base.F64_lt(U, cy) == 1 {
		goto p
	}
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = C
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = C
	Fn1693(m, l6, b+1488, b+1472)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
L:
	aH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	hG = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hG
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dh
	hH = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = hH
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto M
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) != 1 {
		goto c
	}
r:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dn
	Fn2612(m, b+2512, b+1440, 87936, 1277648)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = D
	do = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dt
	Fn1689(m, b+2208, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(aI+-1) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	at = float64(0)
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	b4 = base.F64_gt(cB, at) | base.F64_lt(cB, at)
	if b4 != 0 {
		goto O
	}
	V = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = V
	if b4 == 0 {
		au = V
		goto d
	}
	av = V
s:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dB
	Fn2612(m, b+2592, b+1312, 88816, 1277792)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	aJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dE
	hI = *(*float64)(unsafe.Add(a, uint32(c)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hI
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aK
	hJ = *(*float64)(unsafe.Add(a, uint32(c)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = hJ
	if aK != 6 {
		goto Q
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dG
	Fn1507(m, b+2176, b+1184)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(aL+-1) {
		goto R
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto t
	}
u:
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	o = Fn2481(m, gw, 72)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	I = k + o
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = o + 16
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d2
	Fn2575(m, o, b6, b+1040)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d4
	Fn2575(m, o, 1, b+1024)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d6
	Fn2575(m, o, 2, b+1008)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 3
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(o)
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aZ
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d9
	Fn1138(m, b+2624, b+992, b+976, b+960)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = eb
S:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ed
T:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ef
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[1]))))
	an = b7 * 12
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	gC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if uint32(gC) <= uint32(J) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2]))) = J + b8
	gD = *(*int32)(unsafe.Add(a, _consts[4]))
	gE = 72
	*(*uint8)(unsafe.Add(a, uint32(gD+int32(uint32(J)>>4)))) = uint8(gE)
	p = J
V:
	gG = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	K = b9 + p
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	ca = p + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, b9+ca, int32(0), int32(32))
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eh
	Fn2575(m, p, 0, b+944)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+p))) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(p)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a1
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a1
	em = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = em
	Fn1689(m, b+2624, b+928, b+912, b+896, b+880)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eo
	Fn2612(m, b+2624, b+864, 100040, 1277936)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Y
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ep
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cE = *(*float64)(unsafe.Add(a, uint32(l5)))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if Y != 1 {
		goto W
	}
	L = base.B2i32(a2 != 1) | base.F64_ne(cF, cE)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	aw = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = aw
	cG = float64(0)
	if base.F64_gt(aw, cG)|base.F64_lt(aw, cG) != 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = av
X:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Z
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eu
	if 1 < uint64(Z+-1) {
		goto Y
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		goto f
	}
v:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ab
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eD
	if 1 < uint64(ab+-1) {
		goto Z
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto g
	}
	ay = float64(9)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ay
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a5
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eG
	ch = b + 2544
	gQ = 2
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[1]))))
	ao = ci * 12
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	gR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	if uint32(gR) <= uint32(N) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))) = N + cj
	gS = *(*int32)(unsafe.Add(a, _consts[4]))
	gT = 7
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(N)>>4)))) = uint8(gT)
	O = N
ab:
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_convert_i32_u(O)
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[5]))
	P = gW + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(gQ)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(gV)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	ck = O + 16
	cl = 2147483647
	if uint32(ck) < uint32(cl) {
		goto ac
	}
	cm = cl
ad:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cm
	hL = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	Q = k + base.I32_trunc_sat_f64_u(hL)
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(gX)
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = 0
	gY = 1
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(gY)
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	if cn != 0 {
		goto ae
	}
	gZ = Fn2581(m, 101160)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(gZ)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eJ
	Fn1456(m, b+2624, b+736, 1065968, b+720)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = h
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eL
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3056)))
	hM = *(*float64)(unsafe.Add(a, uint32(c)+3048))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a7
	if a7 != 6 {
		goto ag
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eN
	Fn1507(m, b+2064, b+640)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(a8+-1) {
		goto ah
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto x
	}
y:
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	l = Fn2481(m, hf, 72)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	R = k + l
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l + 16
	co = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fd
	Fn2575(m, l, co, b+544)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ff
	Fn2575(m, l, 1, b+528)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fh
	Fn2575(m, l, 2, b+512)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fj
	Fn2575(m, l, 3, b+496)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 4
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1976)) = base.F64_convert_i32_u(l)
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bK
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fm
	Fn1138(m, b+2624, b+480, b+464, b+448)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fo
ai:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fq
aj:
	bM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bN
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	Fn634(m, b+2624, l1, b+432, b+416, b+400, b+384)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bO+-1) {
		goto ak
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l4)))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto z
	}
b:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hw == 0 {
		goto al
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fX
	ap = b + 16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto A
	}
	if aq&2147483519 == 67 {
		goto A
	}
	hP = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hP) != 0) != 0 {
		ar = ap
		goto am
	}
A:
	ar = b
am:
	fY = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fZ
an:
	m.G0 = b + 2640
	return
a:
	return
p:
	f8 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if f8 != 0 {
		goto ao
	}
	hF = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(hF) == 0 {
		goto ap
	}
ao:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	Fn1693(m, b+2624, b+1680, b+1664)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l6))) = c9
	goto L
K:
	if s&255 == 0 {
		goto q
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c5
	f7 = Fn2487(m, b+1696)
	a = m.M
	if f7 == 0 {
		goto q
	}
	goto p
ap:
	b0 = 72
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[1]))))
	al = b1 * 12
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	ga = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if uint32(ga) <= uint32(G) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2]))) = G + b2
	gb = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(G)>>4)))) = uint8(b0)
	t = G
ar:
	H = k + t
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t + 16
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	aC = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aC
	Fn2574(m, t, b3, b+1648)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i
	aE = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(t)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aG
	da = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = da
	Fn776(m, b+2592, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	db = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dc
	Fn984(m, b+2304, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = de
	Fn2499(m, b+1504)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	gc = Fn2503(m, b2, b0)
	a = m.M
	t = gc
	goto ar
c:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dl
	goto r
M:
	if am&255 == 0 {
		goto c
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dj
	gi = Fn2487(m, b+1456)
	a = m.M
	if gi != 0 {
		goto r
	}
	goto c
as:
	Fn2501(m, 42, 67560)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if gl == 0 {
		goto as
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dz
	Fn1531(m, b+2560, b+1344, 87936, b+1328, 1277720, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	gn = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(gn)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	av = au
	goto s
N:
	if aI != 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4607182418800017408
	au = float64(1)
	goto d
O:
	V = at
	goto P
at:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dv
	b5 = Fn2487(m, b+1360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if b5 != 0 {
		goto au
	}
	W = float64(1)
av:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = W
	if b5 != 0 {
		av = W
		goto s
	}
	au = W
	goto d
au:
	W = float64(0)
	goto av
Q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aS
	Fn2612(m, b+2432, b+1296, 69336, 1476656)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aW
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aU
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dY
	Fn2440(m, b+2624, b+1280, b+1264, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d0
	goto T
t:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aM
	Fn2612(m, b+2464, b+1152, 69336, 1277864)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aO
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dQ
	Fn2440(m, b+2496, b+1136, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto S
R:
	if aL == 0 {
		goto u
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dI
	gq = Fn2487(m, b+1168)
	a = m.M
	if gq == 0 {
		goto u
	}
	goto t
U:
	gF = Fn2503(m, b8, 72)
	a = m.M
	p = gF
	goto V
W:
	cb = base.I32_wrap_i64(a2)
	cc = base.I32_wrap_i64(Y)
	if cc&-129 != 67 {
		goto aw
	}
	if cb&-129 == 67 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = eq
		er = *(*int64)(unsafe.Add(a, uint32(b)+2592))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = er
		es = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = es
		et = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = et
		gK = Fn2594(m, b+848, b+832)
		a = m.M
		L = base.B2i32(gK == 0)
		goto e
	}
aw:
	if cc != cb {
		L = 1
		goto e
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(cF) != base.I32_trunc_sat_f64_u(cE))
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = h
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if aa == 7 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	hK = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	cL = hK
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ex
	Fn2612(m, b+2624, b+800, 87936, 1278008)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	Fn2612(m, b+2448, b+784, 87784, 1278080)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if ey == 1 {
		ce = b + 2448
		goto az
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eA
	Fn1001(m, b+2624, b+768)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ce = b + 2624
az:
	q = *(*float64)(unsafe.Add(a, uint32(ce)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(cg & 1)
aC:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eC
	goto v
Y:
	if Z == 0 {
		goto f
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ew
	gL = Fn2487(m, b+816)
	a = m.M
	if gL != 0 {
		goto v
	}
	goto f
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	cd = base.I32_trunc_sat_f64_u(cJ)
	if cd != 0 {
		goto aD
	}
	cK = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cK
	if cd == 0 {
		goto aC
	}
	cL = cJ
	goto ay
aD:
	cK = float64(1)
	goto aE
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		cf = 0
		goto aF
	}
	cM = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cM)), q)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto aG
	}
	cN = ax
aH:
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cN))
aF:
	cg = cf
	goto aB
aG:
	cN = base.F64_add(ax, cM)
	goto aH
g:
	ay = float64(8)
	goto w
Z:
	if ab == 0 {
		goto g
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	gP = Fn2487(m, b+752)
	a = m.M
	if gP == 0 {
		goto g
	}
	ay = float64(9)
	goto w
aa:
	gU = Fn2503(m, cj, 7)
	a = m.M
	O = gU
	goto ab
ac:
	cm = ck
	goto ad
ae:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(cn)
	goto af
ag:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bs
	Fn2612(m, b+2400, b+704, 69336, 1476728)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = -2190227162529792
	switch F + -1 {
	case 0:
		goto aI
	default:
	case 3:
		goto aJ
	}
aK:
	ag = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ag
	y = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	by = bx + -1
	if 3 < uint64(by) {
		goto h
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aL
	}
	bz = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bz) {
		goto aM
	}
	bA = bz
aN:
	ah = bA
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ah
	z = *(*float64)(unsafe.Add(a, uint32(l6)))
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto i
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aO
	}
	bD = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bD) {
		goto aP
	}
	bE = bD
aQ:
	ai = bE
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ai
	A = *(*float64)(unsafe.Add(a, uint32(l5)))
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto j
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aR
	}
	bH = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(bH) {
		goto aS
	}
	bI = bH
aT:
	aj = bI
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aj
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fb
	Fn1718(m, b+2480, b+688, b+672, b+656, 5, b+1920)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto aj
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	Fn2612(m, b+2624, b+608, 69336, 1278152)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bb
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = -2190227162529792
	switch F + -1 {
	case 0:
		goto aU
	default:
	case 3:
		goto aV
	}
aW:
	ac = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ac
	v = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto k
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aX
	}
	bi = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(bi) {
		goto aY
	}
	bj = bi
aZ:
	ad = bj
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ad
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto l
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a0
	}
	bm = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bm) {
		goto a1
	}
	bn = bm
a2:
	ae = bn
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ae
	x = *(*float64)(unsafe.Add(a, uint32(l5)))
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bp = bo + -1
	if 3 < uint64(bp) {
		goto m
	}
	switch base.I32_wrap_i64(bp) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a3
	}
	bq = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(bq) {
		goto a4
	}
	br = bq
a5:
	af = br
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = af
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eZ
	Fn1718(m, b+2624, b+592, b+576, b+560, 5, b+2008)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e1
	goto ai
ah:
	if a8 == 0 {
		goto y
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eP
	g2 = Fn2487(m, b+624)
	a = m.M
	if g2 == 0 {
		goto y
	}
	goto x
aV:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aW
	}
a6:
	eQ = Fn2603(m, g)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ac = eQ
	goto F
aU:
	be = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(be) {
		goto a7
	}
	bf = be
a8:
	ac = bf
	goto F
a7:
	bf = 9221120237041090560
	goto a8
k:
	ad = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto G
aX:
	if base.F64_ge(v, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto k
	}
a9:
	eR = Fn2603(m, v)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	ad = eR
	goto G
aY:
	bj = 9221120237041090560
	goto aZ
l:
	ae = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto H
a0:
	if base.F64_ge(w, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto l
	}
ba:
	eS = Fn2603(m, w)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	ae = eS
	goto H
a1:
	bn = 9221120237041090560
	goto a2
m:
	af = bo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto I
a3:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto m
	}
bb:
	eT = Fn2603(m, x)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	af = eT
	goto I
a4:
	br = 9221120237041090560
	goto a5
aJ:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aK
	}
bc:
	e2 = Fn2603(m, g)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	ag = e2
	goto B
aI:
	bv = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bv) {
		goto bd
	}
	bw = bv
be:
	ag = bw
	goto B
bd:
	bw = 9221120237041090560
	goto be
h:
	ah = bx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto C
aL:
	if base.F64_ge(y, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto h
	}
bf:
	e3 = Fn2603(m, y)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	ah = e3
	goto C
aM:
	bA = 9221120237041090560
	goto aN
i:
	ai = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto D
aO:
	if base.F64_ge(z, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto i
	}
bg:
	e4 = Fn2603(m, z)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ai = e4
	goto D
aP:
	bE = 9221120237041090560
	goto aQ
j:
	aj = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto E
aR:
	if base.F64_ge(A, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto j
	}
bh:
	e5 = Fn2603(m, A)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	aj = e5
	goto E
aS:
	bI = 9221120237041090560
	goto aT
bi:
	cu = 72
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[1]))))
	as = cv * 12
	S = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	hy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	if uint32(hy) <= uint32(S) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2]))) = S + cw
	hz = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(S)>>4)))) = uint8(cu)
	u = S
bk:
	T = k + u
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u + 16
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	bT = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bT
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	Fn2574(m, u, cx, b+176)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = j
	bV = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(u)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f2
	Fn776(m, b+2624, b+160, b+144, b+128, b+112)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bZ
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	Fn984(m, b+1760, b+96, b+80, b+64, b+48)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f4
	Fn2499(m, b+32)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn2501(m, 42, 67560)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if F == 0 {
		goto bl
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bP
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fA
	bQ = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	Fn1139(m, b+2416, b+352, b+336, -1554927784)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if fB == 1 {
		cp = b + 2416
		goto bm
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fD
	Fn1001(m, b+1856, b+320)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	cp = b + 1856
bm:
	r = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_s(cr | 2048)
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bR
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fG
	Fn1531(m, b+2624, b+304, 32800, b+288, 1278224, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	if hr != 7 {
		goto bp
	}
	hN = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	if base.I32_trunc_sat_f64_u(hN) == 0 {
		goto bi
	}
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = U
	if 1 < uint32((s+-1)&255) {
		goto bq
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		goto n
	}
J:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ak
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fL
	if 1 < uint64(ak+-1) {
		goto br
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) != 1 {
		goto o
	}
	goto b
ak:
	if bO == 0 {
		goto b
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fy
	hn = Fn2487(m, b+368)
	a = m.M
	if hn == 0 {
		goto b
	}
	goto z
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		cq = 0
		goto bs
	}
	cU = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cU)), r)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bt
	}
	cV = az
bu:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
bs:
	cr = cq
	goto bo
bt:
	cV = base.F64_add(az, cU)
	goto bu
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = h
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bS
	cY = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cY
	if bS == 1 {
		n = cY
		goto bv
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fK
	Fn1001(m, b+2624, b+256)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	n = hO
bv:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	ct = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if ct&127 != 0 {
		goto by
	}
	c1 = float64(0)
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c1
	goto J
bq:
	if s&255 == 0 {
		goto n
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fI
	hs = Fn2487(m, b+272)
	a = m.M
	if hs != 0 {
		goto J
	}
	goto n
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		cs = 0
		goto bA
	}
	cZ = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cZ)), n)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto bB
	}
	c0 = aA
bC:
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
bA:
	ct = cs
	goto bx
bB:
	c0 = base.F64_add(aA, cZ)
	goto bC
by:
	c1 = float64(1)
	goto bz
o:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fT
	Fn635(m, b+2624, l1, b+224, b+208, b+192)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto b
br:
	if ak == 0 {
		goto o
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fN
	hu = Fn2487(m, b+240)
	a = m.M
	if hu != 0 {
		goto b
	}
	goto o
al:
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f1
	goto an
bj:
	hA = Fn2503(m, cw, cu)
	a = m.M
	u = hA
	goto bk
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gy, ax, gz, cb, cc, gA, ef, cd, eg, eh, ei, ej, gB, ek, el, em int32
	var en, eo, ep, eq, gC, gD, er, ce, gE, b, k, c, e, L, n, cf int32
	var p, d, i, g, H, I, J, ay, aj, ak, h, a1, gF, cg, es, gG int32
	var gH, gI, gJ, ch, et, oI, gK, ci, gL, gM, gN, gO, oJ, cj, a2, oK int32
	var a3, oL, gP, gQ, oM, gR, oN, gS, gT, oO, gU, oP, gV, gW, oQ, gX int32
	var oR, eu, ev, ck, cl, gY, oS, oT, gZ, g0, g1, g2, g3, g4, ew, g5 int32
	var oU, g6, g7, oV, g8, g9, ha, cm, oW, cn, a4, oX, a5, oY, hb, hc int32
	var oZ, hd, o0, he, hf, o1, hg, o2, hh, hi, o3, hj, o4, ex, hk, co int32
	var hl, hm, o5, hn, o6, ho, cp, hp, hq, hr, hs, cq, ey, o7, ht, cr int32
	var hu, hv, hw, hx, o8, cs, a6, o9, a7, pa, hy, hz, pb, hA, pc, hB int32
	var hC, pd, hD, pe, hE, hF, pf, hG, pg, ez, eA, ct, cu, hH, ph, pi int32
	var hI, hJ, hK, hL, pj, cv, a8, hM, eB, eC, al, hN, hO, eD, cw, hP int32
	var hQ, hR, hS, cx, a9, pk, ba, pl, hT, hU, pm, hV, pn, hW, hX, po int32
	var hY, pp, hZ, h0, pq, h1, pr, eE, h2, cy, h3, h4, ps, h5, pt, h6 int32
	var am, eF, cz, cA, h7, az, V, W, eG, aA, h8, h9, cB, bb, pu, bc int32
	var pv, ia, ib, pw, ic, px, id, ie, py, ig, pz, ih, ii, pA, ij, pB int32
	var eH, eI, cC, cD, ik, pC, pD, eJ, il, X, im, in, pE, pF, io, cE int32
	var bd, pG, be, pH, ip, iq, pI, ir, pJ, is, it, pK, iu, pL, iv, iw int32
	var pM, ix, pN, eK, iy, eL, cF, cG, iz, pO, pP, iA, iB, pQ, eM, cH int32
	var bf, pR, bg, pS, iC, iD, pT, iE, pU, iF, iG, pV, iH, pW, iI, iJ int32
	var pX, iK, pY, eN, eO, cI, cJ, iL, pZ, p0, iM, iN, p1, iO, an, Y int32
	var Z, eP, aB, p2, eQ, cK, bh, p3, bi, p4, iP, iQ, p5, iR, p6, iS int32
	var iT, p7, iU, p8, iV, iW, p9, iX, qa, eR, eS, cL, cM, iY, qb, qc int32
	var iZ, i0, aa, i1, i2, qd, qe, i3, cN, bj, qf, bk, qg, i4, i5, qh int32
	var i6, qi, i7, i8, qj, i9, qk, ja, jb, ql, jc, qm, eT, jd, eU, cO int32
	var cP, je, qn, qo, jf, jg, qp, eV, cQ, bl, qq, bm, qr, jh, ji, qs int32
	var jj, qt, jk, jl, qu, jm, qv, jn, jo, qw, jp, qx, eW, eX, cR, cS int32
	var jq, qy, qz, jr, js, qA, jt, ao, cT, ab, eY, aC, qB, eZ, cU, bn int32
	var qC, bo, qD, ju, jv, qE, jw, qF, jx, jy, qG, jz, qH, jA, jB, qI int32
	var jC, qJ, e0, e1, cV, cW, jD, qK, qL, jE, jF, ac, jG, jH, qM, qN int32
	var jI, jJ, jK, cX, bp, qO, bq, qP, jL, jM, qQ, jN, qR, jO, jP, qS int32
	var jQ, qT, jR, jS, qU, jT, qV, e2, e3, cY, cZ, jU, qW, qX, jV, jW int32
	var qY, e4, c0, br, qZ, bs, q0, jX, jY, q1, jZ, q2, j0, j1, q3, j2 int32
	var q4, j3, j4, q5, j5, q6, e5, j6, q7, j7, e6, c1, c2, j8, q8, q9 int32
	var j9, ka, ad, K, N, ae, aD, ra, e7, c3, bt, rb, bu, rc, kb, kc int32
	var rd, kd, re, ke, kf, rf, kg, rg, kh, ki, rh, kj, ri, e8, e9, c4 int32
	var c5, kk, rj, rk, kl, km, af, kn, ko, rl, rm, kp, c6, bv, rn, bw int32
	var ro, kq, kr, rp, ks, rq, kt, ku, rr, kv, rs, kw, kx, rt, ky, ru int32
	var fa, kz, fb, c7, c8, kA, rv, rw, kB, kC, rx, fc, c9, bx, ry, by int32
	var rz, kD, kE, rA, kF, rB, kG, kH, rC, kI, rD, kJ, kK, rE, kL, rF int32
	var fd, fe, da, db, kM, rG, rH, kN, kO, rI, kP, aE, ff, kQ, kR, dc int32
	var dd, de, bz, rJ, bA, rK, kS, kT, rL, kU, rM, kV, kW, rN, kX, rO int32
	var kY, kZ, rP, k0, rQ, fg, k1, df, k2, k3, rR, k4, rS, k5, k6, k7 int32
	var fh, rT, dg, fi, k8, rU, k9, bB, la, dh, di, fj, dj, dk, rV, lb int32
	var fk, rW, lc, rX, dl, bC, rY, bD, rZ, ld, le, r0, lf, r1, lg, lh int32
	var r2, li, r3, lj, lk, r4, ll, r5, fl, fm, dm, dn, lm, r6, r7, ln int32
	var lo, ap, fn, bE, lp, lq, fo, bF, fp, fq, lr, r8, ls, bG, do, r9 int32
	var lt, dp, bH, sa, bI, sb, lu, lv, sc, lw, sd, lx, ly, se, lz, sf int32
	var lA, lB, sg, lC, sh, fr, fs, dq, dr, lD, si, sj, lE, lF, ft, bJ int32
	var u, ds, bK, sk, bL, sl, lG, lH, sm, lI, sn, lJ, lK, so, lL, sp int32
	var lM, lN, sq, lO, sr, fu, fv, dt, du, lP, ss, st, lQ, lR, bM, lS int32
	var lT, fw, fx, dv, dw, lU, su, fy, fz, fA, sv, fB, aF, bN, lV, lW int32
	var dx, bO, sw, bP, sx, lX, lY, sy, lZ, sz, l4, l5, sA, l6, sB, l7 int32
	var l8, sC, l9, sD, fC, fD, dy, dz, ma, sE, sF, fE, mb, mc, dA, bQ int32
	var sG, bR, sH, md, me, sI, mf, sJ, mg, mh, sK, mi, sL, mj, mk, sM int32
	var ml, sN, fF, fG, dB, dC, mm, sO, sP, mn, mo, dD, dE, dF, ag, fH int32
	var aq, fI, ar, fJ, fK, dG, mp, mq, mr, fL, dH, ms, aG, mt, mu, mv int32
	var dI, mw, mx, my, dJ, dK, fM, mz, sQ, mA, mB, mC, sR, sS, fN, fO int32
	var fP, fQ, sT, dL, aH, O, fR, dM, dN, fS, mD, sU, mE, mF, sV, sW int32
	var fT, fU, fV, fW, sX, aI, aJ, as, bS, aK, at, dO, sY, mG, sZ, mH int32
	var dP, bT, s0, bU, s1, mI, mJ, s2, mK, s3, mL, mM, s4, mN, s5, mO int32
	var mP, s6, mQ, s7, fX, fY, dQ, dR, mR, s8, s9, mS, mT, mU, mV, bV int32
	var mW, mX, aL, mY, fZ, f0, dS, mZ, m0, f1, ta, m1, dT, bW, tb, bX int32
	var tc, m2, m3, td, m4, te, m5, m6, tf, m7, tg, m8, m9, th, na, ti int32
	var f2, nb, dU, nc, nd, tj, ne, tk, nf, ng, f3, f4, nh, dV, ni, f5 int32
	var f6, tl, nj, dW, bY, tm, bZ, tn, nk, nl, to, nm, tp, nn, no, tq int32
	var np, tr, nq, nr, ts, ns, tt, f7, nt, dX, nu, nv, tu, nw, tv, nx int32
	var dY, ny, dZ, b0, tw, b1, tx, nz, nA, ty, nB, tz, nC, nD, tA, nE int32
	var tB, nF, nG, tC, nH, tD, f8, f9, d0, d1, nI, tE, tF, nJ, nK, b2 int32
	var au, aM, nL, ah, ga, ai, tG, tH, nM, nN, nO, nP, nQ, nR, d2, nS int32
	var nT, nU, gb, nV, tI, nW, nX, tJ, nY, aN, av, aO, aP, aQ, aR, b3 int32
	var aS, aT, aU, aV, aW, aX, aY, b4, b5, aZ, aw, nZ, f, P, j, l int32
	var Q, R, v, q, w, x, S, T, U, n0, o, d3, gc, gd, d4, ge int32
	var d5, d6, n1, gf, tK, d7, b6, tL, b7, tM, n2, n3, tN, n4, tO, n5 int32
	var n6, tP, n7, tQ, n8, n9, tR, oa, tS, gg, ob, d8, oc, od, tT, oe int32
	var tU, of, og, oh, gh, tV, gi, b8, gj, gk, tW, gl, tX, oi, oj, d9 int32
	var ea, gm, gn, gp, gq, gr, gs, gt, tY, gu, eb, ec, ed, b9, tZ, ca int32
	var t0, ok, ol, t1, om, t2, on, oo, t3, op, t4, oq, or, t5, os, t6 int32
	var gv, ot, ee, ou, ov, t7, ow, t8, ox, oy, t9, oz, oA, ua, ub, oB int32
	var oC, uc, ud, ue, uf, oD, y, z, A, r, s, B, C, D, E, F int32
	var G, t, gw, a0, ug, uh, ui, uj, uk, ul int32
	var oE, um, gx, oF, oG, oH int64
	_, _ = oW, rX
	gy = m.G0
	ax = (gy - 704) & -64
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(ax)+52)) = l2
	if l1 != 0 {
		goto U
	}
	gz = 0
V:
	cb = 0
	cc = 1
	gA = l2 << (uint(cc) % 32)
	ef = l0
	cd = l1
	eg = l2
	eh = l3
	ei = gy
	ej = ax
	gB = gz
	ek = cb - l2
	el = l2 & 3
	em = l2 & -4
	en = l2 + -1
	eo = gA
	ep = cb - gA
	eq = cb
	gC = cc
	gD = cc
	er = cc
	ce = cb
W:
	gE = cd - ce
	if uint32(gE) < 25 {
		f = ef
		P = cd
		j = eg
		l = eh
		Q = ei
		R = ej
		v = ek
		q = el
		w = em
		x = en
		S = eo
		T = ep
		U = eq
		n0 = er
		o = ce
		goto p
	}
	b = ef
	k = cd
	c = eg
	e = eh
	L = ei
	n = ej
	cf = gB
	p = ek
	d = el
	i = em
	g = en
	H = eo
	I = ep
	J = eq
	ay = gC
	aj = gD
	ak = er
	h = ce
	a1 = gE
X:
	if cf != 0 {
		goto Y
	}
	gF = int32(uint32(a1)>>1) + h
Z:
	cg = gF + -1
	es = cg - h
	if es < 0 {
		goto b
	}
	if c == 0 {
		goto aa
	}
	gG = es
	gH = cg
ab:
	gI = 1
	gJ = gG<<(uint(gI)%32) + h
	ch = gJ + gI
	if uint32(k) <= uint32(ch) {
		goto b
	}
	et = gJ + 2
	if uint32(k) <= uint32(et) {
		ci = ch
		goto ac
	}
	oI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+ch*c, b+et*c)
	a = m.M
	if oI < 0 {
		goto ad
	}
	gK = ch
ae:
	ci = gK
ac:
	gL = ci * c
	gM = b + gL
	gN = gH * c
	gO = b + gN
	oJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, gM, gO)
	a = m.M
	if oJ < 0 {
		goto b
	}
	if uint32(g) < 3 {
		ev = 0
		goto af
	}
	cj = 0
ag:
	a2 = gM + cj
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = gO + cj
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(oL)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(oK)
	gP = 1
	gQ = a2 + gP
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	gR = a3 + gP
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	*(*uint8)(unsafe.Add(a, uint32(gQ))) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(oM)
	gS = 2
	gT = a2 + gS
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = a3 + gS
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(oO)
	gV = 3
	gW = a2 + gV
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	gX = a3 + gV
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(oR)
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(oQ)
	eu = cj + 4
	if i != eu {
		cj = eu
		goto ag
	}
	if d == 0 {
		goto ah
	}
	ev = eu
af:
	ck = b + (ev + gL)
	cl = b + (ev + gN)
	gY = d
ai:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(oS)
	gZ = 1
	g0 = gY + -1
	if g0 != 0 {
		ck = ck + gZ
		cl = cl + gZ
		gY = g0
		goto ai
	}
ah:
	g1 = ci - h
	if -1 < g1 {
		gG = g1
		gH = ci
		goto ab
	}
b:
	if uint32(h) < uint32(cg) {
		gF = cg
		goto Z
	}
	if c == 0 {
		goto aj
	}
	g9 = b + h*c
	ha = k
	cm = b + c*(k+-1)
ak:
	oW = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		hk = 0
		goto al
	}
	cn = 0
am:
	a4 = g9 + cn
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = cm + cn
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(oY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(oX)
	hb = 1
	hc = a4 + hb
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	hd = a5 + hb
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(oZ)
	he = 2
	hf = a4 + he
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	hg = a5 + he
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(o1)
	hh = 3
	hi = a4 + hh
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	hj = a5 + hh
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(o4)
	*(*uint8)(unsafe.Add(a, uint32(hj))) = uint8(o3)
	ex = cn + 4
	if i != ex {
		cn = ex
		goto am
	}
	if d == 0 {
		goto an
	}
	hk = ex
al:
	co = hk
	hl = d
ao:
	hm = g9 + co
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	hn = cm + co
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(o6)
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(o5)
	ho = hl + -1
	if ho != 0 {
		co = co + 1
		hl = ho
		goto ao
	}
an:
	cp = ha + -1
	hp = 0
	hq = h
ap:
	hr = 1
	hs = hp<<(uint(hr)%32) + h
	cq = hs + hr
	if uint32(cp) <= uint32(cq) {
		goto q
	}
	ey = hs + 2
	if uint32(cp) <= uint32(ey) {
		cr = cq
		goto aq
	}
	o7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+cq*c, b+ey*c)
	a = m.M
	if o7 < 0 {
		goto ar
	}
	ht = cq
as:
	cr = ht
aq:
	hu = cr * c
	hv = b + hu
	hw = hq * c
	hx = b + hw
	o8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, hv, hx)
	a = m.M
	if o8 < 0 {
		goto q
	}
	if uint32(g) < 3 {
		eA = 0
		goto at
	}
	cs = 0
au:
	a6 = hv + cs
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = hx + cs
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(pa)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(o9)
	hy = 1
	hz = a6 + hy
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = a7 + hy
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(pc)
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(pb)
	hB = 2
	hC = a6 + hB
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	hD = a7 + hB
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(pe)
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(pd)
	hE = 3
	hF = a6 + hE
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	hG = a7 + hE
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(pg)
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(pf)
	ez = cs + 4
	if i != ez {
		cs = ez
		goto au
	}
	if d == 0 {
		goto av
	}
	eA = ez
at:
	ct = b + (eA + hu)
	cu = b + (eA + hw)
	hH = d
aw:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(pi)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ph)
	hI = 1
	hJ = hH + -1
	if hJ != 0 {
		ct = ct + hI
		cu = cu + hI
		hH = hJ
		goto aw
	}
av:
	hK = cr - h
	if -1 < hK {
		hp = hK
		hq = cr
		goto ap
	}
q:
	if uint32(h) < uint32(cp) {
		ha = cp
		cm = cm + p
		goto ak
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
a:
	gw = t + -1
	if uint32(t) < uint32(gw) {
		goto r
	}
	a0 = s + 64 + gw<<4
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+12)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+13)))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+14)))
	uj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(a0)))
	ef = y
	cd = uk
	eg = z
	eh = A
	ei = r
	ej = s
	gB = uj
	ek = B
	el = C
	em = D
	en = E
	eo = F
	ep = G
	eq = gw
	gC = ui
	gD = uh
	er = ug
	ce = ul
	goto W
U:
	gz = base.I32_clz(l1) ^ 31
	goto V
r:
	m.G0 = r
	return
p:
	if n0&1 == 0 {
		goto ax
	}
	d3 = o + 1
	if uint32(P) <= uint32(d3) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto ay
	}
	gc = f + j*o
	gd = f + j*d3
	d4 = d3
az:
	if uint32(d4) <= uint32(o) {
		goto s
	}
	ge = d4
	d5 = gd
	d6 = gc
aA:
	n1 = -1
	gf = ge + n1
	tK = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ge*j, f+gf*j)
	a = m.M
	if n1 < tK {
		goto s
	}
	if uint32(x) < 3 {
		ob = 0
		goto aB
	}
	d7 = 0
aC:
	b6 = d5 + d7
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	b7 = d6 + d7
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(tM)
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(tL)
	n2 = 1
	n3 = b6 + n2
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	n4 = b7 + n2
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	*(*uint8)(unsafe.Add(a, uint32(n3))) = uint8(tO)
	*(*uint8)(unsafe.Add(a, uint32(n4))) = uint8(tN)
	n5 = 2
	n6 = b6 + n5
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	n7 = b7 + n5
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	*(*uint8)(unsafe.Add(a, uint32(n6))) = uint8(tQ)
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(tP)
	n8 = 3
	n9 = b6 + n8
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	oa = b7 + n8
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(oa))))
	*(*uint8)(unsafe.Add(a, uint32(n9))) = uint8(tS)
	*(*uint8)(unsafe.Add(a, uint32(oa))) = uint8(tR)
	gg = d7 + 4
	if w != gg {
		d7 = gg
		goto aC
	}
	if q == 0 {
		goto aD
	}
	ob = gg
aB:
	d8 = ob
	oc = q
aE:
	od = d5 + d8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	oe = d6 + d8
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	*(*uint8)(unsafe.Add(a, uint32(od))) = uint8(tU)
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(tT)
	of = oc + -1
	if of != 0 {
		d8 = d8 + 1
		oc = of
		goto aE
	}
aD:
	if uint32(o) < uint32(gf) {
		ge = gf
		d5 = d5 + v
		d6 = d6 + v
		goto aA
	}
s:
	og = d4 + 1
	if og != P {
		gc = gc + j
		gd = gd + j
		d4 = og
		goto az
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
aF:
	f = aN
	P = av
	j = aO
	l = aP
	Q = aQ
	R = aR
	v = aS
	q = aT
	w = aU
	x = aV
	S = aW
	T = aX
	U = aY
	n0 = aZ
	o = aw
	goto p
d:
	nZ = av - aw
	if 24 < uint32(nZ) {
		b = aN
		k = av
		c = aO
		e = aP
		L = aQ
		n = aR
		cf = b3
		p = aS
		d = aT
		i = aU
		g = aV
		H = aW
		I = aX
		J = aY
		ay = b4
		aj = b5
		ak = aZ
		h = aw
		a1 = nZ
		goto X
	}
	goto aF
aG:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = fj + 1
	goto d
aj:
	nR = k
aH:
	d2 = nR + -1
	nS = 0
aI:
	nT = 1
	nU = nS<<(uint(nT)%32) + h
	gb = nU + nT
	if uint32(d2) <= uint32(gb) {
		goto t
	}
	nV = nU + 2
	if uint32(d2) <= uint32(nV) {
		nX = gb
		goto aJ
	}
	tI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tI < 0 {
		goto aK
	}
	nW = gb
aL:
	nX = nW
aJ:
	tJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tJ < 0 {
		goto t
	}
	nY = nX - h
	if -1 < nY {
		nS = nY
		goto aI
	}
t:
	if uint32(h) < uint32(d2) {
		nR = d2
		goto aH
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
	goto a
Y:
	if aj&1 != 0 {
		am = cf
		goto aM
	}
	hL = n + 48
	pj = m.G0
	cv = pj - 16
	m.G0 = cv
	a8 = k - h
	if uint32(a8) <= 7 {
		goto i
	}
	hM = 1
	eB = int32(uint32(a8)>>(uint(hM)%32))&2147483646 + h
	eC = eB + -1
	if uint32(eB+hM) < uint32(eC) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)))
	oE = base.I64_extend_i32_u(a8)
	Fn2670(m, cv, 1, 0, (64-base.I32_wrap_i64(base.I64_clz(oE+-1)))&65535)
	a = m.M
	if al == 0 {
		goto i
	}
	um = *(*int64)(unsafe.Add(a, uint32(cv)))
	hO = al & 3
	eD = eC
	gx = oE
	cw = hN + al*eC
aN:
	hP = 0
	oF = gx<<13 ^ gx
	oG = int64(uint64(oF)>>7) ^ oF
	oH = oG<<17 ^ oG
	hQ = base.I32_wrap_i64(oH & (um + 4294967295))
	if uint32(hQ) < uint32(a8) {
		goto aO
	}
	hR = a8
aP:
	hS = hN + (h+hQ-hR)*al
	if uint32(al) < 4 {
		h2 = hP
		goto aQ
	}
	cx = 0
aR:
	a9 = cw + cx
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = hS + cx
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(pl)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(pk)
	hT = 1
	hU = a9 + hT
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	hV = ba + hT
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(pn)
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(pm)
	hW = 2
	hX = a9 + hW
	po = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	hY = ba + hW
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(pp)
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(po)
	hZ = 3
	h0 = a9 + hZ
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	h1 = ba + hZ
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(pr)
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(pq)
	eE = cx + 4
	if al&-4 != eE {
		cx = eE
		goto aR
	}
	if hO == 0 {
		goto aS
	}
	h2 = eE
aQ:
	cy = h2
	h3 = hO
aT:
	h4 = cw + cy
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	h5 = hS + cy
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(pt)
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(ps)
	h6 = h3 + -1
	if h6 != 0 {
		cy = cy + 1
		h3 = h6
		goto aT
	}
aS:
	if base.B2i32(uint32(eB) < uint32(eD)) == 0 {
		eD = eD + 1
		gx = oH
		cw = cw + al
		goto aN
	}
i:
	m.G0 = cv + 16
	am = cf + -1
aM:
	eF = int32(uint32(a1) >> 2)
	cz = eF + h
	cA = eF*3 + h
	h7 = eF << 1
	az = h7 + h
	if 49 < uint32(a1) {
		goto aU
	}
	ad = 0
	K = az * c
	N = cz * c
c:
	ae = b + K
	aD = b + N
	ra = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if 0 <= ra {
		af = ad
		goto j
	}
	e7 = ad + 1
	if c == 0 {
		af = e7
		goto j
	}
	if uint32(g) < 3 {
		e9 = 0
		goto aV
	}
	c3 = 0
aW:
	bt = ae + c3
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = aD + c3
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(rc)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(rb)
	kb = 1
	kc = bt + kb
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = bu + kb
	re = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(re)
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(rd)
	ke = 2
	kf = bt + ke
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	kg = bu + ke
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(kg))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(rg)
	*(*uint8)(unsafe.Add(a, uint32(kg))) = uint8(rf)
	kh = 3
	ki = bt + kh
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	kj = bu + kh
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	*(*uint8)(unsafe.Add(a, uint32(ki))) = uint8(ri)
	*(*uint8)(unsafe.Add(a, uint32(kj))) = uint8(rh)
	e8 = c3 + 4
	if i != e8 {
		c3 = e8
		goto aW
	}
	if d == 0 {
		af = e7
		goto j
	}
	e9 = e8
aV:
	c4 = b + (K + e9)
	c5 = b + (N + e9)
	kk = d
aX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(rk)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(rj)
	kl = 1
	km = kk + -1
	if km != 0 {
		c4 = c4 + kl
		c5 = c5 + kl
		kk = km
		goto aX
	}
	af = e7
j:
	kn = cA * c
	ko = b + kn
	rl = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ko, ae)
	a = m.M
	if rl < 0 {
		goto aY
	}
	rm = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rm < 0 {
		goto aZ
	}
	aE = af
e:
	switch aE {
	case 0:
		fh = az
		goto u
	default:
		dg = az
	case 12:
		goto a0
	}
v:
	if h != 0 {
		goto a1
	}
	ft = dg * c
a2:
	bJ = h * c
	u = b + bJ
	if c == 0 {
		goto w
	}
	if uint32(g) < 3 {
		fv = 0
		goto a3
	}
	ds = 0
a4:
	bK = u + ds
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = b + ft + ds
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(sl)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(sk)
	lG = 1
	lH = bK + lG
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	lI = bL + lG
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	*(*uint8)(unsafe.Add(a, uint32(lH))) = uint8(sn)
	*(*uint8)(unsafe.Add(a, uint32(lI))) = uint8(sm)
	lJ = 2
	lK = bK + lJ
	so = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	lL = bL + lJ
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(sp)
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(so)
	lM = 3
	lN = bK + lM
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	lO = bL + lM
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(sr)
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(sq)
	fu = ds + 4
	if i != fu {
		ds = fu
		goto a4
	}
	if d == 0 {
		goto w
	}
	fv = fu
a3:
	dt = b + (fv + bJ)
	du = b + (fv + ft)
	lP = d
a5:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(st)
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(ss)
	lQ = 1
	lR = lP + -1
	if lR != 0 {
		dt = dt + lQ
		du = du + lQ
		lP = lR
		goto a5
	}
w:
	bM = k + -1
	lS = h + 1
	lT = c * lS
	fw = b
	fx = b + lT
	dv = lS
a6:
	if k == dv {
		bN = bM
		goto a7
	}
	dw = dv + 1
	lU = fw + c
	su = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fw+lT, u)
	a = m.M
	if su < 0 {
		fw = lU
		fx = fx + c
		dv = dw
		goto a6
	}
	fy = dv + -1
	if uint32(bM) <= uint32(fy) {
		aF = bM
		goto x
	}
	fz = b + c*bM
	fA = bM
a8:
	sv = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fz, u)
	a = m.M
	if sv < 0 {
		aF = fA
		goto x
	}
	fB = fA + -1
	if uint32(fy) < uint32(fB) {
		fz = fz + p
		fA = fB
		goto a8
	}
	aF = fB
x:
	if uint32(fy) < uint32(aF) {
		goto a9
	}
	bN = aF
a7:
	lV = 1
	if c == 0 {
		b2 = lV
		au = bN
		goto k
	}
	lW = bN * c
	if uint32(g) < 3 {
		fD = 0
		goto ba
	}
	dx = 0
bb:
	bO = b + lW + dx
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	bP = u + dx
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(sx)
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(sw)
	lX = 1
	lY = bO + lX
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	lZ = bP + lX
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(lZ))))
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(sz)
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(sy)
	l4 = 2
	l5 = bO + l4
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	l6 = bP + l4
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(sB)
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(sA)
	l7 = 3
	l8 = bO + l7
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	l9 = bP + l7
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(sD)
	*(*uint8)(unsafe.Add(a, uint32(l9))) = uint8(sC)
	fC = dx + 4
	if i != fC {
		dx = fC
		goto bb
	}
	if d == 0 {
		b2 = lV
		au = bN
		goto k
	}
	fD = fC
ba:
	dy = b + (fD + lW)
	dz = b + (fD + bJ)
	ma = d
bc:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(sF)
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(sE)
	fE = 1
	mb = ma + -1
	if mb != 0 {
		dy = dy + fE
		dz = dz + fE
		ma = mb
		goto bc
	}
	b2 = fE
	au = bN
k:
	aM = n + 64 + J<<4
	*(*uint8)(unsafe.Add(a, uint32(aM)+14)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = am
	nL = 1
	ah = au - h
	ga = au + nL
	ai = k - ga
	tG = base.B2i32(uint32(ai) <= uint32(ah)) & ak
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(tG)
	tH = base.B2i32(uint32(ah) < uint32(ai))
	if uint32(ah) < uint32(ai) {
		goto bd
	}
	nM = au
be:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = nM
	if uint32(ah) < uint32(ai) {
		goto bf
	}
	nN = h
bg:
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if uint32(ah) < uint32(ai) {
		goto bh
	}
	nO = ai
bi:
	*(*uint8)(unsafe.Add(a, uint32(aM)+13)) = uint8(base.B2i32(uint32(int32(uint32(a1)>>3)) <= uint32(nO)))
	if uint32(ah) < uint32(ai) {
		goto bj
	}
	nP = k
bk:
	if uint32(ah) < uint32(ai) {
		goto bl
	}
	nQ = ga
bm:
	aN = b
	av = nP
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J + 1
	b4 = b2
	b5 = nL
	aZ = tH & ak
	aw = nQ
	goto d
aa:
	g2 = es
bn:
	g3 = 1
	g4 = g2<<(uint(g3)%32) + h
	ew = g4 + g3
	if uint32(k) <= uint32(ew) {
		goto b
	}
	g5 = g4 + 2
	if uint32(k) <= uint32(g5) {
		g7 = ew
		goto bo
	}
	oU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oU < 0 {
		goto bp
	}
	g6 = ew
bq:
	g7 = g6
bo:
	oV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oV < 0 {
		goto b
	}
	g8 = g7 - h
	if 0 <= g8 {
		g2 = g8
		goto bn
	}
	goto b
ad:
	gK = et
	goto ae
bp:
	g6 = g5
	goto bq
ar:
	ht = ey
	goto as
aO:
	hR = hP
	goto aP
aU:
	V = cz * c
	W = b + V
	eG = (cz + -1) * c
	aA = b + eG
	h8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	h9 = int32(uint32(h8) >> 31)
	if c == 0 {
		X = h9
		goto l
	}
	if -1 < h8 {
		X = h9
		goto l
	}
	if uint32(g) < 3 {
		eI = 0
		goto y
	}
	cB = 0
br:
	bb = W + cB
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = aA + cB
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(pv)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(pu)
	ia = 1
	ib = bb + ia
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	ic = bc + ia
	px = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(px)
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(pw)
	id = 2
	ie = bb + id
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	ig = bc + id
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	*(*uint8)(unsafe.Add(a, uint32(ie))) = uint8(pz)
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(py)
	ih = 3
	ii = bb + ih
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	ij = bc + ih
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(pB)
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(pA)
	eH = cB + 4
	if i != eH {
		cB = eH
		goto br
	}
	if d != 0 {
		eI = eH
		goto y
	}
	X = 1
l:
	im = (cz + 1) * c
	in = b + im
	pE = m.T0[e].(func(*base.Module, int32, int32) int32)(m, in, W)
	a = m.M
	if pE < 0 {
		goto bs
	}
	pF = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if pF < 0 {
		goto bt
	}
	an = X
f:
	Y = az * c
	Z = b + Y
	eP = (az + -1) * c
	aB = b + eP
	p2 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if 0 <= p2 {
		aa = an
		goto m
	}
	eQ = an + 1
	if c == 0 {
		aa = eQ
		goto m
	}
	if uint32(g) < 3 {
		eS = 0
		goto bu
	}
	cK = 0
bv:
	bh = Z + cK
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = aB + cK
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(p4)
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(p3)
	iP = 1
	iQ = bh + iP
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = bi + iP
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(p6)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(p5)
	iS = 2
	iT = bh + iS
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	iU = bi + iS
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(p8)
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(p7)
	iV = 3
	iW = bh + iV
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iX = bi + iV
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(qa)
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(p9)
	eR = cK + 4
	if i != eR {
		cK = eR
		goto bv
	}
	if d == 0 {
		aa = eQ
		goto m
	}
	eS = eR
bu:
	cL = b + (eS + Y)
	cM = b + (eS + eP)
	iY = d
bw:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(qc)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(qb)
	iZ = 1
	i0 = iY + -1
	if i0 != 0 {
		cL = cL + iZ
		cM = cM + iZ
		iY = i0
		goto bw
	}
	aa = eQ
m:
	i1 = (az + 1) * c
	i2 = b + i1
	qd = m.T0[e].(func(*base.Module, int32, int32) int32)(m, i2, Z)
	a = m.M
	if qd < 0 {
		goto bx
	}
	qe = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qe < 0 {
		goto by
	}
	ao = aa
g:
	cT = cA * c
	ab = b + cT
	eY = (cA + -1) * c
	aC = b + eY
	qB = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qB {
		ac = ao
		goto n
	}
	eZ = ao + 1
	if c == 0 {
		ac = eZ
		goto n
	}
	if uint32(g) < 3 {
		e1 = 0
		goto bz
	}
	cU = 0
bA:
	bn = ab + cU
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bo = aC + cU
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(qD)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(qC)
	ju = 1
	jv = bn + ju
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	jw = bo + ju
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	*(*uint8)(unsafe.Add(a, uint32(jv))) = uint8(qF)
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(qE)
	jx = 2
	jy = bn + jx
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	jz = bo + jx
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(qH)
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(qG)
	jA = 3
	jB = bn + jA
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jC = bo + jA
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(qJ)
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(qI)
	e0 = cU + 4
	if i != e0 {
		cU = e0
		goto bA
	}
	if d == 0 {
		ac = eZ
		goto n
	}
	e1 = e0
bz:
	cV = b + (e1 + cT)
	cW = b + (e1 + eY)
	jD = d
bB:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(qL)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(qK)
	jE = 1
	jF = jD + -1
	if jF != 0 {
		cV = cV + jE
		cW = cW + jE
		jD = jF
		goto bB
	}
	ac = eZ
n:
	jG = (cA + 1) * c
	jH = b + jG
	qM = m.T0[e].(func(*base.Module, int32, int32) int32)(m, jH, ab)
	a = m.M
	if qM < 0 {
		goto bC
	}
	qN = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qN {
		ad = ac
		K = Y
		N = V
		goto c
	}
	jI = ac + 1
	if c != 0 {
		e4 = jI
		goto z
	}
	jJ = 0
	ad = jI
	K = jJ
	N = jJ
	goto c
y:
	cC = b + (eI + V)
	cD = b + (eI + eG)
	ik = d
bD:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(pD)
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(pC)
	eJ = 1
	il = ik + -1
	if il != 0 {
		cC = cC + eJ
		cD = cD + eJ
		ik = il
		goto bD
	}
	X = eJ
	goto l
bE:
	p1 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if p1 < 0 {
		goto bF
	}
	iO = io
bG:
	an = iO
	goto f
A:
	if uint32(g) < 3 {
		eO = 0
		goto bH
	}
	cH = 0
bI:
	bf = W + cH
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = aA + cH
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(pS)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(pR)
	iC = 1
	iD = bf + iC
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	iE = bg + iC
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(pU)
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(pT)
	iF = 2
	iG = bf + iF
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	iH = bg + iF
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(pW)
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(pV)
	iI = 3
	iJ = bf + iI
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	iK = bg + iI
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(pY)
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(pX)
	eN = cH + 4
	if i != eN {
		cH = eN
		goto bI
	}
	if d == 0 {
		an = eM
		goto f
	}
	eO = eN
bH:
	cI = b + (eO + V)
	cJ = b + (eO + eG)
	iL = d
bJ:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(p0)
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(pZ)
	iM = 1
	iN = iL + -1
	if iN != 0 {
		cI = cI + iM
		cJ = cJ + iM
		iL = iN
		goto bJ
	}
	an = eM
	goto f
B:
	pQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if -1 < pQ {
		an = io
		goto f
	}
	eM = X | 2
	goto A
C:
	cF = b + (eL + im)
	cG = b + (eL + V)
	iz = d
bK:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(pP)
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(pO)
	iA = 1
	iB = iz + -1
	if iB != 0 {
		cF = cF + iA
		cG = cG + iA
		iz = iB
		goto bK
	}
	goto B
bL:
	if d == 0 {
		goto B
	}
	eL = eK
	goto C
bt:
	iy = X + 1
	if c == 0 {
		an = iy
		goto f
	}
	eM = iy
	goto A
bs:
	io = X + 1
	if c == 0 {
		goto bE
	}
	if uint32(g) < 3 {
		eL = 0
		goto C
	}
	cE = 0
bM:
	bd = in + cE
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = W + cE
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(pH)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(pG)
	ip = 1
	iq = bd + ip
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	ir = be + ip
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	*(*uint8)(unsafe.Add(a, uint32(iq))) = uint8(pJ)
	*(*uint8)(unsafe.Add(a, uint32(ir))) = uint8(pI)
	is = 2
	it = bd + is
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	iu = be + is
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(pL)
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(pK)
	iv = 3
	iw = bd + iv
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	ix = be + iv
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(pN)
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(pM)
	eK = cE + 4
	if i != eK {
		cE = eK
		goto bM
	}
	goto bL
bF:
	iO = X | 2
	goto bG
bN:
	qA = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qA < 0 {
		goto bO
	}
	jt = i3
bP:
	ao = jt
	goto g
D:
	if uint32(g) < 3 {
		eX = 0
		goto bQ
	}
	cQ = 0
bR:
	bl = Z + cQ
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = aB + cQ
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(qr)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(qq)
	jh = 1
	ji = bl + jh
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	jj = bm + jh
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(qt)
	*(*uint8)(unsafe.Add(a, uint32(jj))) = uint8(qs)
	jk = 2
	jl = bl + jk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	jm = bm + jk
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(qv)
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(qu)
	jn = 3
	jo = bl + jn
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	jp = bm + jn
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(qx)
	*(*uint8)(unsafe.Add(a, uint32(jp))) = uint8(qw)
	eW = cQ + 4
	if i != eW {
		cQ = eW
		goto bR
	}
	if d == 0 {
		ao = eV
		goto g
	}
	eX = eW
bQ:
	cR = b + (eX + Y)
	cS = b + (eX + eP)
	jq = d
bS:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(qz)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(qy)
	jr = 1
	js = jq + -1
	if js != 0 {
		cR = cR + jr
		cS = cS + jr
		jq = js
		goto bS
	}
	ao = eV
	goto g
E:
	qp = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if -1 < qp {
		ao = i3
		goto g
	}
	eV = aa + 2
	goto D
F:
	cO = b + (eU + i1)
	cP = b + (eU + Y)
	je = d
bT:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(qo)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(qn)
	jf = 1
	jg = je + -1
	if jg != 0 {
		cO = cO + jf
		cP = cP + jf
		je = jg
		goto bT
	}
	goto E
bU:
	if d == 0 {
		goto E
	}
	eU = eT
	goto F
by:
	jd = aa + 1
	if c == 0 {
		ao = jd
		goto g
	}
	eV = jd
	goto D
bx:
	i3 = aa + 1
	if c == 0 {
		goto bN
	}
	if uint32(g) < 3 {
		eU = 0
		goto F
	}
	cN = 0
bV:
	bj = i2 + cN
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = Z + cN
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(qg)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(qf)
	i4 = 1
	i5 = bj + i4
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	i6 = bk + i4
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(qi)
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(qh)
	i7 = 2
	i8 = bj + i7
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	i9 = bk + i7
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(qk)
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(qj)
	ja = 3
	jb = bj + ja
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	jc = bk + ja
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(qm)
	*(*uint8)(unsafe.Add(a, uint32(jc))) = uint8(ql)
	eT = cN + 4
	if i != eT {
		cN = eT
		goto bV
	}
	goto bU
bO:
	jt = aa + 2
	goto bP
G:
	c1 = b + (e6 + cT)
	c2 = b + (e6 + eY)
	j8 = d
bW:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(q9)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(q8)
	j9 = 1
	ka = j8 + -1
	if ka != 0 {
		c1 = c1 + j9
		c2 = c2 + j9
		j8 = ka
		goto bW
	}
	ad = e4
	K = Y
	N = V
	goto c
bX:
	if d == 0 {
		ad = e4
		K = Y
		N = V
		goto c
	}
	e6 = e5
	goto G
bY:
	j6 = 0
	q7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if q7 < j6 {
		goto bZ
	}
	j7 = jK
b0:
	ad = j7
	K = 0
	N = j6
	goto c
z:
	if uint32(g) < 3 {
		e6 = 0
		goto G
	}
	c0 = 0
b1:
	br = ab + c0
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = aC + c0
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(q0)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(qZ)
	jX = 1
	jY = br + jX
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	jZ = bs + jX
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(q2)
	*(*uint8)(unsafe.Add(a, uint32(jZ))) = uint8(q1)
	j0 = 2
	j1 = br + j0
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = bs + j0
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(q4)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(q3)
	j3 = 3
	j4 = br + j3
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = bs + j3
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(q6)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(q5)
	e5 = c0 + 4
	if i != e5 {
		c0 = e5
		goto b1
	}
	goto bX
bC:
	jK = ac + 1
	if c == 0 {
		goto bY
	}
	if uint32(g) < 3 {
		e3 = 0
		goto b2
	}
	cX = 0
b3:
	bp = jH + cX
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = ab + cX
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(qP)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(qO)
	jL = 1
	jM = bp + jL
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	jN = bq + jL
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(qR)
	*(*uint8)(unsafe.Add(a, uint32(jN))) = uint8(qQ)
	jO = 2
	jP = bp + jO
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = bq + jO
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(qT)
	*(*uint8)(unsafe.Add(a, uint32(jQ))) = uint8(qS)
	jR = 3
	jS = bp + jR
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	jT = bq + jR
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(qV)
	*(*uint8)(unsafe.Add(a, uint32(jT))) = uint8(qU)
	e2 = cX + 4
	if i != e2 {
		cX = e2
		goto b3
	}
	if d == 0 {
		goto b4
	}
	e3 = e2
b2:
	cY = b + (e3 + jG)
	cZ = b + (e3 + cT)
	jU = d
b5:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(qX)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(qW)
	jV = 1
	jW = jU + -1
	if jW != 0 {
		cY = cY + jV
		cZ = cZ + jV
		jU = jW
		goto b5
	}
b4:
	qY = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if !(qY <= -1) {
		ad = jK
		K = Y
		N = V
		goto c
	}
	e4 = ac + 2
	goto z
bZ:
	j7 = ac + 2
	goto b0
b6:
	rI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rI < 0 {
		goto b7
	}
	kP = kp
b8:
	aE = kP
	goto e
H:
	if uint32(g) < 3 {
		fe = 0
		goto b9
	}
	c9 = 0
ca:
	bx = ae + c9
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = aD + c9
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(rz)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ry)
	kD = 1
	kE = bx + kD
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	kF = by + kD
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(rB)
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(rA)
	kG = 2
	kH = bx + kG
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	kI = by + kG
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	*(*uint8)(unsafe.Add(a, uint32(kH))) = uint8(rD)
	*(*uint8)(unsafe.Add(a, uint32(kI))) = uint8(rC)
	kJ = 3
	kK = bx + kJ
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = by + kJ
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(rF)
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(rE)
	fd = c9 + 4
	if i != fd {
		c9 = fd
		goto ca
	}
	if d == 0 {
		aE = fc
		goto e
	}
	fe = fd
b9:
	da = b + (K + fe)
	db = b + (N + fe)
	kM = d
cb:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(rH)
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(rG)
	kN = 1
	kO = kM + -1
	if kO != 0 {
		da = da + kN
		db = db + kN
		kM = kO
		goto cb
	}
	aE = fc
	goto e
I:
	rx = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if -1 < rx {
		aE = kp
		goto e
	}
	fc = af + 2
	goto H
J:
	c7 = b + (fb + kn)
	c8 = b + (K + fb)
	kA = d
cc:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(rw)
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(rv)
	kB = 1
	kC = kA + -1
	if kC != 0 {
		c7 = c7 + kB
		c8 = c8 + kB
		kA = kC
		goto cc
	}
	goto I
cd:
	if d == 0 {
		goto I
	}
	fb = fa
	goto J
aZ:
	kz = af + 1
	if c == 0 {
		aE = kz
		goto e
	}
	fc = kz
	goto H
aY:
	kp = af + 1
	if c == 0 {
		goto b6
	}
	if uint32(g) < 3 {
		fb = 0
		goto J
	}
	c6 = 0
ce:
	bv = ko + c6
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = ae + c6
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ro)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(rn)
	kq = 1
	kr = bv + kq
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	ks = bw + kq
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(rq)
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(rp)
	kt = 2
	ku = bv + kt
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kv = bw + kt
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(rs)
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(rr)
	kw = 3
	kx = bv + kw
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	ky = bw + kw
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(ru)
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(rt)
	fa = c6 + 4
	if i != fa {
		c6 = fa
		goto ce
	}
	goto cd
b7:
	kP = af + 2
	goto b8
u:
	if aj&ay&1 == 0 {
		dg = fh
		goto v
	}
	rT = Fn890(m, h, k, n+48)
	a = m.M
	if rT&1 != 0 {
		y = b
		z = c
		A = e
		r = L
		s = n
		B = p
		C = d
		D = i
		E = g
		F = H
		G = I
		t = J
		goto a
	}
	dg = fh
	goto v
a0:
	ff = k + -1
	if c == 0 {
		goto cf
	}
	kQ = ff
	kR = h
	dc = b + c*h
	dd = b + c*ff
cg:
	if uint32(g) < 3 {
		k1 = 0
		goto ch
	}
	de = 0
ci:
	bz = dc + de
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = dd + de
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(rK)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(rJ)
	kS = 1
	kT = bz + kS
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	kU = bA + kS
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	*(*uint8)(unsafe.Add(a, uint32(kT))) = uint8(rM)
	*(*uint8)(unsafe.Add(a, uint32(kU))) = uint8(rL)
	kV = 2
	kW = bz + kV
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	kX = bA + kV
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	*(*uint8)(unsafe.Add(a, uint32(kW))) = uint8(rO)
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(rN)
	kY = 3
	kZ = bz + kY
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	k0 = bA + kY
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(rQ)
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(rP)
	fg = de + 4
	if i != fg {
		de = fg
		goto ci
	}
	if d == 0 {
		goto cj
	}
	k1 = fg
ch:
	df = k1
	k2 = d
ck:
	k3 = dc + df
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	k4 = dd + df
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(rS)
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(rR)
	k5 = k2 + -1
	if k5 != 0 {
		df = df + 1
		k2 = k5
		goto ck
	}
cj:
	k6 = kR + 1
	k7 = kQ + -1
	if uint32(k6) < uint32(k7) {
		kQ = k7
		kR = k6
		dc = dc + c
		dd = dd + p
		goto cg
	}
cf:
	fh = ff - h7
	goto u
a1:
	fi = dg * c
	k8 = b + fi
	rU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(h+-1)*c, k8)
	a = m.M
	if rU < 0 {
		ft = fi
		goto a2
	}
	k9 = h * c
	bB = b + k9
	if c != 0 {
		goto cl
	}
	la = k
	dh = h
cm:
	di = la + -1
	if uint32(di) < uint32(dh) {
		goto cn
	}
	fj = di
co:
	dj = dh
cp:
	if fj == dj {
		goto aG
	}
	dk = dj + 1
	rV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rV {
		dj = dk
		goto cp
	}
	lb = dj + 0
	if uint32(di) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = di
cq:
	rW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rW {
		la = fk
		dh = dk
		goto cm
	}
	lc = fk + -1
	if uint32(lc) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = lc
	goto cq
cl:
	rX = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		fm = 0
		goto K
	}
	dl = 0
cr:
	bC = bB + dl
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = k8 + dl
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(rZ)
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(rY)
	ld = 1
	le = bC + ld
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	lf = bD + ld
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(r0)
	lg = 2
	lh = bC + lg
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	li = bD + lg
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(r2)
	lj = 3
	lk = bC + lj
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = bD + lj
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(r5)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(r4)
	fl = dl + 4
	if i != fl {
		dl = fl
		goto cr
	}
	if d != 0 {
		fm = fl
		goto K
	}
cs:
	ap = h
	fn = k
L:
	bE = fn + -1
	if uint32(bE) < uint32(ap) {
		goto ct
	}
	lp = bE
cu:
	lq = c * (ap + 1)
	fo = b
	bF = ap
	fp = b + lq
cv:
	if lp == bF {
		goto M
	}
	fq = bF + 1
	lr = fo + c
	r8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, fo+lq)
	a = m.M
	if -1 < r8 {
		fo = lr
		bF = fq
		fp = fp + c
		goto cv
	}
	ls = bF + 0
	if uint32(bE) <= uint32(ls) {
		goto M
	}
	bG = b + c*bE
	do = bE
cw:
	r9 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, bG)
	a = m.M
	if 0 <= r9 {
		goto cx
	}
	lt = do + -1
	if uint32(ls) < uint32(lt) {
		bG = bG + p
		do = lt
		goto cw
	}
M:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = bF + 1
	goto d
cn:
	fj = dh
	goto co
K:
	dm = b + (fm + k9)
	dn = b + (fm + fi)
	lm = d
cy:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(r7)
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(r6)
	ln = 1
	lo = lm + -1
	if lo != 0 {
		dm = dm + ln
		dn = dn + ln
		lm = lo
		goto cy
	}
	goto cs
ct:
	lp = ap
	goto cu
cx:
	if uint32(g) < 3 {
		fs = 0
		goto cz
	}
	dp = 0
cA:
	bH = lr + c*ap + dp
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = bG + dp
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(sb)
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(sa)
	lu = 1
	lv = bH + lu
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	lw = bI + lu
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(sd)
	*(*uint8)(unsafe.Add(a, uint32(lw))) = uint8(sc)
	lx = 2
	ly = bH + lx
	se = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	lz = bI + lx
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(se)
	lA = 3
	lB = bH + lA
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = bI + lA
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(sg)
	fr = dp + 4
	if i != fr {
		dp = fr
		goto cA
	}
	if d == 0 {
		ap = fq
		fn = do
		goto L
	}
	fs = fr
cz:
	dq = bG + fs
	dr = fp + fs
	lD = d
cB:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(sj)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(si)
	lE = 1
	lF = lD + -1
	if lF != 0 {
		dq = dq + lE
		dr = dr + lE
		lD = lF
		goto cB
	}
	ap = fq
	fn = do
	goto L
a9:
	if c == 0 {
		goto N
	}
	mc = aF * c
	if uint32(g) < 3 {
		fG = 0
		goto cC
	}
	dA = 0
cD:
	bQ = lU + bJ + dA
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bR = b + mc + dA
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(sH)
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(sG)
	md = 1
	me = bQ + md
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	mf = bR + md
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	*(*uint8)(unsafe.Add(a, uint32(me))) = uint8(sJ)
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(sI)
	mg = 2
	mh = bQ + mg
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	mi = bR + mg
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(sL)
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(sK)
	mj = 3
	mk = bQ + mj
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	ml = bR + mj
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	*(*uint8)(unsafe.Add(a, uint32(mk))) = uint8(sN)
	*(*uint8)(unsafe.Add(a, uint32(ml))) = uint8(sM)
	fF = dA + 4
	if i != fF {
		dA = fF
		goto cD
	}
	if d == 0 {
		goto N
	}
	fG = fF
cC:
	dB = fx + fG
	dC = b + (fG + mc)
	mm = d
cE:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(sP)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(sO)
	mn = 1
	mo = mm + -1
	if mo != 0 {
		dB = dB + mn
		dC = dC + mn
		mm = mo
		goto cE
	}
N:
	dD = aF + -1
	if uint32(dD) < uint32(dw) {
		dY = dD
		goto O
	}
	dE = 0
	dF = dE
	ag = dE
	fH = dD
	aq = dw
	fI = dw
	ar = dD
	fJ = dE
	fK = dE
cF:
	dG = ar - aq + 1
	if dF == 0 {
		goto cG
	}
	mp = 0
	if ag == mp {
		goto cH
	}
	aI = dF
	aJ = ag
	as = aq
	bS = 0
o:
	aK = ar - bS
	if uint32(aI) < uint32(aJ) {
		goto cI
	}
	at = aJ
cJ:
	if at == 0 {
		goto P
	}
	if c == 0 {
		goto P
	}
	dO = 0
cK:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+fK+dO))))
	mG = (fH - sY) * c
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+fJ+dO))))
	mH = (fI + sZ) * c
	if uint32(g) < 3 {
		fY = 0
		goto cL
	}
	dP = 0
cM:
	bT = b + mH + dP
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bU = b + mG + dP
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(s1)
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(s0)
	mI = 1
	mJ = bT + mI
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	mK = bU + mI
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(s3)
	*(*uint8)(unsafe.Add(a, uint32(mK))) = uint8(s2)
	mL = 2
	mM = bT + mL
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	mN = bU + mL
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(s5)
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(s4)
	mO = 3
	mP = bT + mO
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	mQ = bU + mO
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	*(*uint8)(unsafe.Add(a, uint32(mP))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint32(mQ))) = uint8(s6)
	fX = dP + 4
	if i != fX {
		dP = fX
		goto cM
	}
	if d == 0 {
		goto cN
	}
	fY = fX
cL:
	dQ = b + (fY + mH)
	dR = b + (fY + mG)
	mR = d
cO:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(s9)
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(s8)
	mS = 1
	mT = mR + -1
	if mT != 0 {
		dQ = dQ + mS
		dR = dR + mS
		mR = mT
		goto cO
	}
cN:
	mU = dO + 1
	if mU != at {
		dO = mU
		goto cK
	}
P:
	mV = at + fK
	bV = aJ - at
	if bV != 0 {
		goto cP
	}
	mW = 0
cQ:
	mX = at + fJ
	aL = aI - at
	if aL != 0 {
		goto cR
	}
	mY = 0
cS:
	if bV != 0 {
		goto cT
	}
	fZ = aK
cU:
	if aL != 0 {
		goto cV
	}
	f0 = as
cW:
	if uint32(as) <= uint32(aK) {
		dF = aL
		ag = bV
		fH = fZ
		aq = as
		fI = f0
		ar = aK
		fJ = mY
		fK = mW
		goto cF
	}
	if aL == 0 {
		f4 = as
		nh = aK
		goto cX
	}
	if c == 0 {
		goto cY
	}
	dS = b + c*(ar-bS)
	mZ = aL
	m0 = aK
cZ:
	f1 = mZ + -1
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+mX+f1))))
	m1 = b + (f0+ta)*c
	if uint32(g) < 3 {
		nb = 0
		goto c0
	}
	dT = 0
c1:
	bW = m1 + dT
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = dS + dT
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(tc)
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(tb)
	m2 = 1
	m3 = bW + m2
	td = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = bX + m2
	te = int32(*(*uint8)(unsafe.Add(a, uint32(m4))))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(te)
	*(*uint8)(unsafe.Add(a, uint32(m4))) = uint8(td)
	m5 = 2
	m6 = bW + m5
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	m7 = bX + m5
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	*(*uint8)(unsafe.Add(a, uint32(m6))) = uint8(tg)
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(tf)
	m8 = 3
	m9 = bW + m8
	th = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	na = bX + m8
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	*(*uint8)(unsafe.Add(a, uint32(m9))) = uint8(ti)
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(th)
	f2 = dT + 4
	if i != f2 {
		dT = f2
		goto c1
	}
	if d == 0 {
		goto c2
	}
	nb = f2
c0:
	dU = nb
	nc = d
c3:
	nd = m1 + dU
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	ne = dS + dU
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(tk)
	*(*uint8)(unsafe.Add(a, uint32(ne))) = uint8(tj)
	nf = nc + -1
	if nf != 0 {
		dU = dU + 1
		nc = nf
		goto c3
	}
c2:
	ng = m0 + -1
	if f1 != 0 {
		dS = dS + p
		mZ = f1
		m0 = ng
		goto cZ
	}
	f3 = ng
c4:
	f4 = f3 + 1
	nh = f3
cX:
	if bV == 0 {
		dY = nh
		goto O
	}
	dV = b + c*f4
	ni = bV
	f5 = f4
c5:
	f6 = ni + -1
	if c == 0 {
		goto Q
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+mV+f6))))
	nj = b + (fZ-tl)*c
	if uint32(g) < 3 {
		nt = 0
		goto c6
	}
	dW = 0
c7:
	bY = nj + dW
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = dV + dW
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(tn)
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(tm)
	nk = 1
	nl = bY + nk
	to = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	nm = bZ + nk
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(tp)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(to)
	nn = 2
	no = bY + nn
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	np = bZ + nn
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(tr)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tq)
	nq = 3
	nr = bY + nq
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	ns = bZ + nq
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(ts)
	f7 = dW + 4
	if i != f7 {
		dW = f7
		goto c7
	}
	if d == 0 {
		goto Q
	}
	nt = f7
c6:
	dX = nt
	nu = d
c8:
	nv = nj + dX
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(nv))))
	nw = dV + dX
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(nw))))
	*(*uint8)(unsafe.Add(a, uint32(nv))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(nw))) = uint8(tu)
	nx = nu + -1
	if nx != 0 {
		dX = dX + 1
		nu = nx
		goto c8
	}
Q:
	if f6 != 0 {
		dV = dV + c
		ni = f6
		f5 = f5 + 1
		goto c5
	}
	dY = f5
O:
	ny = dY * c
	if c == 0 {
		goto R
	}
	if uint32(g) < 3 {
		f9 = 0
		goto c9
	}
	dZ = 0
da:
	b0 = b + ny + dZ
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = u + dZ
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(tw)
	nz = 1
	nA = b0 + nz
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	nB = b1 + nz
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	*(*uint8)(unsafe.Add(a, uint32(nA))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(nB))) = uint8(ty)
	nC = 2
	nD = b0 + nC
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(nD))))
	nE = b1 + nC
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	*(*uint8)(unsafe.Add(a, uint32(nD))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(nE))) = uint8(tA)
	nF = 3
	nG = b0 + nF
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	nH = b1 + nF
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(nG))) = uint8(tD)
	*(*uint8)(unsafe.Add(a, uint32(nH))) = uint8(tC)
	f8 = dZ + 4
	if i != f8 {
		dZ = f8
		goto da
	}
	if d == 0 {
		goto R
	}
	f9 = f8
c9:
	d0 = b + (ny + f9)
	d1 = b + (f9 + bJ)
	nI = d
db:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(tF)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(tE)
	nJ = 1
	nK = nI + -1
	if nK != 0 {
		d0 = d0 + nJ
		d1 = d1 + nJ
		nI = nK
		goto db
	}
R:
	b2 = 0
	au = dY
	goto k
h:
	fR = dL + aq
	if O != 0 {
		goto dc
	}
	aI = aH
	aJ = ag
	as = fR
	bS = 0
	goto o
cG:
	fL = 0
	dH = int32(uint32(dG) >> (uint(base.B2i32(ag == fL)) % 32))
	ms = 64
	if uint32(dH) < uint32(ms) {
		goto dd
	}
	aG = ms
de:
	mt = dG - aG
	mu = 64
	if uint32(mt) < uint32(mu) {
		goto df
	}
	mv = mu
dg:
	if ag != 0 {
		goto dh
	}
	dI = mv
di:
	if dH != 0 {
		goto dj
	}
	dL = 0
	aH = fL
	O = dI
	goto h
cH:
	mq = 64
	if uint32(dG) < uint32(mq) {
		goto dk
	}
	mr = mq
dl:
	dL = mp
	aH = dF
	O = mr
	goto h
dk:
	mr = dG
	goto dl
dd:
	aG = dH
	goto de
df:
	mv = mt
	goto dg
dh:
	dI = fL
	goto di
dj:
	mw = 0
	if dH == 1 {
		fP = mw
		fQ = mw
		goto dm
	}
	mx = 1
	my = 0
	dJ = my
	dK = b
	fM = my
dn:
	mz = n + 576
	*(*uint8)(unsafe.Add(a, uint32(mz+fM))) = uint8(dJ)
	sQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*aq, u)
	a = m.M
	mA = -1
	mB = 31
	mC = fM + int32(uint32(sQ^mA)>>(uint(mB)%32))
	sR = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(mz+mC))) = uint8(sR)
	sS = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*(aq+mx), u)
	a = m.M
	fN = mC + int32(uint32(sS^mA)>>(uint(mB)%32))
	fO = dJ + 2
	if aG&126 != fO {
		dJ = fO
		dK = dK + H
		fM = fN
		goto dn
	}
	if aG&mx == 0 {
		dL = aG
		aH = fN
		O = dI
		goto h
	}
	fP = fO
	fQ = fN
dm:
	*(*uint8)(unsafe.Add(a, uint32(n+576+fQ))) = uint8(fP)
	sT = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(fP+aq)*c, u)
	a = m.M
	dL = aG
	aH = fQ + int32(uint32(sT^-1)>>31)
	O = dI
	goto h
dc:
	if O == 1 {
		fV = 0
		fW = ag
		goto do
	}
	dM = 0
	dN = b
	fS = ag
dp:
	mD = n + 640
	*(*uint8)(unsafe.Add(a, uint32(mD+fS))) = uint8(dM)
	sU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*ar, u)
	a = m.M
	mE = 31
	mF = int32(uint32(sU)>>(uint(mE)%32)) + fS
	sV = dM + 1
	*(*uint8)(unsafe.Add(a, uint32(mD+mF))) = uint8(sV)
	sW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*(ar+-1), u)
	a = m.M
	fT = int32(uint32(sW)>>(uint(mE)%32)) + mF
	fU = dM + 2
	if O&-2 != fU {
		dM = fU
		dN = dN + I
		fS = fT
		goto dp
	}
	if O&1 == 0 {
		aI = aH
		aJ = fT
		as = fR
		bS = O
		goto o
	}
	fV = fU
	fW = fT
do:
	*(*uint8)(unsafe.Add(a, uint32(n+640+fW))) = uint8(fV)
	sX = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(ar-fV)*c, u)
	a = m.M
	aI = aH
	aJ = int32(uint32(sX)>>31) + fW
	as = fR
	bS = O
	goto o
cI:
	at = aI
	goto cJ
cP:
	mW = mV
	goto cQ
cR:
	mY = mX
	goto cS
cT:
	fZ = fH
	goto cU
cV:
	f0 = fI
	goto cW
cY:
	f3 = aK - aL
	goto c4
bd:
	nM = k
	goto be
bf:
	nN = ga
	goto bg
bh:
	nO = ah
	goto bi
bj:
	nP = au
	goto bk
bl:
	nQ = h
	goto bm
aK:
	nW = nV
	goto aL
ax:
	d9 = o + 1
	if uint32(P) <= uint32(d9) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto dq
	}
	gm = d9
	gp = o
	gr = j * o
	gt = j * d9
	ea = gm
	gn = gp
	gq = gr
	gs = gt
dr:
	tY = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ea*j, f+gn*j)
	a = m.M
	if -1 < tY {
		goto ds
	}
	gu = gn
	eb = gq
	ec = gs
dt:
	if uint32(x) < 3 {
		ot = 0
		goto du
	}
	ed = 0
dv:
	b9 = f + ec + ed
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = f + eb + ed
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(t0)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(tZ)
	ok = 1
	ol = b9 + ok
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ol))))
	om = ca + ok
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(t2)
	*(*uint8)(unsafe.Add(a, uint32(om))) = uint8(t1)
	on = 2
	oo = b9 + on
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	op = ca + on
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(oo))) = uint8(t4)
	*(*uint8)(unsafe.Add(a, uint32(op))) = uint8(t3)
	oq = 3
	or = b9 + oq
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	os = ca + oq
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(os))))
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(t6)
	*(*uint8)(unsafe.Add(a, uint32(os))) = uint8(t5)
	gv = ed + 4
	if w != gv {
		ed = gv
		goto dv
	}
	if q == 0 {
		goto dw
	}
	ot = gv
du:
	ee = ot
	ou = q
dx:
	ov = f + ec + ee
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ov))))
	ow = f + eb + ee
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	*(*uint8)(unsafe.Add(a, uint32(ov))) = uint8(t8)
	*(*uint8)(unsafe.Add(a, uint32(ow))) = uint8(t7)
	ox = ou + -1
	if ox != 0 {
		ee = ee + 1
		ou = ox
		goto dx
	}
dw:
	oy = gu + -1
	t9 = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+gu*j, f+oy*j)
	a = m.M
	if t9 < 0 {
		gu = oy
		eb = eb - j
		ec = ec - j
		goto dt
	}
ds:
	oz = ea + 1
	if oz != P {
		gm = oz
		gp = ea
		gr = gq + j
		gt = gs + j
		ea = gm
		gn = gp
		gq = gr
		gs = gt
		goto dr
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
ay:
	oh = P + (o ^ -1)
	if oh&1 == 0 {
		gi = d3
		goto dy
	}
	gh = o
dz:
	tV = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tV {
		goto dA
	}
	if uint32(o) < uint32(gh) {
		gh = gh + -1
		goto dz
	}
dA:
	gi = o + 2
dy:
	if oh == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	b8 = gi
	gj = gi + -1
dB:
	if uint32(b8) <= uint32(o) {
		goto S
	}
	gk = gj
dC:
	tW = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tW {
		goto S
	}
	if uint32(o) < uint32(gk) {
		gk = gk + -1
		goto dC
	}
S:
	if uint32(b8) < uint32(o) {
		goto T
	}
	gl = b8
dD:
	tX = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tX {
		goto T
	}
	if uint32(o) < uint32(gl) {
		gl = gl + -1
		goto dD
	}
T:
	oi = 2
	oj = b8 + oi
	if oj != P {
		b8 = oj
		gj = gj + oi
		goto dB
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
dq:
	oA = P + (o ^ -1)
	if oA&1 == 0 {
		oB = d9
		goto dE
	}
	ua = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ua {
		goto dF
	}
dG:
	ub = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ub < 0 {
		goto dG
	}
dF:
	oB = o + 2
dE:
	if oA == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	oC = oB
dH:
	uc = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < uc {
		goto dI
	}
dJ:
	ud = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ud < 0 {
		goto dJ
	}
dI:
	ue = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ue {
		goto dK
	}
dL:
	uf = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if uf < 0 {
		goto dL
	}
dK:
	oD = oC + 2
	if oD != P {
		oC = oD
		goto dH
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
	goto r
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, aN, bY, bZ, gt, gu, gv, I, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, gI, b0, gJ, gK, b1, gL, gM, gN, gO, gP, gQ, gR int64
	var b2, b3, gS, gT, b4, b5, gU, gV, gW, gX, gY, gZ, b6, g0, b7, b8 int64
	var g1, g2, b9, ca, g3, g4, cb, g5, g6, cc, g7, cd, ce, g8, g9, cf int64
	var cg, ha, hb, aO, hc, hd, he, ch, hf, ci, cj, hg, hh, aP, ck, cl int64
	var hi, hj, cm, cn, co, hk, hl, cp, cq, hm, hn, aQ, cr, cs, ho, hp int64
	var aR, hq, hr, hs, ct, ht, cu, cv, hu, hv, ag, cw, cx, hw, hx, ah int64
	var aS, cy, cz, hy, hz, ai, cA, cB, hA, hB, aj, aT, hC, hD, hE, hF int64
	var cC, cD, hG, hH, hI, hJ, hK, hL, cE, cF, hM, hN, hO, u, cG, hP int64
	var hQ, cH, hR, hS, cI, cJ, hT, hU, cK, cL, cM, cN, hV, hW, cO, cP int64
	var hX, hY, cQ, cR, cS, cT, hZ, h0, cU, cV, cW, cX, h1, h2, cY, cZ int64
	var c0, c1, h3, h4, c2, c3, j, c4, h5, h6, c5, h7, h8, c6, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, p int64
	var ir, c7, is, it, iu, iv, c8, c9, iw, ix, da, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, q, iP, db, iQ int64
	var iR, iS, iT, dc, dd, iU, iV, de, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8, df, i9, ja, jb, jc, jd, je, jf int64
	var jg, b, y, J, aU, jh, dg, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, K, js, dh, di, jt, ju, d, jv, jw, jx, aV, jy, jz, jA, aW int32
	var jB, jC, jD, jE, jF, aX, jG, jH, jI, jJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, jK, dD int32
	var jL, jM, aY, jN, aZ, jO, jP, jQ, jR, jS, jT, jU, jV, L, jW, n int32
	var jX, o, jY, v, jZ, a0, j0, dE, a1, dF, z, ak, a2, dG, dH, dI int32
	var dJ, a3, dK, N, a4, dL, dM, dN, dO, al, a5, O, dP, dQ, dR, a6 int32
	var a7, dS, dT, dU, dV, dW, j1, j2, j3, j4, j5, j6, e, a8, j7, j8 int32
	var j9, ka, kb, dX, a9, dY, A, ba, dZ, d0, d1, d2, bb, d3, P, bc int32
	var d4, d5, d6, d7, am, bd, Q, d8, d9, ea, be, bf, eb, ec, ed, ee int32
	var ef, bg, an, eg, eh, kc, ei, ao, bh, kd, ej, bi, ek, el, R, em int32
	var en, w, eo, B, ap, ke, bj, C, ep, eq, er, es, aq, et, kf, kg int32
	var eu, ev, S, bk, kh, ew, ki, ex, ey, kj, ez, ar, kk, bl, bm, as int32
	var eA, eB, kl, at, bn, au, km, eC, T, eD, eE, kn, eF, eG, ko, eH int32
	var bo, kp, kq, bp, eI, eJ, eK, U, kr, eL, eM, ks, kt, bq, eN, eO int32
	var br, bs, ku, eP, kv, V, kw, eQ, eR, kx, ky, bt, D, kz, eS, kA int32
	var kB, av, eT, kC, kD, eU, eV, eW, eX, eY, aw, kE, bu, bv, kF, eZ int32
	var e0, kG, e1, e2, kH, e3, e4, kI, e5, e6, e7, kJ, kK, W, kL, X int32
	var ax, bw, bx, by, e8, e9, kM, kN, bz, fa, bA, kO, kP, kQ, kR, bB int32
	var ay, fb, fc, kS, fd, az, bC, kT, fe, bD, ff, fg, Y, fh, fi, x int32
	var fj, f, E, aA, kU, bE, Z, fk, fl, fm, fn, aB, fo, kV, kW, fp int32
	var fq, aa, bF, kX, fr, kY, fs, ft, kZ, fu, aC, k0, bG, bH, aD, fv int32
	var fw, k1, aE, bI, aF, k2, fx, ab, fy, fz, k3, fA, fB, k4, fC, bJ int32
	var k5, k6, fD, bK, fE, fF, ac, fG, k7, k8, bL, bM, bN, k9, fH, la int32
	var F, lb, fI, fJ, lc, ld, le, aG, bO, lf, lg, fK, fL, fM, fN, fO int32
	var aH, lh, bP, bQ, li, fP, fQ, lj, aI, fR, lk, fS, fT, ll, fU, bR int32
	var fV, bS, bT, lm, ln, lo, lp, lq, ad, lr, fW, bU, fX, ls, fY, lt int32
	var lu, aJ, fZ, aK, lv, lw, lx int32
	var ly, lz, bV, lA, aL, lB, lC, f0, f1, bW, f2, f3, f4, f5, f6, f7 float64
	var f8, f9, k, ga, l, gb, gc, gd, h, lD, i, lE, aM, ge, gf, gg float64
	var gh, lF, r, gi, g, gj, gk, gl, gm, gn, gp, gq, lG, lH, lI, gr float64
	var s, lJ, ae, G, lK, gs, t, lL, af, H, lM, lN, lO, lP, bX float64
	c = 0
	jg = m.G0
	b = jg - 2160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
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
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto o
	}
	if y < 6 {
		goto o
	}
	ly = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(ly)
	if base.B2i32(y == 7)&base.B2i32(J == 0) != 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU&-129 == 67 {
		goto p
	}
	if aU < 6 {
		goto p
	}
	lz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(aU == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lz) == 0) != 0 {
		goto p
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aN) != 7 {
		aL = bV
		I = aN
		goto u
	}
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		aL = bV
		I = aN
		goto u
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bY
	bZ = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bZ
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bY
	Fn1127(m, b+2128, b+1568, b+1552)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	aL = lA
	I = gv
u:
	dg = base.I32_wrap_i64(I)
	if dg != 5 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aL
v:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gB
	if y != 33 {
		goto ac
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gH
	Fn1243(m, b+2144, b+32, b+16, b)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	lB = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(lB, float64(0)) != 0 {
		goto d
	}
	Fn2501(m, 42, 48936)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2501(m, 42, 6752)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	je = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jf
	m.G0 = b + 2160
	return
q:
	gs = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fj = base.I32_trunc_sat_f64_u(gs)
	if fj == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	E = f + fj
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if aA != 0 {
		goto ae
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iP
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gs
	kU = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = kU * 20
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = bE + Z
	if base.I32_wrap_i64(q) != 5 {
		goto af
	}
	if bE < 1 {
		goto c
	}
	fl = base.I32_trunc_sat_f64_u(t)
	fm = 2147483647
	if uint32(fl) < uint32(fm) {
		goto ag
	}
	fn = fm
ah:
	aB = Z
ai:
	fo = f + aB
	kV = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	if kV != fn {
		goto aj
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fo+18))))
	if kW&255 == 5 {
		F = aB
		goto g
	}
aj:
	fp = aB + 20
	if fp < fk {
		aB = fp
		goto ai
	}
c:
	fV = *(*int32)(unsafe.Add(a, _consts[5]))
	lM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = base.I32_trunc_sat_f64_u(lM)
	bT = fV + bS
	lm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(lm) <= uint32(d) {
		goto w
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(ln) <= uint32(d) {
		goto w
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iY = *(*int64)(unsafe.Add(a, uint32(fV+lo+d<<3)))
	if iY != 0 {
		aJ = bS
		goto r
	}
w:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i0
	Fn1252(m, b+2144, b+272)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lN = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(lN, float64(0)) != 0 {
		aJ = bS
		goto r
	}
	Fn2501(m, 42, 6784)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fh = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	fi = (int32(uint32(fh)>>13) ^ fh) * -1028477379
	x = int32(uint32(fi)>>16) ^ fi
	goto q
ak:
	bB = z + a2
	if a2 < 4 {
		az = z
		bC = 374761393
		goto al
	}
	ay = z
	fb = 374761393
am:
	fc = ay + 4
	kS = *(*int32)(unsafe.Add(a, uint32(ak+4+ay)))
	fd = base.I32_rotl(kS*-1028477379+fb, int32(17)) * 668265263
	if ay+8 <= bB {
		ay = fc
		fb = fd
		goto am
	}
	az = fc
	bC = fd
al:
	if bB == az {
		bD = bC
		goto an
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ak+az)+4))
	fe = -1
	bD = base.I32_rotl(kT&int32(int64(fe<<(uint((bB-az)<<3)%32))^int64(fe))*-1028477379+bC, int32(17)) * 668265263
an:
	ff = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	fg = (int32(uint32(ff)>>13) ^ ff) * -1028477379
	x = int32(uint32(fg)>>16) ^ fg
	goto q
b:
	Fn2501(m, 42, 6784)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(0)) != 0 {
		goto ao
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iH
	Fn1519(m, b+2144, b+144, b+128, b+112, b+96, v)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
ap:
	if d == -1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	lK = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(lK)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(W)
	kL = *(*int32)(unsafe.Add(a, _consts[5]))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(kL+W))))
	if base.I64_extend_i32_s(d) < iO {
		goto aq
	}
	X = d + 1
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = ax + W
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(bx) <= uint32(X) {
		bz = ax
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(by) <= uint32(X) {
		bz = ax
		goto x
	}
	if uint32(bx) < uint32(by) {
		goto ar
	}
	e8 = by
as:
	e9 = (e8 - X) << 3
	if e9 == 0 {
		goto at
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	base.MemoryFill(m, ax+kM+X<<3, int32(0), e9)
at:
	kN = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = kN
x:
	*(*int32)(unsafe.Add(a, uint32(bz+W))) = X
aq:
	fa = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = fa + W
	kO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(kO) <= uint32(d) {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(kP) <= uint32(d) {
		goto y
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int64)(unsafe.Add(a, uint32(fa+kQ+d<<3))) = 0
y:
	goto d
z:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = e + J
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(j7) <= uint32(d) {
		goto A
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(j8) <= uint32(d) {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ik = *(*int64)(unsafe.Add(a, uint32(e+j9+d<<3)))
	if ik != 0 {
		goto f
	}
A:
	il = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = im
	Fn1252(m, b+2144, b+576)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(lH, float64(0)) != 0 {
		goto f
	}
	in = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = io
	Fn1129(m, b+2064, b+560)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iq
	dX = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dX == 5 {
		w = 0
		goto B
	}
	lI = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a9 = base.I32_trunc_sat_f64_u(lI)
	dY = 2147483647
	if uint32(a9) < uint32(dY) {
		goto au
	}
	A = dY
av:
	ba = *(*int32)(unsafe.Add(a, uint32(e+a9)))
	if dX != 67 {
		goto aw
	}
	dZ = 1
	d0 = ba << (uint(dZ) % 32)
	if dZ <= d0 {
		goto ax
	}
	R = 374761393
s:
	em = (int32(uint32(R)>>15) ^ R) * -2048144777
	en = (int32(uint32(em)>>13) ^ em) * -1028477379
	w = int32(uint32(en)>>16) ^ en
B:
	gr = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	eo = base.I32_trunc_sat_f64_u(gr)
	if eo == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	s = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	B = e + eo
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if ap != 0 {
		goto ay
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ir
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gr
	ke = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = ke * 20
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ep = bj + C
	if base.I32_wrap_i64(p) != 5 {
		goto az
	}
	if bj < 1 {
		goto b
	}
	eq = base.I32_trunc_sat_f64_u(s)
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto aA
	}
	es = er
aB:
	aq = C
aC:
	et = e + aq
	kf = *(*int32)(unsafe.Add(a, uint32(et+4)))
	if kf != es {
		goto aD
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(et+18))))
	if kg&255 == 5 {
		D = aq
		goto h
	}
aD:
	eu = aq + 20
	if eu < ep {
		aq = eu
		goto aC
	}
	goto b
o:
	Fn2501(m, 42, 6360)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 6392)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = aL
	if dg&-129 == 67 {
		gw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gx
		goto v
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gz
	Fn982(m, b+2128, b+1536)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto v
ac:
	if 11 < uint32(y+-80) {
		goto aE
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if gI&4294967167 == 67 {
		goto aF
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b0
aG:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b1
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gL
	if base.I32_wrap_i64(b1) == 1 {
		goto aH
	}
	d = -1
i:
	b7 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b8
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b8
	Fn1090(m, b+2144, b+1408, b+1392)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	bW = float64(0)
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(f2, bW) != 0 {
		f5 = bW
		goto aI
	}
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b9
	ca = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ca
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b9
	Fn1139(m, b+2048, b+1376, b+1360, -2091850227)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cb+-1) {
		goto aJ
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f4 = float64(0)
	aV = base.F64_gt(f3, f4) | base.F64_lt(f3, f4)
C:
	f5 = base.F64_convert_i32_s(aV)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f5
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cc
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g7
	cd = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ce
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ce
	Fn1090(m, b+2144, b+1328, b+1312)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(f6, float64(0)) != 0 {
		f9 = bW
		goto aK
	}
	cf = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cg
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cg
	Fn1139(m, b+2144, b+1296, b+1280, 378559351)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aO
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hc
	if 1 < uint64(aO+-1) {
		goto aL
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f8 = float64(0)
	aW = base.F64_gt(f7, f8) | base.F64_lt(f7, f8)
D:
	f9 = base.F64_convert_i32_s(aW)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f9
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ch
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hf
	ci = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cj
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cj
	Fn1090(m, b+2144, b+1248, b+1232)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(k, float64(0)) != 0 {
		goto aM
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ck
	cl = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cl
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hi
	Fn1139(m, b+2144, b+1216, b+1200, 344506837)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cm
aN:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hl
	cp = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cq
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cq
	Fn1090(m, b+2144, b+1184, b+1168)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	ga = float64(0)
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(l, ga) != 0 {
		gd = ga
		goto aO
	}
	cr = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cs
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	Fn1139(m, b+2144, b+1152, b+1136, 1217607948)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aR
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hq
	if 1 < uint64(aR+-1) {
		goto aP
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gc = float64(0)
	aX = base.F64_gt(gb, gc) | base.F64_lt(gb, gc)
E:
	gd = base.F64_convert_i32_s(aX)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gd
	ct = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ct
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ht
	cu = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cv
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cv
	Fn1090(m, b+2144, b+1104, b+1088)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(h, float64(0)) != 0 {
		goto aQ
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
F:
	cy = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cz
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cz
	Fn1090(m, b+2144, b+1040, b+1024)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(i, float64(0)) != 0 {
		goto aR
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ai
G:
	dj = base.F64_gt(h, float64(-2.147483649e+09)) & base.F64_lt(h, float64(2.147483648e+09))
	if dj != 1 {
		goto aS
	}
	dm = base.I32_trunc_sat_f64_s(h)
aT:
	dn = base.F64_gt(i, float64(-2.147483649e+09)) & base.F64_lt(i, float64(2.147483648e+09))
	if dn != 1 {
		goto aU
	}
	dq = base.I32_trunc_sat_f64_s(i)
aV:
	if dq|dm == 0 {
		goto aW
	}
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dt = base.I32_trunc_sat_f64_s(k)
aX:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto I
	}
	dw = base.I32_trunc_sat_f64_s(l)
aY:
	if dw|dt != 0 {
		goto aZ
	}
aW:
	if dj == 0 {
		goto a0
	}
	dz = base.I32_trunc_sat_f64_s(h)
a1:
	if dn == 0 {
		goto a2
	}
	dC = base.I32_trunc_sat_f64_s(i)
a3:
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hF
	Fn1141(m, b+1936, b+976, b+960)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	dD = dC | dz
	aM = base.F64_convert_i32_s(dD)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cC+-1) {
		goto a4
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	gf = float64(0)
	if base.F64_gt(ge, gf)|base.F64_lt(ge, gf) == 1 {
		goto J
	}
	j = 2
	g = aM
e:
	L = base.F64_ne(g, float64(0))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(c4+-1) {
		goto a5
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) != 1 {
		n = L
		goto l
	}
	n = L | 2
l:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(c5+-1) {
		goto a6
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) != 1 {
		o = n
		goto m
	}
	o = n | 4
m:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(c6+-1) {
		goto a7
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	gp = float64(0)
	if base.F64_gt(gn, gp)|base.F64_lt(gn, gp) != 1 {
		v = o
		goto n
	}
	v = o | 8
n:
	if d == -1 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	if 1 < uint64(j+-1) {
		goto a8
	}
	gq = float64(0)
	a0 = base.F64_gt(g, gq) | base.F64_lt(g, gq) ^ 1
K:
	if v != 14 {
		goto z
	}
	if a0 == 0 {
		goto z
	}
	id = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ie
	Fn1129(m, b+1920, b+432)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ij
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dE == 5 {
		x = 0
		goto q
	}
	lG = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a1 = base.I32_trunc_sat_f64_u(lG)
	dF = 2147483647
	if uint32(a1) < uint32(dF) {
		goto a9
	}
	z = dF
ba:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak+a1)))
	if dE != 67 {
		goto ak
	}
	dG = 1
	dH = a2 << (uint(dG) % 32)
	if dG <= dH {
		goto bb
	}
	Y = 374761393
	goto k
bc:
	Fn2501(m, 42, 6552)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if y == 72 {
		goto bd
	}
	d = -1
	goto i
aF:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gK
	Fn1605(m, b+2144, b+1424)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto aG
aH:
	gM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gR
	Fn1604(m, b+2144, b+80, b+64, b+48)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	lC = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(lC, float64(0)) != 0 {
		goto d
	}
	Fn2501(m, 42, 6424)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if base.I32_wrap_i64(b2) != 195 {
		goto t
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f0
	jo = *(*int32)(unsafe.Add(a, _consts[5]))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+base.I32_trunc_sat_f64_u(f0))))
	if jp != 6 {
		goto t
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b3
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gT
	b4 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b3
	jq = Fn2594(m, b+1520, b+1504)
	a = m.M
	if jq == 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(J)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gW
	Fn1502(m, b+2144, b+1488, b+1472)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto d
t:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gY
	K = Fn1083(m, b+1456)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if K == -1 {
		d = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	f1 = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f1
	dh = *(*int32)(unsafe.Add(a, _consts[5]))
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(dh+J))))
	if !(gZ <= base.I64_extend_i32_s(K)) {
		d = K
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = f1
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g0
	di = Fn1503(m, b+1440)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if di == 0 {
		d = K
		goto i
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di)+16)))
	if ju&8 == 0 {
		goto bc
	}
	d = K
	goto i
aJ:
	if base.B2i32(cb == 0) != 0 {
		aV = 0
		goto C
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g6
	jx = Fn2487(m, b+1344)
	a = m.M
	aV = jx
	goto C
aL:
	if base.B2i32(aO == 0) != 0 {
		aW = 0
		goto D
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = he
	jA = Fn2487(m, b+1264)
	a = m.M
	aW = jA
	goto D
aM:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = co
	goto aN
aP:
	if base.B2i32(aR == 0) != 0 {
		aX = 0
		goto E
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hs
	jF = Fn2487(m, b+1120)
	a = m.M
	aX = jF
	goto E
L:
	Fn2501(m, 42, 6608)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cw
	cx = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hw
	Fn1139(m, b+2144, b+1072, b+1056, -1892672149)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ah
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aS
	switch base.I32_wrap_i64(ah) {
	case 0:
	default:
		goto L
	case 6:
		goto F
	}
	lD = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(lD) != 0 {
		goto L
	}
	goto F
M:
	Fn2501(m, 42, 6640)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cA
	cB = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cB
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hA
	Fn1139(m, b+2144, b+1008, b+992, 1512546099)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aj
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aT
	switch base.I32_wrap_i64(aj) {
	case 0:
	default:
		goto M
	case 6:
		goto G
	}
	lE = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(lE) != 0 {
		goto M
	}
	goto G
aS:
	if base.F64_lt(h, float64(0)) != 0 {
		goto be
	}
	dk = 2147483647
bf:
	if base.F64_ne(h, h) != 0 {
		goto bg
	}
	dl = dk
bh:
	dm = dl
	goto aT
be:
	dk = -2147483648
	goto bf
bg:
	dl = 0
	goto bh
aU:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bi
	}
	do = 2147483647
bj:
	if base.F64_ne(i, i) != 0 {
		goto bk
	}
	dp = do
bl:
	dq = dp
	goto aV
bi:
	do = -2147483648
	goto bj
bk:
	dp = 0
	goto bl
aZ:
	Fn2501(m, 42, 6672)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bm
	}
	dr = 2147483647
bn:
	if base.F64_ne(k, k) != 0 {
		goto bo
	}
	ds = dr
bp:
	dt = ds
	goto aX
bm:
	dr = -2147483648
	goto bn
bo:
	ds = 0
	goto bp
I:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bq
	}
	du = 2147483647
br:
	if base.F64_ne(l, l) != 0 {
		goto bs
	}
	dv = du
bt:
	dw = dv
	goto aY
bq:
	du = -2147483648
	goto br
bs:
	dv = 0
	goto bt
a0:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bu
	}
	dx = 2147483647
bv:
	if base.F64_ne(h, h) != 0 {
		goto bw
	}
	dy = dx
bx:
	dz = dy
	goto a1
bu:
	dx = -2147483648
	goto bv
bw:
	dy = 0
	goto bx
a2:
	if base.F64_lt(i, float64(0)) != 0 {
		goto by
	}
	dA = 2147483647
bz:
	if base.F64_ne(i, i) != 0 {
		goto bA
	}
	dB = dA
bB:
	dC = dB
	goto a3
by:
	dA = -2147483648
	goto bz
bA:
	dB = 0
	goto bB
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aP
	if 1 < uint64(aP+-1) {
		goto bC
	}
	gg = float64(0)
	aY = base.F64_gt(k, gg) | base.F64_lt(k, gg) ^ 1
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aQ
	if 1 < uint64(aQ+-1) {
		goto bD
	}
	gh = float64(0)
	aZ = base.F64_gt(l, gh) | base.F64_lt(l, gh) ^ 1
O:
	if base.B2i32(dD == 0)&aY&aZ != 1 {
		u = 2
		r = aM
		goto bE
	}
	cE = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cF
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cF
	Fn1090(m, b+2144, b+896, b+880)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	lF = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = hO
	r = lF
bE:
	if base.F64_ne(f6, float64(0)) != 0 {
		goto bF
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hQ
	cH = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	Fn1139(m, b+2064, b+864, b+848, 378559351)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hS
bF:
	if base.F64_ne(f2, float64(0)) != 0 {
		goto bG
	}
	cI = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cJ
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cJ
	Fn1139(m, b+2144, b+832, b+816, -2091850227)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cK
bG:
	cM = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cN
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	Fn1090(m, b+2144, b+800, b+784)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(r, float64(0)) != 0 {
		goto bH
	}
	if base.F64_eq(gi, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto bI
	}
	cO = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cP
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cP
	Fn1139(m, b+2144, b+704, b+688, -1892672149)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cQ
bI:
	if base.F64_ne(i, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	cS = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cT
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	Fn1139(m, b+2144, b+672, b+656, 1512546099)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cU
	j = u
	g = r
	goto e
a4:
	cD = 2
	if cC == 0 {
		j = cD
		g = aM
		goto e
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hH
	jL = Fn2487(m, b+944)
	a = m.M
	if jL == 0 {
		j = cD
		g = aM
		goto e
	}
	goto J
bC:
	if base.B2i32(aP == 0) != 0 {
		aY = 1
		goto N
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hJ
	jM = Fn2487(m, b+928)
	a = m.M
	aY = base.B2i32(jM == 0)
	goto N
bD:
	if base.B2i32(aQ == 0) != 0 {
		aZ = 1
		goto O
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hL
	jN = Fn2487(m, b+912)
	a = m.M
	aZ = base.B2i32(jN == 0)
	goto O
bH:
	if base.F64_ne(gi, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto bJ
	}
	cW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cX
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cX
	Fn1139(m, b+2144, b+768, b+752, 344506837)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cY
bJ:
	if base.F64_ne(l, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	c0 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c1
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c1
	Fn1139(m, b+2144, b+736, b+720, 1217607948)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c2
	j = u
	g = r
	goto e
a5:
	if c4 == 0 {
		n = L
		goto l
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h6
	jW = Fn2487(m, b+640)
	a = m.M
	if jW == 0 {
		n = L
		goto l
	}
	n = L | 2
	goto l
a6:
	if c5 == 0 {
		o = n
		goto m
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h8
	jX = Fn2487(m, b+624)
	a = m.M
	if jX == 0 {
		o = n
		goto m
	}
	o = n | 4
	goto m
a7:
	if c6 == 0 {
		v = o
		goto n
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ia
	jY = Fn2487(m, b+608)
	a = m.M
	if jY == 0 {
		v = o
		goto n
	}
	v = o | 8
	goto n
a8:
	if base.B2i32(j == 0) != 0 {
		a0 = 1
		goto K
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	jZ = Fn2487(m, b+592)
	a = m.M
	a0 = base.B2i32(jZ == 0)
	goto K
a9:
	z = a1
	goto ba
bb:
	dI = dH + z
	dJ = 0
	a3 = dJ
	dK = dJ
	N = z + 2
	a4 = 374761393
bK:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(ak+N+2))))
	dM = int32(int64(dL&255<<(uint(a3)%32)) | int64(dK))
	dN = a3 + 8
	if dN != 32 {
		al = dN
		a5 = dM
		O = a4
		goto bL
	}
	dO = 0
	al = dO
	a5 = dO
	O = base.I32_rotl(dM*-1028477379+a4, int32(17)) * 668265263
bL:
	dP = int32(uint32(dL) >> 8)
	if dP == 0 {
		a6 = al
		a7 = a5
		goto bM
	}
	dQ = int32(int64(dP<<(uint(al)%32)) | int64(a5))
	dR = al + 8
	if dR == 32 {
		goto bN
	}
	a6 = dR
	a7 = dQ
bM:
	if dI <= N {
		goto bO
	}
	dU = a6
	dV = a7
	dW = O
bP:
	a3 = dU
	dK = dV
	N = N + 2
	a4 = dW
	goto bK
bO:
	if a6 == 0 {
		Y = O
		goto k
	}
	Y = base.I32_rotl(a7*-1028477379+O, int32(17)) * 668265263
	goto k
bN:
	dS = base.I32_rotl(dQ*-1028477379+O, int32(17)) * 668265263
	dT = 0
	if N < dI {
		dU = dT
		dV = dT
		dW = dS
		goto bP
	}
	Y = dS
	goto k
au:
	A = a9
	goto av
aw:
	bg = A + ba
	if ba < 4 {
		ao = A
		bh = 374761393
		goto bQ
	}
	an = A
	eg = 374761393
bR:
	eh = an + 4
	kc = *(*int32)(unsafe.Add(a, uint32(e+4+an)))
	ei = base.I32_rotl(kc*-1028477379+eg, int32(17)) * 668265263
	if an+8 <= bg {
		an = eh
		eg = ei
		goto bR
	}
	ao = eh
	bh = ei
bQ:
	if bg == ao {
		bi = bh
		goto bS
	}
	kd = *(*int32)(unsafe.Add(a, uint32(e+ao)+4))
	ej = -1
	bi = base.I32_rotl(kd&int32(int64(ej<<(uint((bg-ao)<<3)%32))^int64(ej))*-1028477379+bh, int32(17)) * 668265263
bS:
	ek = (int32(uint32(bi)>>15) ^ bi) * -2048144777
	el = (int32(uint32(ek)>>13) ^ ek) * -1028477379
	w = int32(uint32(el)>>16) ^ el
	goto B
ax:
	d1 = A + d0
	d2 = 0
	bb = d2
	d3 = d2
	P = A + 2
	bc = 374761393
bT:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+P+2))))
	d5 = int32(int64(d4&255<<(uint(bb)%32)) | int64(d3))
	d6 = bb + 8
	if d6 != 32 {
		am = d6
		bd = d5
		Q = bc
		goto bU
	}
	d7 = 0
	am = d7
	bd = d7
	Q = base.I32_rotl(d5*-1028477379+bc, int32(17)) * 668265263
bU:
	d8 = int32(uint32(d4) >> 8)
	if d8 == 0 {
		be = am
		bf = bd
		goto bV
	}
	d9 = int32(int64(d8<<(uint(am)%32)) | int64(bd))
	ea = am + 8
	if ea == 32 {
		goto bW
	}
	be = ea
	bf = d9
bV:
	if d1 <= P {
		goto bX
	}
	ed = be
	ee = bf
	ef = Q
bY:
	bb = ed
	d3 = ee
	P = P + 2
	bc = ef
	goto bT
bX:
	if be == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bf*-1028477379+Q, int32(17)) * 668265263
	goto s
bW:
	eb = base.I32_rotl(d9*-1028477379+Q, int32(17)) * 668265263
	ec = 0
	if P < d1 {
		ed = ec
		ee = ec
		ef = eb
		goto bY
	}
	R = eb
	goto s
P:
	if e7 == 0 {
		goto b
	}
	goto f
Q:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bZ
	}
	e5 = 2147483647
b0:
	if base.F64_ne(G, G) != 0 {
		goto b1
	}
	e6 = e5
b2:
	e7 = e6
	goto P
ay:
	if base.I32_wrap_i64(p) != 5 {
		goto b3
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eS == 0 {
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, _consts[53]))
	kB = *(*int32)(unsafe.Add(a, uint32(e+kA+ap*24)+8))
	av = kB + e + 17
	eT = eS
b4:
	kC = *(*int32)(unsafe.Add(a, uint32(av+-5)))
	if kC != base.I32_trunc_sat_f64_u(s) {
		goto b5
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kD&255 == 5 {
		goto f
	}
b5:
	eU = eT + -1
	if eU == 0 {
		goto b
	}
	av = av + 12
	eT = eU
	goto b4
h:
	if D == 0 {
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(D-kz), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	e7 = base.I32_trunc_sat_f64_s(G)
	goto P
az:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ev&8 != 0 {
		goto b6
	}
	if bj < 1 {
		goto b
	}
	S = C
b7:
	bk = e + S
	kh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if kh != w {
		goto b8
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if ew == base.I32_trunc_sat_f64_u(s) {
		D = S
		goto h
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(ew)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c7
	is = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = it
	ki = Fn2594(m, b+464, b+448)
	a = m.M
	if ki != 0 {
		D = S
		goto h
	}
b8:
	ex = S + 20
	if ex < ep {
		S = ex
		goto b7
	}
	goto b
aA:
	es = eq
	goto aB
b6:
	if ev&32 == 0 {
		goto b9
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iv
	ey = b + 2144
	kj = 0
	ez = *(*int32)(unsafe.Add(a, _consts[5]))
	lJ = *(*float64)(unsafe.Add(a, uint32(b+512)))
	ar = ez + base.I32_trunc_sat_f64_u(lJ)
	kk = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bl = ez + kk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	as = bm & 31
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	eB = int32(1) << (uint(bm) % 32)
	if eB < 16 {
		at = kj
		goto R
	}
	if 15 < uint32(as) {
		goto ca
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(as) % 32))
cb:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto S
	}
	at = base.I32_trunc_sat_f64_s(ae)
R:
	bn = int32(int64(bl) + int64(int32(20)<<(uint(bm)%32)))
	if at == 0 {
		goto cc
	}
	base.MemoryFill(m, bn, int32(0), at)
cc:
	if eA < 1 {
		goto cd
	}
	au = 0
ce:
	km = *(*int32)(unsafe.Add(a, uint32(bl+au*20)))
	eC = km
cf:
	T = eC & int32(int64(int32(2)<<(uint(as)%32))+int64(int32(-1)))
	if eB < 32769 {
		goto cg
	}
	eD = 2
	eE = bn + int32(uint32(T)>>(uint(eD)%32))*20 + T<<(uint(eD)%32)&12
	kn = *(*int32)(unsafe.Add(a, uint32(eE)))
	if kn != 0 {
		goto T
	}
	eF = au + 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	bo = eF
ch:
	if bo != eA {
		au = bo
		goto ce
	}
cd:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = c8
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = c8
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	kq = kp & 223
	*(*uint8)(unsafe.Add(a, uint32(ar)+4)) = uint8(kq)
b9:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+C)+19)))
	eI = int32(int64(int32(20)<<(uint(bp)%32)) + int64(C))
	eJ = int32(1) << (uint(bp) % 32)
	eK = int32(int64(int32(2)<<(uint(bp)%32)) + int64(int32(-1)))
	U = w & eK
	kr = *(*int32)(unsafe.Add(a, _consts[5]))
	eL = kr + eI
	if eJ < 32769 {
		goto ci
	}
	eM = 2
	ks = *(*int32)(unsafe.Add(a, uint32(eL+int32(uint32(U)>>(uint(eM)%32))*20+U<<(uint(eM)%32)&12)))
	bq = ks
cj:
	if bq == 0 {
		goto b
	}
	eN = bq
	eO = U
ck:
	br = C + -20 + eN*20
	bs = e + br
	ku = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ku != w {
		goto cl
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if eP == base.I32_trunc_sat_f64_u(s) {
		D = br
		goto h
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(eP)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c9
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ix
	kv = Fn2594(m, b+496, b+480)
	a = m.M
	if kv != 0 {
		D = br
		goto h
	}
cl:
	V = (eO + 1) & eK
	kw = *(*int32)(unsafe.Add(a, _consts[5]))
	eQ = kw + eI
	if eJ < 32769 {
		goto cm
	}
	eR = 2
	kx = *(*int32)(unsafe.Add(a, uint32(eQ+int32(uint32(V)>>(uint(eR)%32))*20+V<<(uint(eR)%32)&12)))
	bt = kx
cn:
	if bt != 0 {
		eN = bt
		eO = V
		goto ck
	}
	goto b
S:
	kl = Fn2490(m, ae)
	a = m.M
	at = kl
	goto R
ca:
	ae = base.F64_convert_i32_s(int32(10) << (uint(as) % 32))
	goto cb
co:
	eH = au + 1
	*(*uint16)(unsafe.Add(a, uint32(eG))) = uint16(eH)
	bo = eH
	goto ch
T:
	eC = T + 1
	goto cf
cg:
	eG = bn + T>>3*20 + T<<1&14
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if ko == 0 {
		goto co
	}
	goto T
ci:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(eL+U>>3*20+U<<1&14))))
	bq = kt
	goto cj
cm:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+V>>3*20+V<<1&14))))
	bt = ky
	goto cn
b3:
	if ap == 1 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, _consts[53]))
	eW = ap * 24
	eX = eV + eW
	eY = e + eX
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+6)))
	if 11 < uint32(aw) {
		goto cp
	}
	if aw == 0 {
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	bu = e + kE + 8
	bv = 0
cq:
	kF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kF == w {
		goto cr
	}
	eZ = bv + 1
	if aw != eZ {
		bu = bu + 12
		bv = eZ
		goto cq
	}
	goto b
U:
	kH = *(*int32)(unsafe.Add(a, uint32(e+e2+eW)+8))
	e3 = e + kH + e1*12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4 == base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(e3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(e4)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = da
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iz
	kI = Fn2594(m, b+544, b+528)
	a = m.M
	if kI == 0 {
		goto b
	}
	goto f
cr:
	e1 = bv + 1
	e2 = eV
	goto U
cp:
	e0 = Fn1585(m, eX, aw, w)
	a = m.M
	if e0 == 0 {
		goto b
	}
	kG = *(*int32)(unsafe.Add(a, _consts[53]))
	e1 = e0
	e2 = kG
	goto U
bZ:
	e5 = -2147483648
	goto b0
b1:
	e6 = 0
	goto b2
ao:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iN
	Fn1516(m, b+2144, b+192, b+176, b+160, v)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto ap
ar:
	e8 = bx
	goto as
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aJ)
	bX = base.F64_convert_i32_s(d)
	if -1 < d {
		aK = d
		goto cs
	}
	if base.F64_gt(bX, float64(0)) != 0 {
		goto ct
	}
	fZ = 0
cu:
	aK = fZ
cs:
	if 2147483646 < uint32(aK) {
		goto V
	}
	if base.F64_ne(bX, base.F64_convert_i32_u(aK)) != 0 {
		goto V
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i8
	Fn2578(m, aJ, aK, b+208)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto d
j:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i2
	lr = *(*int32)(unsafe.Add(a, _consts[53]))
	lO = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fW = f + base.I32_trunc_sat_f64_u(lO)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(fW)+6)))
	if bU != 0 {
		goto cv
	}
	fX = fW + 12
cw:
	ls = *(*int32)(unsafe.Add(a, uint32(fX)))
	if bU != 0 {
		goto cx
	}
	fY = 20
cy:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(f+ls+(ad+-1)*fY+16))))
	if lt&2 == 0 {
		goto ad
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i6
	Fn1135(m, b+2144, b+304, b+288)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lP = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = base.I32_trunc_sat_f64_u(lP)
	goto r
W:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cz
	}
	fU = 2147483647
cA:
	if base.F64_ne(H, H) != 0 {
		goto cB
	}
	bR = fU
cC:
	if bR != 0 {
		ad = bR
		goto j
	}
	goto c
ae:
	if base.I32_wrap_i64(q) != 5 {
		goto cD
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if fJ == 0 {
		goto c
	}
	lc = 0
	ld = *(*int32)(unsafe.Add(a, _consts[53]))
	le = *(*int32)(unsafe.Add(a, uint32(f+ld+aA*24)+8))
	aG = le + f + 17
	bO = lc
cE:
	lf = *(*int32)(unsafe.Add(a, uint32(aG+-5)))
	if lf != base.I32_trunc_sat_f64_u(t) {
		goto cF
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if lg&255 == 5 {
		goto cG
	}
cF:
	fK = bO + 1
	if fJ != fK {
		aG = aG + 12
		bO = fK
		goto cE
	}
	goto c
g:
	if F == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(F-lb), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto W
	}
	fI = base.I32_trunc_sat_f64_s(H)
	if fI != 0 {
		ad = fI
		goto j
	}
	goto c
af:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if fq&8 != 0 {
		goto cH
	}
	if bE < 1 {
		goto c
	}
	aa = Z
cI:
	bF = f + aa
	kX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if kX != x {
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if fr == base.I32_trunc_sat_f64_u(t) {
		F = aa
		goto g
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fr)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = db
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iR
	kY = Fn2594(m, b+336, b+320)
	a = m.M
	if kY != 0 {
		F = aa
		goto g
	}
cJ:
	fs = aa + 20
	if fs < fk {
		aa = fs
		goto cI
	}
	goto c
ag:
	fn = fl
	goto ah
cH:
	if fq&32 == 0 {
		goto cK
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iT
	ft = b + 2144
	kZ = 0
	fu = *(*int32)(unsafe.Add(a, _consts[5]))
	lL = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aC = fu + base.I32_trunc_sat_f64_u(lL)
	k0 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bG = fu + k0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aD = bH & 31
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	fw = int32(1) << (uint(bH) % 32)
	if fw < 16 {
		aE = kZ
		goto X
	}
	if 15 < uint32(aD) {
		goto cL
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aD) % 32))
cM:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aE = base.I32_trunc_sat_f64_s(af)
X:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aE == 0 {
		goto cN
	}
	base.MemoryFill(m, bI, int32(0), aE)
cN:
	if fv < 1 {
		goto cO
	}
	aF = 0
cP:
	k2 = *(*int32)(unsafe.Add(a, uint32(bG+aF*20)))
	fx = k2
cQ:
	ab = fx & int32(int64(int32(2)<<(uint(aD)%32))+int64(int32(-1)))
	if fw < 32769 {
		goto cR
	}
	fy = 2
	fz = bI + int32(uint32(ab)>>(uint(fy)%32))*20 + ab<<(uint(fy)%32)&12
	k3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if k3 != 0 {
		goto Z
	}
	fA = aF + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	bJ = fA
cS:
	if bJ != fv {
		aF = bJ
		goto cP
	}
cO:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(ft))) = dc
	*(*int64)(unsafe.Add(a, uint32(ft)+8)) = dc
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	k6 = k5 & 223
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(k6)
cK:
	fD = f + Z
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+19)))
	fE = int32(int64(fD) + int64(int32(20)<<(uint(bK)%32)))
	fF = x
cT:
	ac = fF & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto cU
	}
	fG = 2
	k7 = *(*int32)(unsafe.Add(a, uint32(fE+int32(uint32(ac)>>(uint(fG)%32))*20+ac<<(uint(fG)%32)&12)))
	bL = k7
cV:
	if bL == 0 {
		goto c
	}
	bM = Z + -20 + bL*20
	bN = f + bM
	k9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if k9 != x {
		goto cW
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if fH == base.I32_trunc_sat_f64_u(t) {
		F = bM
		goto g
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fH)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dd
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iV
	la = Fn2594(m, b+368, b+352)
	a = m.M
	if la != 0 {
		F = bM
		goto g
	}
cW:
	fF = ac + 1
	goto cT
Y:
	k1 = Fn2490(m, af)
	a = m.M
	aE = k1
	goto X
cL:
	af = base.F64_convert_i32_s(int32(10) << (uint(aD) % 32))
	goto cM
cX:
	fC = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(fC)
	bJ = fC
	goto cS
Z:
	fx = ab + 1
	goto cQ
cR:
	fB = bI + ab>>3*20 + ab<<1&14
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	if k4 == 0 {
		goto cX
	}
	goto Z
cU:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(fE+ac>>3*20+ac<<1&14))))
	bL = k8
	goto cV
cG:
	ad = bO + 1
	goto j
cD:
	if aA == 1 {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[53]))
	fM = aA * 24
	fN = fL + fM
	fO = f + fN
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+6)))
	if 11 < uint32(aH) {
		goto cY
	}
	if aH == 0 {
		goto c
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	bP = f + lh + 8
	bQ = 0
cZ:
	li = *(*int32)(unsafe.Add(a, uint32(bP)))
	if li == x {
		goto c0
	}
	fP = bQ + 1
	if aH != fP {
		bP = bP + 12
		bQ = fP
		goto cZ
	}
	goto c
aa:
	lk = *(*int32)(unsafe.Add(a, uint32(f+fR+fM)+8))
	fS = f + lk + aI*12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT == base.I32_trunc_sat_f64_u(t) {
		ad = aI
		goto j
	}
	de = int64(*(*uint8)(unsafe.Add(a, uint32(fS+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fT)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = de
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iX
	ll = Fn2594(m, b+416, b+400)
	a = m.M
	if ll != 0 {
		ad = aI
		goto j
	}
	goto c
c0:
	aI = bQ + 1
	fR = fL
	goto aa
cY:
	fQ = Fn1585(m, fN, aH, x)
	a = m.M
	if fQ == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, _consts[53]))
	aI = fQ
	fR = lj
	goto aa
cz:
	fU = -2147483648
	goto cA
cB:
	bR = 0
	goto cC
cv:
	fX = f + lr + bU*24 + 8
	goto cw
cx:
	fY = 12
	goto cy
ct:
	fZ = -1
	goto cu
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = df
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jd
	Fn1126(m, b+2048, b+256, b+240, b+224)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2560(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k float64
	var e, l, n, E, f, d, F, o, p, q, r, s, t, u, v, G int32
	var g, w, H, I, b, h, x int32
	var i, y, z, A, B, C, J, D, K, L int64
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 4 {
		j = c
		goto f
	}
	if base.F64_lt(c, float64(2.251799813685248e+15)) != 0 {
		goto b
	}
	j = base.F64_add(c, float64(-2.251799813685248e+15))
f:
	l = 1
	n = base.I32_trunc_sat_f64_s(j)
	if n < l {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(n) < uint32(E) {
		x = l
		goto g
	}
b:
	f = 1
	if uint32(e) < 3 {
		b = f
		goto a
	}
	if e != 4 {
		k = c
		goto h
	}
	if base.F64_lt(c, float64(2.251799813685248e+15)) != 0 {
		b = f
		goto a
	}
	k = base.F64_add(c, float64(-2.251799813685248e+15))
h:
	d = base.I32_trunc_sat_f64_s(k)
	if d == 0 {
		b = f
		goto a
	}
	if d < 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(F) <= uint32(d) {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if p == o {
		b = o
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	s = p + -1
	i = base.I64_extend_i32_u(d)<<8 | base.I64_extend_i32_u(e&255) | int64(-9223372036854775807-1)
	y = 33
	z = (int64(uint64(i)>>(uint(y)%64)) ^ i) * -49064778989728563
	t = s & base.I32_wrap_i64(int64(uint64(z)>>(uint(y)%64))^z)
	A = *(*int64)(unsafe.Add(a, uint32(r+t<<3)))
	if A == 0 {
		b = q
		goto a
	}
	u = t
	B = A
i:
	if B != i {
		goto j
	}
	h = 1
d:
	x = h
g:
	return x
a:
	h = b
	goto d
c:
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	g = G + int32(uint32(d)>>5)&134217696
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	w = int32(uint32(d) >> 4)
	D = int64(1) << (uint(base.I64_extend_i32_u(w)) % 64)
	if J&D == 0 {
		b = 0
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	if I == H {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(K&D == 0) == 0 {
		goto e
	}
	h = 1
	goto d
j:
	v = (u + 1) & s
	C = *(*int64)(unsafe.Add(a, uint32(r+v<<3)))
	if base.B2i32(C == 0) == 0 {
		u = v
		B = C
		goto i
	}
	b = q
	goto a
e:
	L = *(*int64)(unsafe.Add(a, uint32(g)+8))
	b = base.I32_wrap_i64(int64(uint64(L)>>(uint(base.I64_extend_i32_u(w&63))%64))) & 1
	goto a
}
