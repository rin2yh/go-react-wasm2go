package p22

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p21"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, eF, eG, eH, eI, br, aY, eJ, eK, bs, bt, eL, eM, eN, eO, eP int64
	var aZ, eQ, eR, bu, bv, eS, eT, eU, eV, eW, a0, eX, eY, bw, bx, eZ int64
	var e0, e1, e2, e3, a1, e4, e5, by, bz, e6, e7, e8, e9, fa, a2, fb int64
	var fc, bA, bB, fd, fe, ff, fg, fh, a3, fi, fj, bC, bD, fk, fl, fm int64
	var fn, fo, a4, fp, fq, bE, bF, fr, fs, ft, fu, fv, a5, fw, fx, bG int64
	var bH, fy, fz, fA, fB, fC, a6, fD, fE, bI, bJ, fF, fG, fH, fI, fJ int64
	var a7, fK, fL, bK, bL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bM, fV int64
	var fW, fX, bN, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, bO int64
	var ga, bP, gb, bQ, gc, bR, gd, ge, gf, gg, gh, gi, a8, gj, gk, gl int64
	var gm, gn, bS, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, bT, bU, gD, gE, bV, gF, gG, gH, gI, gJ, gK, gL, gM, gN, bW int64
	var bX, gO, gP, bY, gQ, gR, gS, gT, gU, ai, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, bZ, g4, g5, g6, b0, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, b1, b2, hn, ho, b3, hp, hq, hr int64
	var hs, ht, hu, hv, b4, b5, b6, b7, b8, hw, hx, hy, hz, hA, hB, hC int64
	var b9, ca, cb, cc, cd, hD, hE, hF, hG, hH, aj, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, ce, hR, hS, hT, cf, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, cg, id, ie, ig int64
	var ch, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, ci, cj, it int64
	var iu, ck, iv, iw, ix, iy, iz, cl, cm, iA, iB, cn, co, iC, iD, cp int64
	var cq, iE, iF, iG, iH, iI, cr, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, cs, ct, iW, iX, cu, iY, iZ, i0, i1, i2, cv, i3 int64
	var i4, i5, i6, i7, i8, cw, i9, ja, jb, cx, jc, jd, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, cy, jo, cz, cA, f, cB, cC, cD, jp, d int64
	var jq, jr, js, jt, cE, cF, g, cG, cH, cI, ju, e, jv, jw, jx, jy int64
	var jz, jA int64
	var jB, b, jC, jD, aE, A, jE, jF, ak, B, jG, h, cJ, cK, jH, aF int32
	var al, C, jI, i, cL, cM, jJ, aG, am, D, jK, j, cN, cO, jL, aH int32
	var an, E, jM, k, cP, cQ, jN, aI, ao, F, jO, l, cR, cS, jP, aJ int32
	var ap, G, jQ, n, cT, cU, jR, aK, aq, H, jS, o, cV, cW, jT, aL int32
	var ar, I, jU, p, cX, cY, jV, aM, as, J, jW, q, cZ, c0, jX, aN int32
	var a9, ba, jY, r, c1, c2, jZ, j0, j1, j2, j3, c3, c4, c5, j4, c6 int32
	var c7, c8, j5, j6, j7, s, j8, j9, ka, kb, kc, kd, ke, kf, c9, da int32
	var db, kg, dc, dd, de, kh, df, dg, dh, ki, kj, kk, at, K, kl, t int32
	var di, dj, km, aO, kn, ko, au, L, kp, u, dk, dl, kq, aP, dm, kr int32
	var N, dn, ks, kt, ku, kv, kw, do, dp, dq, kx, dr, ds, dt, ky, kz int32
	var kA, kB, av, O, kC, v, du, dv, kD, aQ, kE, aw, P, kF, w, dw int32
	var dx, kG, aR, kH, ax, Q, kI, x, dy, dz, kJ, aS, dA, kK, R, dB int32
	var kL, kM, kN, kO, kP, dC, dD, dE, kQ, dF, dG, dH, kR, kS, kT, dI int32
	var kU, kV, kW, dJ, dK, dL, kX, dM, dN, dO, kY, kZ, k0, ay, S, k1 int32
	var y, dP, dQ, k2, aT, k3, k4, k5, k6, k7, dR, dS, dT, k8, k9, la int32
	var lb, lc, ld, az, T, le, z, dU, dV, lf, aA, lg, dW, lh, li, lj int32
	var lk, ll, dX, dY, dZ, lm, d0, d1, d2, ln, lo, lp, d3, lq, lr, ls int32
	var lt, d4, d5, d6, bb, aU, lu, lv, lw, aB, aV, d7, lx, ly, lz, lA int32
	var lB, lC, d8, d9, ea, bc, aW, lD, lE, lF, aC, aX, eb, lG, lH, lI int32
	var lJ, lK, lL, lM, lN, lO, lP int32
	var aD, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8 float64
	var l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo float64
	var mp, mq, mr, ms, mt, U, ec, bd, ed, V, ee, be, ef, mu, mv, mw float64
	var mx, W, eg, bf, eh, X, ei, bg, ej, Y, ek, bh, el, my, mz, mA float64
	var mB, mC, mD, mE, mF, Z, em, bi, en, aa, eo, bj, ep, mG, mH, mI float64
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, ab, eq, bk, er, ac, es, bl float64
	var et, ad, eu, bm, ev, ae, ew, bn, ex, mS, mT, mU, mV, af, ey, bo float64
	var ez, mW, mX, mY, mZ, eA, m0, ag, eB, bp, eC, ah, eD, bq, eE, m1 float64
	_, _, _ = jE, jF, jZ
	c = 0
	jB = m.G0
	b = jB - 2736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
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
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eG
	Fn572(m, b+2720, l1, b+1920)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eI
	Fn2612(m, b+2688, b+1904, 87784, 1369304)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	br = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if br != 1 {
		goto A
	}
	if base.F64_eq(aD, float64(1)) != 0 {
		goto v
	}
	if base.F64_eq(aD, float64(3)) != 0 {
		goto w
	}
	if base.F64_eq(aD, float64(26)) != 0 {
		goto c
	}
	if base.F64_ne(aD, float64(27)) != 0 {
		goto d
	}
c:
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jA
	Fn99(m, b+2720, l1, b+272)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 2736
	return
a:
	return
B:
	Fn2501(m, 42, 67560)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 67560)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2501(m, 42, 67560)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 67560)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2501(m, 42, 67560)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	lC = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = 72
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[2]))))
	bc = d9 * 12
	aW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3])))
	lD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	if uint32(lD) <= uint32(aW) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3]))) = aW + ea
	lE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(lE+int32(uint32(aW)>>4)))) = uint8(d8)
	aC = aW
I:
	aX = lC + aC
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aC + 16
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = eb
	cE = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cE
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cE
	Fn2574(m, aC, eb, b+1264)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g
	cG = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aC)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cI
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ju
	Fn776(m, b+2656, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jw
	Fn984(m, b+2080, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jy
	Fn2499(m, b+1120)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2501(m, 42, 67560)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lt = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = 72
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<1)+uint32(_consts[2]))))
	bb = d5 * 12
	aU = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	lu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(lu) <= uint32(aU) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = aU + d6
	lv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(aU)>>4)))) = uint8(d4)
	aB = aU
M:
	aV = lt + aB
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aB + 16
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7
	cz = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cz
	Fn2574(m, aB, d7, b+1712)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f
	cB = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aB)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cD
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jp
	Fn776(m, b+2640, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jr
	Fn984(m, b+2272, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jt
	Fn2499(m, b+1568)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 67560)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2501(m, 42, 67560)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(l1)
	lp = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = lp + l1
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(d3)+2416)))
	m1 = *(*float64)(unsafe.Add(a, uint32(d3)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jo
	Fn53(m, b+2720, l1, b+320)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
x:
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iV
	Fn55(m, b+2720, l1, b+512)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	Fn54(m, b+2720, l1)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cs
	ct = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ct
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iX
	az = b + 496
	T = b + 480
	le = m.G0
	z = le - 32
	m.G0 = z
	cu = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if cu != 1 {
		goto Q
	}
	iY = *(*int64)(unsafe.Add(a, uint32(T)+8))
	mW = *(*float64)(unsafe.Add(a, uint32(az)))
	mX = *(*float64)(unsafe.Add(a, uint32(T)))
	aA = base.B2i32(iY == 1) & base.F64_eq(mW, mX)
e:
	m.G0 = z + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	if aA != 0 {
		goto R
	}
	eA = float64(1)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = eA
	if aA != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(l1)
	lg = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = lg + l1
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+2384)))
	m0 = *(*float64)(unsafe.Add(a, uint32(dW)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i3
	Fn95(m, b+2672, l1, b+464)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
T:
	li = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if li != 9 {
		goto U
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i5
	Fn1099(m, b+2656, b+432)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
V:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l2))) = i8
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cw
	if cw == 1 {
		dX = l2
		goto W
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ja
	Fn1001(m, b+2720, b+416)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dX = b + 2720
W:
	ag = *(*float64)(unsafe.Add(a, uint32(dX)))
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	dZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
Y:
	if dZ&65536 == 0 {
		goto Z
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jb
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cx
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jd
	if cx == 1 {
		d0 = b + 2608
		goto aa
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jf
	Fn1001(m, b+2720, b+400)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	d0 = b + 2720
aa:
	ah = *(*float64)(unsafe.Add(a, uint32(d0)))
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	d2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(d2&-65665 | 128)
	ln = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if ln == 0 {
		goto B
	}
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jj
	Fn1531(m, b+2576, b+384, 32800, b+368, 1370888, 1)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jl
ad:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jn
	goto b
ae:
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iR
	Fn2612(m, b+2672, b+608, 68448, 1370744)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iT
	Fn53(m, b+2720, l1, b+592)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
af:
	Fn48(m, b+2720, l1)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ag:
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h7
	Fn57(m, b+2720, l1, b+976)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dI != 9 {
		goto ah
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h9
	Fn1099(m, b+2672, b+944)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
ai:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ic
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cg
	if cg == 1 {
		dJ = l2
		goto aj
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ie
	Fn1001(m, b+2720, b+928)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dJ = b + 2720
aj:
	ad = *(*float64)(unsafe.Add(a, uint32(dJ)))
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	dL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
al:
	if dL&65536 == 0 {
		goto am
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ig
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ch
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ii
	if ch == 1 {
		dM = b + 2624
		goto an
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ik
	Fn1001(m, b+2720, b+912)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	dM = b + 2720
an:
	ae = *(*float64)(unsafe.Add(a, uint32(dM)))
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	dO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(dO&-65665 | 128)
	kY = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if kY == 0 {
		goto E
	}
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = io
	Fn1531(m, b+2592, b+896, 32800, b+880, 1370384, 1)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iq
	Fn2612(m, b+2576, b+864, 87936, 1370456)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = is
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ci
	cj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ci
	it = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iu
	ay = b + 848
	S = b + 832
	k1 = m.G0
	y = k1 - 32
	m.G0 = y
	ck = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if ck != 1 {
		goto aq
	}
	iv = *(*int64)(unsafe.Add(a, uint32(S)+8))
	mS = *(*float64)(unsafe.Add(a, uint32(ay)))
	mT = *(*float64)(unsafe.Add(a, uint32(S)))
	aT = base.B2i32(iv == 1) & base.F64_eq(mS, mT)
f:
	m.G0 = y + 32
	if aT != 0 {
		goto ar
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k3 == 0 {
		goto D
	}
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cl
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cm
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	Fn1531(m, b+2720, b+816, 109416, b+800, 1370528, 1)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cn
	co = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iD
	Fn1531(m, b+2720, b+784, 109432, b+768, 1370600, 1)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
ar:
	if dI == 0 {
		goto C
	}
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cp
	cq = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cq
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cp
	Fn1139(m, b+2560, b+752, b+736, -1554927784)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if iG == 1 {
		dR = b + 2560
		goto as
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iI
	Fn1001(m, b+2704, b+720)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	dR = b + 2704
as:
	af = *(*float64)(unsafe.Add(a, uint32(dR)))
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	dT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
au:
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_s(dT | 4)
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	Fn1531(m, b+2720, b+704, 32800, b+688, 1370672, 1)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iN
av:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iP
	goto b
aw:
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hk
	Fn55(m, b+2720, l1, b+1424)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hm
	Fn2612(m, b+2672, b+1408, 87936, 1369952)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	b1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b1
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b1
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ho
	av = b + 1392
	O = b + 1376
	kC = m.G0
	v = kC - 32
	m.G0 = v
	b3 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if b3 != 1 {
		goto ax
	}
	hp = *(*int64)(unsafe.Add(a, uint32(O)+8))
	mG = *(*float64)(unsafe.Add(a, uint32(av)))
	mH = *(*float64)(unsafe.Add(a, uint32(O)))
	aQ = base.B2i32(hp == 1) & base.F64_eq(mG, mH)
g:
	m.G0 = v + 32
	if aQ != 0 {
		goto y
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hv
	Fn2612(m, b+2720, b+1360, 94056, 1370024)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b5
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b6
	b7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b4
	aw = b + 1344
	P = b + 1328
	kF = m.G0
	w = kF - 32
	m.G0 = w
	b8 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if b8 != 1 {
		goto ay
	}
	hw = *(*int64)(unsafe.Add(a, uint32(P)+8))
	mK = *(*float64)(unsafe.Add(a, uint32(aw)))
	mL = *(*float64)(unsafe.Add(a, uint32(P)))
	aR = base.B2i32(hw == 1) & base.F64_eq(mK, mL)
h:
	m.G0 = w + 32
	if aR != 0 {
		goto y
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hC
	Fn2612(m, b+2720, b+1312, 87824, 1370096)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ca
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cb
	cc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b9
	ax = b + 1296
	Q = b + 1280
	kI = m.G0
	x = kI - 32
	m.G0 = x
	cd = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if cd != 1 {
		goto az
	}
	hD = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	mO = *(*float64)(unsafe.Add(a, uint32(ax)))
	mP = *(*float64)(unsafe.Add(a, uint32(Q)))
	aS = base.B2i32(hD == 1) & base.F64_eq(mO, mP)
i:
	m.G0 = x + 32
	if aS != 0 {
		goto G
	}
	dA = b + 2720
	kK = *(*int32)(unsafe.Add(a, _consts[0]))
	R = kK + l1
	dB = 7
	*(*uint8)(unsafe.Add(a, uint32(R)+2016)) = uint8(dB)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(R)+2008)) = aj
	Fn2530(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(R)+2064)) = uint8(dB)
	*(*int64)(unsafe.Add(a, uint32(R)+2056)) = aj
	Fn2530(m, l1)
	a = m.M
	kL = 2
	*(*uint8)(unsafe.Add(a, uint32(R)+2048)) = uint8(kL)
	*(*int64)(unsafe.Add(a, uint32(R)+2040)) = aj
	*(*int64)(unsafe.Add(a, uint32(dA))) = aj
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = aj
y:
	kM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kM != 9 {
		goto aA
	}
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hJ
	Fn1099(m, b+2720, b+1088)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hL
aB:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hQ
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ce
	if ce == 1 {
		dC = l2
		goto aC
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hS
	Fn1001(m, b+2720, b+1072)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	dC = b + 2720
aC:
	ab = *(*float64)(unsafe.Add(a, uint32(dC)))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	dE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
aE:
	if dE&65536 == 0 {
		goto aF
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hT
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cf
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hV
	if cf == 1 {
		dF = b + 2640
		goto aG
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hX
	Fn1001(m, b+2720, b+1056)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	dF = b + 2720
aG:
	ac = *(*float64)(unsafe.Add(a, uint32(dF)))
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	dH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_s(dH&-65665 | 128)
	kR = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if kR == 0 {
		goto F
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h1
	Fn1531(m, b+2608, b+1040, 32800, b+1024, 1370240, 1)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h3
aJ:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h5
	goto b
aK:
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gC
	Fn2612(m, b+2672, b+1824, 87936, 1369664)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	bT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bT
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bT
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gE
	at = b + 1808
	K = b + 1792
	kl = m.G0
	t = kl - 32
	m.G0 = t
	bV = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if bV != 1 {
		goto aL
	}
	gF = *(*int64)(unsafe.Add(a, uint32(K)+8))
	my = *(*float64)(unsafe.Add(a, uint32(at)))
	mz = *(*float64)(unsafe.Add(a, uint32(K)))
	aO = base.B2i32(gF == 1) & base.F64_eq(my, mz)
j:
	m.G0 = t + 32
	if aO != 0 {
		goto aM
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gL
	Fn55(m, b+2720, l1, b+1776)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gN
	Fn2612(m, b+2656, b+1760, 87824, 1369736)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bW
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gP
	au = b + 1744
	L = b + 1728
	kp = m.G0
	u = kp - 32
	m.G0 = u
	bY = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if bY != 1 {
		goto aN
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	mC = *(*float64)(unsafe.Add(a, uint32(au)))
	mD = *(*float64)(unsafe.Add(a, uint32(L)))
	aP = base.B2i32(gQ == 1) & base.F64_eq(mC, mD)
k:
	m.G0 = u + 32
	if aP != 0 {
		goto K
	}
	dm = b + 2720
	kr = *(*int32)(unsafe.Add(a, _consts[0]))
	N = kr + l1
	dn = 7
	*(*uint8)(unsafe.Add(a, uint32(N)+2016)) = uint8(dn)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(N)+2008)) = ai
	Fn2530(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(N)+2064)) = uint8(dn)
	*(*int64)(unsafe.Add(a, uint32(N)+2056)) = ai
	Fn2530(m, l1)
	a = m.M
	ks = 2
	*(*uint8)(unsafe.Add(a, uint32(N)+2048)) = uint8(ks)
	*(*int64)(unsafe.Add(a, uint32(N)+2040)) = ai
	*(*int64)(unsafe.Add(a, uint32(dm))) = ai
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = ai
aM:
	kt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kt != 9 {
		goto aO
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gW
	Fn1099(m, b+2720, b+1536)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gY
aP:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g3
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bZ
	if bZ == 1 {
		do = l2
		goto aQ
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g5
	Fn1001(m, b+2720, b+1520)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	do = b + 2720
aQ:
	Z = *(*float64)(unsafe.Add(a, uint32(do)))
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	dq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
aS:
	if dq&65536 == 0 {
		goto aT
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g6
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b0
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g8
	if b0 == 1 {
		dr = b + 2640
		goto aU
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ha
	Fn1001(m, b+2720, b+1504)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	dr = b + 2720
aU:
	aa = *(*float64)(unsafe.Add(a, uint32(dr)))
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	dt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_s(dt&-65665 | 128)
	ky = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if ky == 0 {
		goto J
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = he
	Fn1531(m, b+2608, b+1488, 32800, b+1472, 1369880, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hg
aX:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(l1)
	j7 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = j7 + l1
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2416)))
	mu = *(*float64)(unsafe.Add(a, uint32(s)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ga
	Fn53(m, b+2720, l1, b+256)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	mv = *(*float64)(unsafe.Add(a, uint32(s)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = mv
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(s)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gb
	Fn95(m, b+2704, l1, b+240)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	mw = *(*float64)(unsafe.Add(a, uint32(s)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = mw
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(s)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gc
	Fn95(m, b+2704, l1, b+224)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	mx = *(*float64)(unsafe.Add(a, uint32(s)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = mx
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(s)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gd
	Fn95(m, b+2704, l1, b+208)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kc != 9 {
		goto aY
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	Fn1099(m, b+2640, b+176)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
aZ:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gi
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a8
	if a8 == 1 {
		c9 = l2
		goto a0
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gk
	Fn1001(m, b+2720, b+160)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	c9 = b + 2720
a0:
	W = *(*float64)(unsafe.Add(a, uint32(c9)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	db = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
a2:
	if db&65536 == 0 {
		goto z
	}
	if a8 == 1 {
		dc = l2
		goto a3
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gm
	Fn1001(m, b+2720, b+144)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	dc = b + 2720
a3:
	X = *(*float64)(unsafe.Add(a, uint32(dc)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	de = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
a5:
	if de&128 != 0 {
		goto z
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gn
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bS
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gq
	if bS == 1 {
		df = b + 2592
		goto a6
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gs
	Fn1001(m, b+2720, b+128)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	df = b + 2720
a6:
	Y = *(*float64)(unsafe.Add(a, uint32(df)))
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	dh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(dh&-65665 | 128)
	ki = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if ki == 0 {
		goto N
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gw
	Fn1531(m, b+2720, b+112, 32800, b+96, 1369592, 1)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gy
a9:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto b
v:
	j0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j0 != 9 {
		goto ba
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fR
	Fn1099(m, b+2672, b+64)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
bb:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fU
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	if bM == 1 {
		c3 = l2
		goto bc
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fW
	Fn1001(m, b+2720, b+48)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	c3 = b + 2720
bc:
	U = *(*float64)(unsafe.Add(a, uint32(c3)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	c5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
be:
	if c5&65536 == 0 {
		goto bf
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fX
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bN
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fZ
	if bN == 1 {
		c6 = b + 2624
		goto bg
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	Fn1001(m, b+2720, b+32)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	c6 = b + 2720
bg:
	V = *(*float64)(unsafe.Add(a, uint32(c6)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	c8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(c8&-65665 | 128)
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if j5 == 0 {
		goto O
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f5
	Fn1531(m, b+2592, b+16, 32800, b, 1369448, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f7
bj:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	goto b
d:
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aY
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eK
	bs = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aY
	ak = b + 1888
	B = b + 1872
	jG = m.G0
	h = jG - 32
	m.G0 = h
	bt = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if bt != aY {
		goto bk
	}
	eL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	lQ = *(*float64)(unsafe.Add(a, uint32(ak)))
	lR = *(*float64)(unsafe.Add(a, uint32(B)))
	aF = base.B2i32(eL == 1) & base.F64_eq(lQ, lR)
l:
	m.G0 = h + 32
	if aF != 0 {
		goto c
	}
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aZ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eR
	bu = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aZ
	al = b + 1856
	C = b + 1840
	jI = m.G0
	i = jI - 32
	m.G0 = i
	bv = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if bv != aZ {
		goto bl
	}
	eS = *(*int64)(unsafe.Add(a, uint32(C)+8))
	lU = *(*float64)(unsafe.Add(a, uint32(al)))
	lV = *(*float64)(unsafe.Add(a, uint32(C)))
	aG = base.B2i32(eS == 1) & base.F64_eq(lU, lV)
m:
	m.G0 = i + 32
	if aG != 0 {
		goto aK
	}
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a0
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eY
	bw = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a0
	am = b + 1456
	D = b + 1440
	jK = m.G0
	j = jK - 32
	m.G0 = j
	bx = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if bx != a0 {
		goto bm
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	lY = *(*float64)(unsafe.Add(a, uint32(am)))
	lZ = *(*float64)(unsafe.Add(a, uint32(D)))
	aH = base.B2i32(eZ == 1) & base.F64_eq(lY, lZ)
n:
	m.G0 = j + 32
	if aH != 0 {
		goto aw
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a1
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e5
	by = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a1
	an = b + 1008
	E = b + 992
	jM = m.G0
	k = jM - 32
	m.G0 = k
	bz = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if bz != a1 {
		goto bn
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	l6 = *(*float64)(unsafe.Add(a, uint32(an)))
	l7 = *(*float64)(unsafe.Add(a, uint32(E)))
	aI = base.B2i32(e6 == 1) & base.F64_eq(l6, l7)
o:
	m.G0 = k + 32
	if aI != 0 {
		goto ag
	}
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a2
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fc
	bA = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a2
	ao = b + 672
	F = b + 656
	jO = m.G0
	l = jO - 32
	m.G0 = l
	bB = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if bB != a2 {
		goto bo
	}
	fd = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ma = *(*float64)(unsafe.Add(a, uint32(ao)))
	mb = *(*float64)(unsafe.Add(a, uint32(F)))
	aJ = base.B2i32(fd == 1) & base.F64_eq(ma, mb)
p:
	m.G0 = l + 32
	if aJ != 0 {
		goto af
	}
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a3
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fj
	bC = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	ap = b + 640
	G = b + 624
	jQ = m.G0
	n = jQ - 32
	m.G0 = n
	bD = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if bD != a3 {
		goto bp
	}
	fk = *(*int64)(unsafe.Add(a, uint32(G)+8))
	me = *(*float64)(unsafe.Add(a, uint32(ap)))
	mf = *(*float64)(unsafe.Add(a, uint32(G)))
	aK = base.B2i32(fk == 1) & base.F64_eq(me, mf)
q:
	m.G0 = n + 32
	if aK != 0 {
		goto ae
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a4
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fq
	bE = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	aq = b + 576
	H = b + 560
	jS = m.G0
	o = jS - 32
	m.G0 = o
	bF = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if bF != a4 {
		goto bq
	}
	fr = *(*int64)(unsafe.Add(a, uint32(H)+8))
	mi = *(*float64)(unsafe.Add(a, uint32(aq)))
	mj = *(*float64)(unsafe.Add(a, uint32(H)))
	aL = base.B2i32(fr == 1) & base.F64_eq(mi, mj)
r:
	m.G0 = o + 32
	if aL != 0 {
		goto x
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a5
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fx
	bG = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	ar = b + 544
	I = b + 528
	jU = m.G0
	p = jU - 32
	m.G0 = p
	bH = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if bH != a5 {
		goto br
	}
	fy = *(*int64)(unsafe.Add(a, uint32(I)+8))
	mm = *(*float64)(unsafe.Add(a, uint32(ar)))
	mn = *(*float64)(unsafe.Add(a, uint32(I)))
	aM = base.B2i32(fy == 1) & base.F64_eq(mm, mn)
s:
	m.G0 = p + 32
	if aM != 0 {
		goto x
	}
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a6
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fE
	bI = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	as = b + 352
	J = b + 336
	jW = m.G0
	q = jW - 32
	m.G0 = q
	bJ = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if bJ != a6 {
		goto bs
	}
	fF = *(*int64)(unsafe.Add(a, uint32(J)+8))
	mq = *(*float64)(unsafe.Add(a, uint32(as)))
	mr = *(*float64)(unsafe.Add(a, uint32(J)))
	aN = base.B2i32(fF == 1) & base.F64_eq(mq, mr)
t:
	m.G0 = q + 32
	if aN != 0 {
		goto P
	}
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a7
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fL
	bK = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a9 = b + 304
	ba = b + 288
	jY = m.G0
	r = jY - 32
	m.G0 = r
	bL = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if bL != a7 {
		goto bt
	}
u:
	m.G0 = r + 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	aE = base.I32_trunc_sat_f64_u(aD)
	A = base.I32_wrap_i64(br)
	jE = base.B2i32(A != 1)
	if A != 1 {
		goto bu
	}
	if aE == 1 {
		goto v
	}
bu:
	if A != 1 {
		goto bv
	}
	if aE == 3 {
		goto w
	}
bv:
	jF = base.B2i32(A != 1)
	if A != 1 {
		goto bw
	}
	if aE == 26 {
		goto c
	}
bw:
	if A != 1 {
		goto d
	}
	if aE == 27 {
		goto c
	}
	goto d
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cK = base.I32_wrap_i64(bt)
	if cK&-129 != 67 {
		goto bx
	}
	if cJ&-129 == 67 {
		eM = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(h))) = eO
		eP = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = eP
		jH = Fn2594(m, h+16, h)
		a = m.M
		aF = jH
		goto l
	}
bx:
	if cK != cJ {
		aF = 0
		goto l
	}
	lS = *(*float64)(unsafe.Add(a, uint32(ak)))
	lT = *(*float64)(unsafe.Add(a, uint32(B)))
	aF = base.B2i32(base.I32_trunc_sat_f64_u(lS) == base.I32_trunc_sat_f64_u(lT))
	goto l
bl:
	cL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cM = base.I32_wrap_i64(bv)
	if cM&-129 != 67 {
		goto by
	}
	if cL&-129 == 67 {
		eT = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(i))) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eW
		jJ = Fn2594(m, i+16, i)
		a = m.M
		aG = jJ
		goto m
	}
by:
	if cM != cL {
		aG = 0
		goto m
	}
	lW = *(*float64)(unsafe.Add(a, uint32(al)))
	lX = *(*float64)(unsafe.Add(a, uint32(C)))
	aG = base.B2i32(base.I32_trunc_sat_f64_u(lW) == base.I32_trunc_sat_f64_u(lX))
	goto m
bm:
	cN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cO = base.I32_wrap_i64(bx)
	if cO&-129 != 67 {
		goto bz
	}
	if cN&-129 == 67 {
		e0 = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(j))) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = e3
		jL = Fn2594(m, j+16, j)
		a = m.M
		aH = jL
		goto n
	}
bz:
	if cO != cN {
		aH = 0
		goto n
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(am)))
	l5 = *(*float64)(unsafe.Add(a, uint32(D)))
	aH = base.B2i32(base.I32_trunc_sat_f64_u(l4) == base.I32_trunc_sat_f64_u(l5))
	goto n
bn:
	cP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cQ = base.I32_wrap_i64(bz)
	if cQ&-129 != 67 {
		goto bA
	}
	if cP&-129 == 67 {
		e7 = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = e7
		e8 = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(k))) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = fa
		jN = Fn2594(m, k+16, k)
		a = m.M
		aI = jN
		goto o
	}
bA:
	if cQ != cP {
		aI = 0
		goto o
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(an)))
	l9 = *(*float64)(unsafe.Add(a, uint32(E)))
	aI = base.B2i32(base.I32_trunc_sat_f64_u(l8) == base.I32_trunc_sat_f64_u(l9))
	goto o
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cS = base.I32_wrap_i64(bB)
	if cS&-129 != 67 {
		goto bB
	}
	if cR&-129 == 67 {
		fe = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(l))) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = fh
		jP = Fn2594(m, l+16, l)
		a = m.M
		aJ = jP
		goto p
	}
bB:
	if cS != cR {
		aJ = 0
		goto p
	}
	mc = *(*float64)(unsafe.Add(a, uint32(ao)))
	md = *(*float64)(unsafe.Add(a, uint32(F)))
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(mc) == base.I32_trunc_sat_f64_u(md))
	goto p
bp:
	cT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cU = base.I32_wrap_i64(bD)
	if cU&-129 != 67 {
		goto bC
	}
	if cT&-129 == 67 {
		fl = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = fl
		fm = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = fm
		fn = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = fn
		fo = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = fo
		jR = Fn2594(m, n+16, n)
		a = m.M
		aK = jR
		goto q
	}
bC:
	if cU != cT {
		aK = 0
		goto q
	}
	mg = *(*float64)(unsafe.Add(a, uint32(ap)))
	mh = *(*float64)(unsafe.Add(a, uint32(G)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(mg) == base.I32_trunc_sat_f64_u(mh))
	goto q
bq:
	cV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cW = base.I32_wrap_i64(bF)
	if cW&-129 != 67 {
		goto bD
	}
	if cV&-129 == 67 {
		fs = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ft
		fu = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = fv
		jT = Fn2594(m, o+16, o)
		a = m.M
		aL = jT
		goto r
	}
bD:
	if cW != cV {
		aL = 0
		goto r
	}
	mk = *(*float64)(unsafe.Add(a, uint32(aq)))
	ml = *(*float64)(unsafe.Add(a, uint32(H)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(mk) == base.I32_trunc_sat_f64_u(ml))
	goto r
br:
	cX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cY = base.I32_wrap_i64(bH)
	if cY&-129 != 67 {
		goto bE
	}
	if cX&-129 == 67 {
		fz = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = fz
		fA = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fC
		jV = Fn2594(m, p+16, p)
		a = m.M
		aM = jV
		goto s
	}
bE:
	if cY != cX {
		aM = 0
		goto s
	}
	mo = *(*float64)(unsafe.Add(a, uint32(ar)))
	mp = *(*float64)(unsafe.Add(a, uint32(I)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(mo) == base.I32_trunc_sat_f64_u(mp))
	goto s
bs:
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c0 = base.I32_wrap_i64(bJ)
	if c0&-129 != 67 {
		goto bF
	}
	if cZ&-129 == 67 {
		fG = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fG
		fH = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fH
		fI = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fI
		fJ = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fJ
		jX = Fn2594(m, q+16, q)
		a = m.M
		aN = jX
		goto t
	}
bF:
	if c0 != cZ {
		aN = 0
		goto t
	}
	ms = *(*float64)(unsafe.Add(a, uint32(as)))
	mt = *(*float64)(unsafe.Add(a, uint32(J)))
	aN = base.B2i32(base.I32_trunc_sat_f64_u(ms) == base.I32_trunc_sat_f64_u(mt))
	goto t
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	c2 = base.I32_wrap_i64(bL)
	if c2&-129 != 67 {
		goto bG
	}
	if c1&-129 == 67 {
		fM = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(ba)))
		*(*int64)(unsafe.Add(a, uint32(r))) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(ba)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fP
		jZ = Fn2594(m, r+16, r)
		a = m.M
		goto u
	}
bG:
	if c2 != c1 {
		goto u
	}
	goto u
ba:
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	Fn2612(m, b+2672, b+80, 32800, 1369376)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto bb
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		c4 = 0
		goto bH
	}
	ec = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), ec)), U)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto bI
	}
	ed = bd
bJ:
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ed))
bH:
	c5 = c4
	goto be
bI:
	ed = base.F64_add(bd, ec)
	goto bJ
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto bj
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		c7 = 0
		goto bK
	}
	ee = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), ee)), V)
	if base.F64_lt(be, float64(0)) != 0 {
		goto bL
	}
	ef = be
bM:
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ef))
bK:
	c8 = c7
	goto bi
bL:
	ef = base.F64_add(be, ee)
	goto bM
aY:
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gh
	Fn2612(m, b+2640, b+192, 32800, 1369520)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto aZ
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		da = 0
		goto bN
	}
	eg = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), eg)), W)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto bO
	}
	eh = bf
bP:
	da = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eh))
bN:
	db = da
	goto a2
bO:
	eh = base.F64_add(bf, eg)
	goto bP
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 0
	goto a9
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		dd = 0
		goto bQ
	}
	ei = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), ei)), X)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto bR
	}
	ej = bg
bS:
	dd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ej))
bQ:
	de = dd
	goto a5
bR:
	ej = base.F64_add(bg, ei)
	goto bS
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		dg = 0
		goto bT
	}
	ek = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), ek)), Y)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto bU
	}
	el = bh
bV:
	dg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(el))
bT:
	dh = dg
	goto a8
bU:
	el = base.F64_add(bh, ek)
	goto bV
aL:
	di = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dj = base.I32_wrap_i64(bV)
	if dj&-129 != 67 {
		goto bW
	}
	if di&-129 == 67 {
		gG = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(t))) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = gJ
		km = Fn2594(m, t+16, t)
		a = m.M
		aO = km
		goto j
	}
bW:
	if dj != di {
		aO = 0
		goto j
	}
	mA = *(*float64)(unsafe.Add(a, uint32(at)))
	mB = *(*float64)(unsafe.Add(a, uint32(K)))
	aO = base.B2i32(base.I32_trunc_sat_f64_u(mA) == base.I32_trunc_sat_f64_u(mB))
	goto j
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = base.I32_wrap_i64(bY)
	if dl&-129 != 67 {
		goto bX
	}
	if dk&-129 == 67 {
		gR = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = gR
		gS = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = gS
		gT = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(u))) = gT
		gU = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = gU
		kq = Fn2594(m, u+16, u)
		a = m.M
		aP = kq
		goto k
	}
bX:
	if dl != dk {
		aP = 0
		goto k
	}
	mE = *(*float64)(unsafe.Add(a, uint32(au)))
	mF = *(*float64)(unsafe.Add(a, uint32(L)))
	aP = base.B2i32(base.I32_trunc_sat_f64_u(mE) == base.I32_trunc_sat_f64_u(mF))
	goto k
aO:
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g0
	Fn2612(m, b+2720, b+1552, 32800, 1369808)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g2
	goto aP
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		dp = 0
		goto bY
	}
	em = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), em)), Z)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto bZ
	}
	en = bi
b0:
	dp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(en))
bY:
	dq = dp
	goto aS
bZ:
	en = base.F64_add(bi, em)
	goto b0
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	goto aX
aV:
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		ds = 0
		goto b1
	}
	eo = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), eo)), aa)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto b2
	}
	ep = bj
b3:
	ds = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ep))
b1:
	dt = ds
	goto aW
b2:
	ep = base.F64_add(bj, eo)
	goto b3
ax:
	du = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dv = base.I32_wrap_i64(b3)
	if dv&-129 != 67 {
		goto b4
	}
	if du&-129 == 67 {
		hq = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(v))) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = ht
		kD = Fn2594(m, v+16, v)
		a = m.M
		aQ = kD
		goto g
	}
b4:
	if dv != du {
		aQ = 0
		goto g
	}
	mI = *(*float64)(unsafe.Add(a, uint32(av)))
	mJ = *(*float64)(unsafe.Add(a, uint32(O)))
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(mI) == base.I32_trunc_sat_f64_u(mJ))
	goto g
ay:
	dw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dx = base.I32_wrap_i64(b8)
	if dx&-129 != 67 {
		goto b5
	}
	if dw&-129 == 67 {
		hx = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = hx
		hy = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = hy
		hz = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(w))) = hz
		hA = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = hA
		kG = Fn2594(m, w+16, w)
		a = m.M
		aR = kG
		goto h
	}
b5:
	if dx != dw {
		aR = 0
		goto h
	}
	mM = *(*float64)(unsafe.Add(a, uint32(aw)))
	mN = *(*float64)(unsafe.Add(a, uint32(P)))
	aR = base.B2i32(base.I32_trunc_sat_f64_u(mM) == base.I32_trunc_sat_f64_u(mN))
	goto h
az:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dz = base.I32_wrap_i64(cd)
	if dz&-129 != 67 {
		goto b6
	}
	if dy&-129 == 67 {
		hE = *(*int64)(unsafe.Add(a, uint32(ax)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = hE
		hF = *(*int64)(unsafe.Add(a, uint32(ax)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = hF
		hG = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(x))) = hG
		hH = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = hH
		kJ = Fn2594(m, x+16, x)
		a = m.M
		aS = kJ
		goto i
	}
b6:
	if dz != dy {
		aS = 0
		goto i
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(ax)))
	mR = *(*float64)(unsafe.Add(a, uint32(Q)))
	aS = base.B2i32(base.I32_trunc_sat_f64_u(mQ) == base.I32_trunc_sat_f64_u(mR))
	goto i
aA:
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hN
	Fn2612(m, b+2720, b+1104, 32800, 1370168)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hP
	goto aB
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		dD = 0
		goto b7
	}
	eq = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), eq)), ab)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto b8
	}
	er = bk
b9:
	dD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
b7:
	dE = dD
	goto aE
b8:
	er = base.F64_add(bk, eq)
	goto b9
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	goto aJ
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		dG = 0
		goto ca
	}
	es = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), es)), ac)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cb
	}
	et = bl
cc:
	dG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(et))
ca:
	dH = dG
	goto aI
cb:
	et = base.F64_add(bl, es)
	goto cc
ah:
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ib
	Fn2612(m, b+2672, b+960, 32800, 1370312)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto ai
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		dK = 0
		goto cd
	}
	eu = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), eu)), ad)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto ce
	}
	ev = bm
cf:
	dK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ev))
cd:
	dL = dK
	goto al
ce:
	ev = base.F64_add(bm, eu)
	goto cf
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto av
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		dN = 0
		goto cg
	}
	ew = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), ew)), ae)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto ch
	}
	ex = bn
ci:
	dN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ex))
cg:
	dO = dN
	goto ap
ch:
	ex = base.F64_add(bn, ew)
	goto ci
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dQ = base.I32_wrap_i64(ck)
	if dQ&-129 != 67 {
		goto cj
	}
	if dP&-129 == 67 {
		iw = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = iw
		ix = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(y))) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = iz
		k2 = Fn2594(m, y+16, y)
		a = m.M
		aT = k2
		goto f
	}
cj:
	if dQ != dP {
		aT = 0
		goto f
	}
	mU = *(*float64)(unsafe.Add(a, uint32(ay)))
	mV = *(*float64)(unsafe.Add(a, uint32(S)))
	aT = base.B2i32(base.I32_trunc_sat_f64_u(mU) == base.I32_trunc_sat_f64_u(mV))
	goto f
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		dS = 0
		goto ck
	}
	ey = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), ey)), af)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto cl
	}
	ez = bo
cm:
	dS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ez))
ck:
	dT = dS
	goto au
cl:
	ez = base.F64_add(bo, ey)
	goto cm
Q:
	dU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dV = base.I32_wrap_i64(cu)
	if dV&-129 != 67 {
		goto cn
	}
	if dU&-129 == 67 {
		iZ = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = i0
		i1 = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(z))) = i1
		i2 = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = i2
		lf = Fn2594(m, z+16, z)
		a = m.M
		aA = lf
		goto e
	}
cn:
	if dV != dU {
		aA = 0
		goto e
	}
	mY = *(*float64)(unsafe.Add(a, uint32(az)))
	mZ = *(*float64)(unsafe.Add(a, uint32(T)))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(mY) == base.I32_trunc_sat_f64_u(mZ))
	goto e
R:
	eA = float64(0)
	goto S
U:
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i7
	Fn2612(m, b+2656, b+448, 32800, 1370816)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto V
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		dY = 0
		goto co
	}
	eB = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), eB)), ag)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto cp
	}
	eC = bp
cq:
	dY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eC))
co:
	dZ = dY
	goto Y
cp:
	eC = base.F64_add(bp, eB)
	goto cq
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto ad
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		d1 = 0
		goto cr
	}
	eD = float64(4.294967296e+09)
	bq = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), eD)), ah)
	if base.F64_lt(bq, float64(0)) != 0 {
		goto cs
	}
	eE = bq
ct:
	d1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eE))
cr:
	d2 = d1
	goto ac
cs:
	eE = base.F64_add(bq, eD)
	goto ct
L:
	lw = Fn2503(m, d6, d4)
	a = m.M
	aB = lw
	goto M
H:
	lF = Fn2503(m, ea, d8)
	a = m.M
	aC = lF
	goto I
}
func Fn93(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, cQ, cR, cS, cT, cU, cV, ap, aq, cW, cX, ar, as, cY, cZ, O int64
	var at, c0, c1, au, C, av, c2, c3, c4, c5, c6, j, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, aw, ax, dn, ay int64
	var do, dp, dq, dr, ds, D, dt, du, dv, dw, dx, dy, dz, dA, P, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, az, aA, d3, d4, aB int64
	var d5, d6, d7, aC, d8, d9, ea, eb, ec, aD, Q, ed, ee, ef, aE, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, aF, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, aG, aH, aI, aJ, aK, eC, eD, eE, eF, eG int64
	var eH, aL, eI, eJ, R, eK, eL, eM, aM, E, eN, eO, eP, eQ, eR, aN int64
	var aO, eS, eT, eU, eV, aP, aQ, eW, eX, aR, aS, eY, eZ, e0, e1, e2 int64
	var e3, aT, e4, e5, e6, aU, e7, e8, e9, fa, fb, fc, fd, fe, S, ff int64
	var aV, fg, fh, fi, fj, fk, fl, aW, F, fm, fn, fo, fp, fq, aX, T int64
	var fr, fs, aY, aZ, ft, fu, fv, fw, fx, U, fy, fz, a0, a1, fA, fB int64
	var fC, fD, fE, V, fF, fG, a2, a3, fH, fI, fJ, fK, fL, fM, a4, fN int64
	var fO, a5, fP, fQ, a6, a7, a8, a9, ba, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, bb, bc, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, bd, be int64
	var bf, ga, gb, gc, gd, ge, gf, gg, bg, G, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, W, gC int64
	var gD, gE, bh, H, gF, gG, gH, bi, bj, gI, gJ, gK, gL, bk, bl, gM int64
	var gN int64
	var gO, b, gP, gQ, gR, gS, gT, bm, bn, bo, v, bp, bq, X, gU, gV int32
	var br, bs, bt, bu, bv, k, bw, Y, gW, gX, gY, bx, gZ, g0, g1, g2 int32
	var w, g3, g4, by, bz, bA, g5, bB, bC, bD, g6, bE, g7, bF, I, g8 int32
	var g9, ha, bG, bH, hb, hc, hd, he, bI, bJ, bK, hf, bL, c, bM, bN int32
	var hg, hh, hi, hj, hk, hl, bO, bP, hm, Z, hn, ho, aa, bQ, bR, hp int32
	var hq, hr, hs, ht, hu, bS, bT, hv, hw, hx, bU, bV, bW, hy, bX, bY int32
	var hz, bZ, b0, hA, hB, hC, b1, hD, hE, x, n, hF, g, b2, b3, hG int32
	var J, y, o, hH, h, b4, b5, hI, K, z, p, hJ, i, b6, b7, hK int32
	var A, b8, b9, ab, ac, hL, hM, hN, hO, hP, hQ, L, hR, N, ca, hS int32
	var hT, hU, hV, hW, hX, hY, ad, cb, cc, hZ, h0, h1, h2, h3, h4 int32
	var q, cd, ae, ce, e, h5, h6, d, cf, af, cg, h7, ag, r, ch, ah float64
	var ci, s, cj, ai, ck, h8, h9, cl, cm, t, cn, aj, co, ak, ia, cp float64
	var ib, al, cq, ic, cr, cs, ct, cu, id, ie, cv, cw, cx, ig, ih, l float64
	var cy, am, cz, cA, cB, u, cC, an, cD, cE, B, cF, ao, cG, cH, cI float64
	var ii, cJ, ij, cK, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv float64
	var iw, ix, cL, cM, iy, iz, iA, cN, cO, cP, iB float64
	_, _ = g3, hn
	f = 0
	gO = m.G0
	b = gO - 2224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cR
	Fn2612(m, b+2176, b+1648, 90568, 1142504)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cV
	Fn2612(m, b+2208, b+1632, 90592, 1142576)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ap
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cX
	Fn2612(m, b+2208, b+1616, 90712, 1142648)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ar
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cZ
	Fn2612(m, b+2208, b+1600, 87720, 1142720)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = O
	at = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = O
	if O == 1 {
		bm = b + 2128
		goto K
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c1
	Fn1001(m, b+2208, b+1584)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	bm = b + 2208
K:
	q = *(*float64)(unsafe.Add(a, uint32(bm)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
M:
	e = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = bo & -62914561
	if bp < 1 {
		goto u
	}
	bq = v + l1
	X = bp
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(X)
	au = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+640)))
	h5 = *(*float64)(unsafe.Add(a, uint32(bq)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h5
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = C
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = av
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c3
	Fn1682(m, b+2112, b+1568, b+1552, b+1536)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if c4 == 1 {
		br = b + 2112
		goto O
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c6
	Fn1001(m, b+2208, b+1520)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	br = b + 2208
O:
	h6 = *(*float64)(unsafe.Add(a, uint32(br)))
	d = base.F64_sub(float64(31), h6)
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = d
	bu = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if bu != 72 {
		goto R
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	k = base.I32_trunc_sat_f64_u(d)
S:
	if 2147483646 < uint32(k) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto w
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bw = base.I32_trunc_sat_f64_u(h7)
	Y = v + bw
	gW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(gW) <= uint32(k) {
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(gX) <= uint32(k) {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(v+gY+k<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ax
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dn
	if base.I32_wrap_i64(ax) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(bw)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ay
	do = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
	Fn1583(m, b+2208, b+1408, k)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dq
U:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ds
i:
	w = int32(1) << (uint(bt) % 32)
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	g3 = base.B2i32(D != 1)
	if D != 1 {
		goto x
	}
	if base.F64_ne(ag, float64(-1)) != 0 {
		goto x
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if dt == 1 {
		by = b + 2192
		goto V
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dv
	Fn1001(m, b+2208, b+1392)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	by = b + 2208
V:
	r = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
X:
	if bA&w == 0 {
		goto Y
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if dw == 1 {
		bB = b + 2160
		goto Z
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dy
	Fn1001(m, b+2208, b+1376)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	bB = b + 2208
Z:
	s = *(*float64)(unsafe.Add(a, uint32(bB)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ab:
	if bD&w == 0 {
		goto b
	}
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_s(w)
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dA
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dD
	Fn223(m, b+2208, b+1360, b+1344)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dF
	bE = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if bE == 72 {
		goto ac
	}
	if bE != 0 {
		goto ad
	}
	Fn2501(m, 42, 67560)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bn = 0
		goto ae
	}
	cd = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cd)), q)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto af
	}
	ce = ae
ag:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
ae:
	bo = bn
	goto M
af:
	ce = base.F64_add(ae, cd)
	goto ag
y:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ep
	Fn2612(m, b+2208, b+1072, 90520, 1143152)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eq
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	al = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(aF) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ib) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = al
	cq = float64(0)
	if base.F64_gt(al, cq)|base.F64_lt(al, cq) != 0 {
		goto ah
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = es
	Fn2612(m, b+2208, b+1056, 90544, 1143224)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	et = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(base.B2i32(et != 1) | base.F64_ne(ic, float64(-1)))
ah:
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ez
	Fn410(m, b+2192, l1, b+1040, b+1024, b+1008)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eB
	Fn2612(m, b+2208, b+992, 90752, 1143296)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aG
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if aI != 1 {
		goto ai
	}
	if base.F64_eq(cr, float64(0)) != 0 {
		goto f
	}
ai:
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(l3)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK != 1 {
		goto aj
	}
	if aJ != 1 {
		goto c
	}
	if base.F64_eq(cs, ct) != 0 {
		goto j
	}
c:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eH
	Fn2612(m, b+2208, b+944, 90520, 1143368)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aL
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eI
	if base.I32_wrap_i64(aL) != 7 {
		goto f
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(id) == 0 {
		goto ak
	}
f:
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aa = base.I32_trunc_sat_f64_u(ie)
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2168)))
	bQ = base.B2i32(eJ != 7)
	if bQ == 0 {
		goto al
	}
	bR = base.B2i32(aa != 0)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u((bQ | bR) & 1)
an:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = R
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eK
	if 1 < uint64(R+-1) {
		goto ao
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto z
	}
k:
	hr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hr == 0 {
		goto ap
	}
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aO
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eS
	Fn1531(m, b+2208, b+864, 90752, b+848, 1143440, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eV
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aQ
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eW
	Fn1531(m, b+2208, b+832, 90768, b+816, 1143512, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
l:
	m.G0 = b + 2224
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 0
	goto y
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	c = v + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	ak = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(l3))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	ia = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ia
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ed
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE != 1 {
		goto ar
	}
	if Q != 1 {
		goto d
	}
	if base.F64_ne(cp, ak) != 0 {
		goto d
	}
A:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = el
	goto y
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		bs = 0
		goto as
	}
	cf = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cf)), d)
	if base.F64_lt(af, float64(0)) != 0 {
		goto at
	}
	cg = af
au:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
as:
	bt = bs
	goto Q
at:
	cg = base.F64_add(af, cf)
	goto au
g:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aw
	goto h
R:
	if bu&-129 != 67 {
		goto av
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = de
	Fn1086(m, b+2208, b+1472, b+1456)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dg
	goto i
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aw
	}
	bv = 0
ax:
	k = bv
	goto S
aw:
	bv = -1
	goto ax
w:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = da
	Fn1683(m, b+2128, b+1440, b+1424)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto i
T:
	if j&4398046511104 != 0 {
		bx = b + 2208
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
av:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dk
	Fn1683(m, b+2208, b+1504, b+1488)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dm
	goto i
b:
	bL = X & int32(int64(w)^int64(int32(-1)))
	if bL != 0 {
		X = bL
		goto N
	}
	goto u
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = D
	if D != 1 {
		goto B
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dY != 1 {
		goto B
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	bG = base.F64_le(ag, h9)
	if bG != 0 {
		goto ay
	}
	cl = float64(0)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cl
	if bG != 0 {
		goto C
	}
	goto b
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bz = 0
		goto aA
	}
	ch = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), ch)), r)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aB
	}
	ci = ah
aC:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aA:
	bA = bz
	goto X
aB:
	ci = base.F64_add(ah, ch)
	goto aC
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bC = 0
		goto aD
	}
	cj = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cj)), s)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto aE
	}
	ck = ai
aF:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ck))
aD:
	bD = bC
	goto ab
aE:
	ck = base.F64_add(ai, cj)
	goto aF
ad:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dX
	Fn1126(m, b+2096, b+1264, b+1248, b+1232)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto b
ac:
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto D
	}
	I = base.I32_trunc_sat_f64_u(d)
aG:
	if 2147483646 < uint32(I) {
		goto E
	}
	if base.F64_ne(d, base.F64_convert_i32_u(I)) != 0 {
		goto E
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dH
	Fn2578(m, base.I32_trunc_sat_f64_u(h8), I, b+1280)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dJ
aH:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dR
	goto b
D:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aI
	}
	bF = 0
aJ:
	I = bF
	goto aG
aI:
	bF = -1
	goto aJ
E:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dP
	Fn1126(m, b+2080, b+1328, b+1312, b+1296)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto aH
C:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hc == 0 {
		goto aq
	}
	az = 4680971743651692544
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aA
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aA
	Fn1139(m, b+2208, b+1184, b+1168, 917785176)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aB
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d5
	if aB == 1 {
		bI = b + 2080
		goto aK
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d7
	Fn1001(m, b+1920, b+1152)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	bI = b + 1920
aK:
	t = *(*float64)(unsafe.Add(a, uint32(bI)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aM:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(int32(int64(bK) | int64(w)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aC
	Fn1531(m, b+2208, b+1136, 90736, b+1120, 1142792, 1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ec
	goto b
B:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d2
	bH = Fn2606(m, b+1216, b+1200)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if bH < 1 {
		goto aN
	}
	cm = float64(0)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cm
	if 0 < bH {
		goto b
	}
	goto C
ay:
	cl = float64(1)
	goto az
aN:
	cm = float64(1)
	goto aO
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bJ = 0
		goto aP
	}
	cn = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cn)), t)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto aQ
	}
	co = aj
aR:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
aP:
	bK = bJ
	goto aM
aQ:
	co = base.F64_add(aj, cn)
	goto aR
ar:
	bM = base.I32_wrap_i64(Q)
	bN = base.I32_wrap_i64(aE)
	if bN&-129 != 67 {
		goto aS
	}
	if bM&127 == 67 {
		goto aT
	}
aS:
	if bN != bM {
		goto d
	}
	if base.I32_trunc_sat_f64_u(cp) == base.I32_trunc_sat_f64_u(ak) {
		goto A
	}
	goto d
aT:
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ej
	hg = Fn2594(m, b+1104, b+1088)
	a = m.M
	if hg == 0 {
		goto d
	}
	goto A
aU:
	Fn2501(m, 42, 67560)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	ad = base.I32_trunc_sat_f64_u(iA)
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2168)))
	cb = base.B2i32(gB != 7)
	if cb == 0 {
		goto aV
	}
	cc = base.B2i32(ad != 0)
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u((cb | cc) & 1)
aX:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = W
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gC
	if 1 < uint64(W+-1) {
		goto aY
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto n
	}
o:
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h1 == 0 {
		goto aU
	}
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bi
	bj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bj
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gI
	Fn1531(m, b+2208, b+672, 90768, b+656, 1261880, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gL
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bk
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bl
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gM
	Fn1531(m, b+2208, b+640, 90752, b+624, 1261952, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto l
e:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if hC == 7 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4607182418800017408
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = e
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	ij = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ij
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fo
	Fn1682(m, b+2208, b+528, b+512, b+496)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
a1:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fq
	Fn72(m, b+2064, b+480)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if aX != 1 {
		goto a2
	}
	if base.F64_ne(cK, float64(2)) != 0 {
		goto p
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	ab = 5072
	ac = 5064
G:
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(c+ab))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fM
	iw = *(*float64)(unsafe.Add(a, uint32(c+ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = iw
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a4
	ix = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ix
	if a4 != 6 {
		goto a3
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fO
	Fn1507(m, b+1792, b+288)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(a5+-1) {
		goto a4
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto H
	}
I:
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	L = Fn2481(m, hQ, 72)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	N = v + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f9
	Fn2575(m, L, ca, b+176)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(L)
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = be
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gc
	Fn1138(m, b+2208, b+160, b+144, b+128)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ge
a5:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gg
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	iz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bg
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	Fn1689(m, b+2208, b+112, b+96, b+80, b+64)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gn
	hV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hV == 0 {
		goto a7
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gs
	Fn1531(m, b+2208, b+48, 90768, b+32, 1261736, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gy
	Fn1531(m, b+2208, b+16, 90752, b, 1261808, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto l
ap:
	Fn2501(m, 42, 67560)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if aI == 1 {
		l = cr
		goto a8
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eZ
	Fn1001(m, b+2208, b+800)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	l = ih
a8:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ba:
	if bT&3 == 0 {
		goto q
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e3
	Fn71(m, b+2208, b+784, b+768)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(aT+-1) {
		goto bb
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto q
	}
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	cu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	hn = base.B2i32(Z != 1)
	if Z != 1 {
		goto bc
	}
	if base.F64_eq(cu, float64(2)) != 0 {
		goto f
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = e
	if Z != 1 {
		goto c
	}
	if base.F64_eq(cu, float64(9)) != 0 {
		goto f
	}
	goto c
aj:
	bO = base.I32_wrap_i64(aJ)
	bP = base.I32_wrap_i64(aK)
	if bP&-129 != 67 {
		goto bd
	}
	if bO&-129 == 67 {
		goto be
	}
bd:
	if bP != bO {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cs) == base.I32_trunc_sat_f64_u(ct) {
		goto j
	}
	goto c
be:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eF
	hm = Fn2594(m, b+976, b+960)
	a = m.M
	if hm == 0 {
		goto c
	}
	goto j
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if aa != 0 {
		goto bf
	}
	cv = float64(0)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cv
	if aa == 0 {
		goto an
	}
	bR = 1
	goto am
bf:
	cv = float64(1)
	goto bg
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	ig = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aM
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eP
	Fn1682(m, b+2208, b+912, b+896, b+880)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eR
	goto k
ao:
	if R == 0 {
		goto k
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eM
	hp = Fn2487(m, b+928)
	a = m.M
	if hp == 0 {
		goto k
	}
	goto z
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bS = 0
		goto bh
	}
	cy = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cy)), l)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bi
	}
	cz = am
bj:
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
bh:
	bT = bS
	goto ba
bi:
	cz = base.F64_add(am, cy)
	goto bj
q:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e6
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aU
	if aU == 1 {
		bU = b + 2176
		goto bk
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e8
	Fn1001(m, b+2208, b+608)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	bU = b + 2208
bk:
	u = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bm:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fa
	Fn1001(m, b+1920, b+592)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	B = base.F64_neg(cE)
	if base.F64_lt(base.F64_abs(cE), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bo:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(bY & bW)
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fe
	Fn2612(m, b+2208, b+576, 90768, 1143584)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = S
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ff
	cH = *(*float64)(unsafe.Add(a, uint32(l3)))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aV != 1 {
		goto bp
	}
	if S != 1 {
		goto e
	}
	if base.F64_ne(cH, cI) != 0 {
		goto e
	}
J:
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fl
	goto l
bb:
	if aT == 0 {
		goto m
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e5
	hw = Fn2487(m, b+752)
	a = m.M
	if hw == 0 {
		goto m
	}
	goto q
bl:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bV = 0
		goto bq
	}
	cC = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cC)), u)
	if base.F64_lt(an, float64(0)) != 0 {
		goto br
	}
	cD = an
bs:
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
bq:
	bW = bV
	goto bm
br:
	cD = base.F64_add(an, cC)
	goto bs
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bX = 0
		goto bt
	}
	cF = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), cF)), B)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto bu
	}
	cG = ao
bv:
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bt:
	bY = bX
	goto bo
bu:
	cG = base.F64_add(ao, cF)
	goto bv
bp:
	bZ = base.I32_wrap_i64(S)
	b0 = base.I32_wrap_i64(aV)
	if b0&-129 != 67 {
		goto bw
	}
	if bZ&-129 == 67 {
		goto bx
	}
bw:
	if b0 != bZ {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cH) == base.I32_trunc_sat_f64_u(cI) {
		goto J
	}
	goto e
bx:
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fj
	hA = Fn2594(m, b+560, b+544)
	a = m.M
	if hA == 0 {
		goto e
	}
	goto J
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	b1 = base.I32_trunc_sat_f64_u(ii)
	if b1 != 0 {
		goto by
	}
	cJ = float64(0)
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cJ
	if b1 == 0 {
		goto a1
	}
	goto a0
by:
	cJ = float64(1)
	goto bz
p:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = T
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fs
	aY = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	x = b + 464
	n = b + 448
	hF = m.G0
	g = hF - 32
	m.G0 = g
	aZ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if aZ != T {
		goto bA
	}
	ft = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ik = *(*float64)(unsafe.Add(a, uint32(x)))
	il = *(*float64)(unsafe.Add(a, uint32(n)))
	J = base.B2i32(ft == 1) & base.F64_eq(ik, il)
r:
	m.G0 = g + 32
	if J != 0 {
		goto F
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = U
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fz
	a0 = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	y = b + 432
	o = b + 416
	hH = m.G0
	h = hH - 32
	m.G0 = h
	a1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if a1 != U {
		goto bB
	}
	fA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	io = *(*float64)(unsafe.Add(a, uint32(y)))
	ip = *(*float64)(unsafe.Add(a, uint32(o)))
	K = base.B2i32(fA == 1) & base.F64_eq(io, ip)
s:
	m.G0 = h + 32
	if K != 0 {
		goto bC
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = V
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fG
	a2 = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	z = b + 400
	p = b + 384
	hJ = m.G0
	i = hJ - 32
	m.G0 = i
	a3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if a3 != V {
		goto bD
	}
	fH = *(*int64)(unsafe.Add(a, uint32(p)+8))
	is = *(*float64)(unsafe.Add(a, uint32(z)))
	it = *(*float64)(unsafe.Add(a, uint32(p)))
	A = base.B2i32(fH == 1) & base.F64_eq(is, it)
t:
	m.G0 = i + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	if A != 0 {
		goto bE
	}
	b8 = 4784
bF:
	if A != 0 {
		goto bG
	}
	b9 = 4776
bH:
	ab = b8
	ac = b9
	goto G
a2:
	if base.I32_wrap_i64(aX) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(cK) == 2 {
		goto F
	}
	goto p
bA:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b3 = base.I32_wrap_i64(aZ)
	if b3&-129 != 67 {
		goto bI
	}
	if b2&-129 == 67 {
		fu = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(g))) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = fx
		hG = Fn2594(m, g+16, g)
		a = m.M
		J = hG
		goto r
	}
bI:
	if b3 != b2 {
		J = 0
		goto r
	}
	im = *(*float64)(unsafe.Add(a, uint32(x)))
	in = *(*float64)(unsafe.Add(a, uint32(n)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(im) == base.I32_trunc_sat_f64_u(in))
	goto r
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	ab = 4784
	ac = 4776
	goto G
bB:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b5 = base.I32_wrap_i64(a1)
	if b5&-129 != 67 {
		goto bJ
	}
	if b4&-129 == 67 {
		fB = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(h))) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = fE
		hI = Fn2594(m, h+16, h)
		a = m.M
		K = hI
		goto s
	}
bJ:
	if b5 != b4 {
		K = 0
		goto s
	}
	iq = *(*float64)(unsafe.Add(a, uint32(y)))
	ir = *(*float64)(unsafe.Add(a, uint32(o)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(iq) == base.I32_trunc_sat_f64_u(ir))
	goto s
bD:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b7 = base.I32_wrap_i64(a3)
	if b7&-129 != 67 {
		goto bK
	}
	if b6&-129 == 67 {
		fI = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = fI
		fJ = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = fJ
		fK = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(i))) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = fL
		hK = Fn2594(m, i+16, i)
		a = m.M
		A = hK
		goto t
	}
bK:
	if b7 != b6 {
		A = 0
		goto t
	}
	iu = *(*float64)(unsafe.Add(a, uint32(z)))
	iv = *(*float64)(unsafe.Add(a, uint32(p)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(iu) == base.I32_trunc_sat_f64_u(iv))
	goto t
bE:
	b8 = 5088
	goto bF
bG:
	b9 = 5080
	goto bH
a3:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fZ
	Fn2612(m, b+2032, b+368, 69336, 1475216)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f5
	Fn1689(m, b+2208, b+352, b+336, b+320, b+304)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f7
	goto a6
H:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	Fn2612(m, b+2208, b+256, 69336, 1261664)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = iy
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a8
	a9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fV
	Fn1689(m, b+2208, b+240, b+224, b+208, b+192)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fX
	goto a5
a4:
	if a5 == 0 {
		goto I
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fQ
	hL = Fn2487(m, b+272)
	a = m.M
	if hL == 0 {
		goto I
	}
	goto H
a7:
	Fn2501(m, 42, 67560)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if ad != 0 {
		goto bL
	}
	cN = float64(0)
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cN
	if ad == 0 {
		goto aX
	}
	cc = 1
	goto aW
bL:
	cN = float64(1)
	goto bM
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	iB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iB
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gH
	Fn1682(m, b+2208, b+720, b+704, b+688)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto o
aY:
	if W == 0 {
		goto o
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gE
	hZ = Fn2487(m, b+736)
	a = m.M
	if hZ == 0 {
		goto o
	}
	goto n
	goto n
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, bc, b, e, o, bd, p, C, be, aa, ab, ac, bf, ad, q, bg int32
	var r, D, bh, ae, af, ag, bi, bj, ah, bk, ai, aj, E, s, bl, bm int32
	var bn, bo, t, bp, bq, u, ak, al, am, v, br, bs, an, bt, bu, bv int32
	var bw, ao, ap, F, w, bx, by, bz, bA, n, bB, aq, x, ar, as, bC int32
	var f, bD, bE, bF, bG, bH, bI, at, g, au, G, bJ, bK, bL, av, bM int32
	var bN, bO, bP, bQ, aw, bR, ax, ay, bS, y, bT, az, aA, bU, z, bV int32
	var bW, bX, aB, h, aC, H, bY, bZ, b0, aD, b1, b2, b3, aE, i, aF int32
	var I, b4, b5, b6, aG, b7, b8, b9, ca, A, cb, B, aH, cc, cd, ce int32
	var cf, cg, J, K, L int32
	var c, ch, ci, cj, ck, aI, aJ, cl, cm, cn, co, aK, aL, aM, aN, cp int64
	var aO, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, N, cC, cD int64
	var cE, cF, j, cG, O, aP, cH, cI, P, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aQ, c3, c4 int64
	var Q, c5, aR, c6, c7, c8, c9, da, db, dc, dd, R, aS, de, df, dg int64
	var dh, S, di, dj, aT, aU, dk, dl, k, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, l, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, aV, aW, dU, aX int64
	var dV, dW, dX, dY, dZ, aY, d0, d1, d2, aZ, a0, d3, a1, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, d, er, es, T, et, eu, a2, ev, U, a3 float64
	var V, a4, a5, a6, W, a7, X, a8, a9, ba, Y, bb, ew, ex, ey float64
	_, _ = bD, bE
	Z = 0
	c = 0
	bc = m.G0
	b = bc - 1104
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto y
	}
	o = Z
z:
	if o == 0 {
		p = Z
		goto A
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bd
A:
	if p == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+p<<2&28)+uint32(_consts[14])))
	if int32(uint32(C)>>16) != p {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	aa = e + be
	ab = C & 65535
	ac = ab << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ci
	em = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = em
B:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aI
	ad = 0
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cl == 7 {
		goto C
	}
	q = ad
D:
	if q == 0 {
		r = ad
		goto E
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(e+q)+6)))
	r = bg
E:
	if r == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+r<<2&28)+uint32(_consts[15])))
	if int32(uint32(D)>>16) != r {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+q)+12))
	ae = e + bh
	af = D & 65535
	ag = af << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cm
	eo = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eo
F:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	Fn2612(m, b+1088, b+736, 103088, 1283624)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cp
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ep
	ah = b + 992
	bk = 2
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[2]))))
	E = ai * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(bl) <= uint32(s) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = s + aj
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(s)>>4)))) = uint8(bn)
	t = s
H:
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(t)
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bq + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	ak = t + 16
	al = 2147483647
	if uint32(ak) < uint32(al) {
		goto I
	}
	am = al
J:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = am
	eq = *(*float64)(unsafe.Add(a, uint32(b)+992))
	v = e + base.I32_trunc_sat_f64_u(eq)
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4607182418800017408
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bs)
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if an != 0 {
		goto K
	}
	bt = Fn2581(m, 103128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bt)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	Fn1456(m, b+1088, b+720, 1066760, b+704)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
L:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	Fn1682(m, b+1024, b+688, b+672, b+656)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[2]))))
	F = ao * 12
	w = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(bx) <= uint32(w) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = w + ap
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = 72
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(w)>>4)))) = uint8(bz)
	n = w
N:
	bB = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aq + n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	ar = n + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, aq+ar, int32(0), int32(32))
	as = e + n
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(n)
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	bD = base.B2i32(f != 72)
	bE = base.B2i32(f&-129 != 67)
	d = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d
	if f != 72 {
		goto O
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(er))))
	N = 1
	T = base.F64_convert_i32_u(bF)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	if N != 1 {
		goto Q
	}
	if base.F64_lt(d, T) != 0 {
		goto p
	}
R:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cg == 0 {
		goto S
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eg
	J = b + 592
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto q
	}
	if K&2147483519 == 67 {
		goto q
	}
	ey = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ey) != 0) != 0 {
		L = J
		goto T
	}
q:
	L = b + 576
T:
	eh = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
U:
	m.G0 = b + 1104
	return
y:
	o = base.I32_trunc_sat_f64_u(el)
	goto z
m:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	Fn1525(m, b+1088, b+768, 99136, 1283480)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		goto B
	}
a:
	return
C:
	q = base.I32_trunc_sat_f64_u(en)
	goto D
n:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	Fn1525(m, b+1088, b+752, 99152, 1283552)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto F
G:
	bo = Fn2503(m, aj, 7)
	a = m.M
	t = bo
	goto H
I:
	am = ak
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(an)
	goto L
M:
	bA = Fn2503(m, ap, 72)
	a = m.M
	n = bA
	goto N
O:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	Fn1690(m, b+1088, b+640)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	es = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	N = cB
	T = es
	goto P
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d
	if f != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(g) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto s
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	au = base.I32_trunc_sat_f64_u(et)
	G = e + au
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bJ) <= uint32(g) {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bK) <= uint32(g) {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bL+g<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto X
	}
	P = 1
	U = base.F64_reinterpret_i64(j)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = U
d:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c2
	Fn2612(m, b+1088, b+448, 103152, 1283696)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aQ
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = a3
	if base.I32_wrap_i64(aQ) == 7 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4607182418800017408
Z:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c4
	Fn2612(m, b+1088, b+432, 82352, 1283768)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Q
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c5
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if Q != 1 {
		goto aa
	}
	y = base.B2i32(aR == 1) & base.F64_eq(a5, a4)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	a6 = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = a6
	W = a6
ab:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = db
	a7 = float64(0)
	if base.F64_gt(W, a7)|base.F64_lt(W, a7) != 1 {
		goto ac
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dd
	Fn2612(m, b+1088, b+384, 83256, 1283840)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	R = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if R != 1 {
		goto ad
	}
	z = base.B2i32(aS == 1) & base.F64_eq(X, a8)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	a9 = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a9
	Y = a9
ae:
	bb = float64(0)
	if base.F64_gt(Y, bb)|base.F64_lt(Y, bb) != 1 {
		goto c
	}
af:
	bW = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if bW == 0 {
		goto ag
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn2612(m, b+928, b+320, 68512, 1283912)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	dk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	if f != 72 {
		goto ah
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
ai:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aC = base.I32_trunc_sat_f64_u(ew)
	H = e + aC
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bY) <= uint32(h) {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bZ) <= uint32(h) {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+b0+h<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d3
	if base.I32_wrap_i64(a0) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aC)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d4
	Fn1583(m, b+864, b+208, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
ak:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d6
i:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ec
	Fn1682(m, b+1088, b+192, b+176, b+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto o
Q:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	bH = Fn2606(m, b+624, b+608)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != -1 {
		goto R
	}
	goto p
V:
	if f&-129 != 67 {
		goto al
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cS
	Fn1086(m, b+1088, b+528, b+512)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cU
	goto d
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto am
	}
	at = 0
an:
	g = at
	goto W
am:
	at = -1
	goto an
s:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	Fn1683(m, b+1088, b+496, b+480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cO
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(au)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	cH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	Fn1583(m, b+1088, b+464, g)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	P = cI
	U = ev
	goto t
X:
	if j&4398046511104 == 0 {
		goto ao
	}
	av = b + 1088
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	O = cG
	a2 = eu
ap:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		U = a2
		goto t
	}
	goto b
ao:
	O = int64(uint64(j)>>43) & 255
	a2 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ap
al:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cY
	Fn1683(m, b+1088, b+560, b+544)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c0
	goto d
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	aw = base.I32_trunc_sat_f64_u(a3)
	if aw != 0 {
		goto aq
	}
	V = float64(0)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = V
	if aw == 0 {
		W = V
		goto ab
	}
	goto Z
aq:
	V = float64(1)
	goto ar
aa:
	ax = base.I32_wrap_i64(aR)
	ay = base.I32_wrap_i64(Q)
	if ay&-129 != 67 {
		goto as
	}
	if ax&-129 == 67 {
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = c7
		c8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = c8
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = c9
		bS = Fn2594(m, b+416, b+400)
		a = m.M
		y = bS
		goto e
	}
as:
	if ay != ax {
		y = 0
		goto e
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(a5) == base.I32_trunc_sat_f64_u(a4))
	goto e
g:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aZ
	goto h
c:
	d = base.F64_add(d, float64(1))
	goto o
ac:
	ba = *(*float64)(unsafe.Add(a, uint32(b)+992))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ba
	if uint64(S+-1) < 2 {
		Y = ba
		goto ae
	}
	if S == 0 {
		goto c
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	bV = Fn2487(m, b+336)
	a = m.M
	if bV == 0 {
		goto c
	}
	goto af
ad:
	az = base.I32_wrap_i64(aS)
	aA = base.I32_wrap_i64(R)
	if aA&-129 != 67 {
		goto at
	}
	if az&-129 == 67 {
		de = *(*int64)(unsafe.Add(a, uint32(b)+1096))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
		df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(b)+1048))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
		bU = Fn2594(m, b+368, b+352)
		a = m.M
		z = bU
		goto f
	}
at:
	if aA != az {
		z = 0
		goto f
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(a8))
	goto f
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	if f != 72 {
		goto au
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(d)
av:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aF = base.I32_trunc_sat_f64_u(ex)
	I = e + aF
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(b4) <= uint32(i) {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(b5) <= uint32(i) {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+b6+i<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aW
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dU
	if base.I32_wrap_i64(aW) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aF)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	dV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dV
	Fn1583(m, b+912, b+48, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
ax:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dX
l:
	A = Fn2481(m, bC, 72)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	B = e + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	dY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	Fn2575(m, A, aH, b+32)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(A)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	Fn1136(m, b+1088, b+16, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto c
ah:
	if f&-129 != 67 {
		goto ay
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dt
	Fn1086(m, b+1088, b+272, b+256)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dv
	goto i
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto az
	}
	aB = 0
aA:
	h = aB
	goto ai
az:
	aB = -1
	goto aA
v:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	Fn1683(m, b+880, b+240, b+224)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto i
aj:
	if k&4398046511104 != 0 {
		aD = b + 1088
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
ay:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dz
	Fn1683(m, b+1088, b+304, b+288)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	goto i
j:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aV
	goto k
au:
	if f&-129 != 67 {
		goto aB
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	Fn1086(m, b+1088, b+112, b+96)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dN
	goto l
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aC
	}
	aE = 0
aD:
	i = aE
	goto av
aC:
	aE = -1
	goto aD
x:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	Fn1683(m, b+1088, b+80, b+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dH
	goto l
aw:
	if l&4398046511104 != 0 {
		aG = b + 1088
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
aB:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	Fn1683(m, b+1088, b+144, b+128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dT
	goto l
S:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	goto U
}
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, E, F, cL, cM, G, H, cN, cO, I, J, cP, cQ, K, L, cR int64
	var cS, N, O, cT, cU, P, Q, cV, cW, R, S, cX, cY, T, U, cZ int64
	var c0, V, W, c1, c2, X, Y, c3, c4, Z, aa, c5, c6, ab, ac, c7 int64
	var c8, ad, ae, c9, da, af, ag, db, dc, ah, ai, dd, de, aj, ak, df int64
	var dg, al, am, dh, di, an, ao, dj, dk, ap, aq, dl, dm, ar, as, dn int64
	var do, at, au, dp, dq, av, aw, dr, ds, ax, ay, dt, du, az, aA, dv int64
	var dw, aB, aC, dx, dy, aD, aE, dz, dA, aF, aG, dB, dC, aH, aI, dD int64
	var dE, aJ, aK, dF, dG, aL, aM, dH, dI, aN, aO, dJ, dK, aP, aQ, dL int64
	var dM, aR, aS, dN, dO, aT, aU, dP, dQ, aV, aW, dR, dS, aX, aY, dT int64
	var dU, aZ, a0, dV, dW, a1, a2, dX, dY, a3, a4, dZ, d0, a5, a6, d1 int64
	var d2, a7, a8, d3, d4, a9, ba, d5, d6, bb, bc, d7, d8, bd, be, d9 int64
	var ea, bf, bg, eb, ec, bh, bi, ed, ee, bj, bk, ef, eg, x, bl, eh int64
	var bm, ei, ej, ek, bn, el, em, en, eo, ep, bo, eq, er, es, bp, et int64
	var eu, ev, ew, ex, bq, ey, ez, eA, br, eB, eC, eD, eE, eF, bs, eG int64
	var eH, eI, bt, eJ, eK, eL, eM, eN, bu, eO, eP, eQ, bv, eR, eS, eT int64
	var eU, eV, bw, bx, eW, eX, by, bz, eY, eZ, bA, bB, e0, e1, bC, bD int64
	var e2, e3, bE, bF, e4, e5, bG, bH, e6, e7, bI, bJ, e8, e9, bK, bL int64
	var fa, fb, bM, bN, fc, fd, bO, bP, fe, ff, bQ, bR, fg, fh, bS, bT int64
	var fi, fj, bU, bV, fk, fl, bW, bX, fm, fn, bY, bZ, fo, fp, b0, b1 int64
	var fq, fr, b2, b3, fs, ft, b4, b5, fu, fv, b6, b7, fw, fx, b8, b9 int64
	var fy, fz, ca, cb, fA, fB, cc, cd, fC, fD, ce, cf, fE, fF, cg, ch int64
	var fG, fH, ci, cj, fI, fJ, ck, cl, fK, fL int64
	var fM, b, d, cm, c, fN, fO, fP, cn, fQ, fR, fS, fT, fU, D, fV int32
	var fW, fX, co, fY, fZ, f0, f1, f2, f3, f4, cp, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, cq, gf, gg, gh, gi, gj, gk, gl, gm, gn, cr int32
	var gp, gq, gr, gs, gt, gu, gv, cs, gw, gx, gy, ct, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, cu, gK, gL, gM, gN, gO, gP, e, gQ int32
	var r, k, gR, f, cv, cw, gS, y, s, l, gT, g, cx, cy, gU, z int32
	var t, n, gV, h, cz, cA, gW, A, u, o, gX, i, cB, cC, gY, B int32
	var v, p, gZ, j, cD, cE, g0, C, g1, g2, cF, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, cG, hf, hg, hh, q, hi, hj, hk, hl int32
	var hm, hn, ho, hp, hq, cH, hr, hs, ht, hu, cI, hv, hw, hx, hy, cJ int32
	var hz, hA, hB, cK, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU float64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 float64
	w = 0
	fM = m.G0
	b = fM - 3824
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = w
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	hF = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = cm + base.I32_trunc_sat_f64_u(hF)
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	switch fN + -3 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	default:
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
d:
	m.G0 = b + 3824
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto d
E:
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ck
	cl = 4680872237849378816
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cl
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fL
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	hE = Fn2594(m, b+16, b)
	a = m.M
	if hE != 0 {
		goto b
	}
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
	goto d
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
	goto d
I:
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ci
	cj = 4680892029058678784
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cj
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ci
	hD = Fn2594(m, b+656, b+640)
	a = m.M
	if hD == 0 {
		goto a
	}
	goto c
D:
	if d != 195 {
		goto J
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cK = hA
K:
	if cK != 99 {
		goto a
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cg
	ch = 4680944805616812032
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ch
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cg
	hC = Fn2594(m, b+2512, b+2496)
	a = m.M
	if hC == 0 {
		goto a
	}
	goto b
A:
	if d != 195 {
		goto L
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cJ = hx
M:
	if cJ != 99 {
		goto a
	}
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ce
	cf = 4680943156349370368
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cf
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ce
	hz = Fn2594(m, b+2480, b+2464)
	a = m.M
	if hz != 0 {
		goto b
	}
	goto a
C:
	if d != 195 {
		goto N
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cI = ht
O:
	switch cI&65535 + -99 {
	case 0:
		goto P
	default:
		goto a
	case 3:
		goto Q
	}
B:
	if d != 195 {
		goto R
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cH = hp
S:
	switch cH&65535 + -102 {
	case 0:
		goto T
	default:
		goto a
	case 13:
		goto U
	}
w:
	if d != 195 {
		goto V
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = hg
W:
	switch base.I32_rotl(q+-98, int32(31)) {
	case 0:
		goto n
	default:
	case 3:
		goto f
	case 7:
		goto e
	case 8:
		goto X
	case 9:
		goto Y
	}
o:
	if q != 109 {
		goto a
	}
g:
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b2
	b3 = 4680934360256348160
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b3
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b2
	hn = Fn2594(m, b+2160, b+2144)
	a = m.M
	if hn != 0 {
		goto c
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b4
	b5 = 4680935459767975936
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b5
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b4
	ho = Fn2594(m, b+2128, b+2112)
	a = m.M
	if ho != 0 {
		goto c
	}
	goto a
z:
	if d != 195 {
		goto Z
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cG = hd
aa:
	if cG != 112 {
		goto a
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bQ
	bR = 4680927213430767616
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bR
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bQ
	hf = Fn2594(m, b+2096, b+2080)
	a = m.M
	if hf != 0 {
		goto b
	}
	goto a
v:
	if d != 195 {
		goto ab
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cF = g1
ac:
	switch cF&65535 + -97 {
	case 0:
		goto ad
	default:
		goto a
	case 3:
		goto ae
	case 12:
		goto af
	case 15:
		goto ag
	case 19:
		goto ah
	}
t:
	if d != 195 {
		goto ai
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cu = gI
aj:
	switch cu&65535 + -100 {
	case 0:
		goto ak
	default:
		goto a
	case 2:
		goto al
	case 5:
		goto am
	case 7:
		goto an
	case 9:
		goto ao
	}
u:
	if d != 195 {
		goto ap
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ct = gx
aq:
	switch ct&65535 + -97 {
	case 0:
		goto ar
	default:
		goto a
	case 3:
		goto as
	case 5:
		goto at
	case 10:
		goto au
	case 12:
		goto av
	case 15:
		goto aw
	case 19:
		goto ax
	}
p:
	if d != 195 {
		goto ay
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cs = gu
az:
	if cs != 99 {
		goto a
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aP
	aQ = 4680903573930770432
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aQ
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aP
	gw = Fn2594(m, b+1072, b+1056)
	a = m.M
	if gw != 0 {
		goto b
	}
	goto a
q:
	if d != 195 {
		goto aA
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cr = gm
aB:
	switch cr&65535 + -98 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		goto a
	case 14:
		goto aF
	}
x:
	if d != 195 {
		goto aG
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cq = gd
aH:
	switch cq&65535 + -98 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		goto a
	case 14:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	}
r:
	if d != 195 {
		goto aN
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cp = f3
aO:
	switch cp&65535 + -99 {
	case 0:
		goto aP
	default:
		goto a
	case 3:
		goto aQ
	case 6:
		goto aR
	case 8:
		goto aS
	case 13:
		goto aT
	case 15:
		goto aU
	case 20:
		goto I
	}
s:
	if d != 195 {
		goto aV
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = fT
aW:
	switch D + -99 {
	case 0:
		goto aX
	default:
		co = 0
	case 16:
		goto aY
	case 17:
		goto aZ
	}
a0:
	if D != 114 {
		goto a1
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = R
	S = 4680883232965656576
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = S
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	fY = Fn2594(m, b+176, b+160)
	a = m.M
	if fY != 0 {
		goto c
	}
a1:
	if co == 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = T
	U = 4680884332477284352
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = U
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	fZ = Fn2594(m, b+144, b+128)
	a = m.M
	if fZ != 0 {
		goto c
	}
	goto a
y:
	if d != 195 {
		goto a2
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cn = fO
a3:
	switch cn&65535 + -98 {
	case 0:
		goto E
	default:
		goto a
	case 14:
		goto a4
	case 20:
		goto a5
	}
a2:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cn = fP
	goto a3
a4:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = G
	H = 4680874436872634368
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = H
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	fR = Fn2594(m, b+112, b+96)
	a = m.M
	if fR != 0 {
		goto c
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = I
	J = 4680875536384262144
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = J
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	fS = Fn2594(m, b+80, b+64)
	a = m.M
	if fS != 0 {
		goto c
	}
	goto a
a5:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = E
	F = 4680873337361006592
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = F
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	fQ = Fn2594(m, b+48, b+32)
	a = m.M
	if fQ != 0 {
		goto b
	}
	goto a
aV:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = fU
	goto aW
aX:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = X
	Y = 4680876635895889920
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Y
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	f1 = Fn2594(m, b+240, b+224)
	a = m.M
	if f1 != 0 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Z
	aa = 4680881033942401024
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aa
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	f2 = Fn2594(m, b+208, b+192)
	a = m.M
	if f2 != 0 {
		goto b
	}
	goto a
aZ:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = V
	W = 4680879934430773248
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = W
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	f0 = Fn2594(m, b+368, b+352)
	a = m.M
	if f0 != 0 {
		goto b
	}
	goto a
aY:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = K
	L = 4680877735407517696
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = L
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	fV = Fn2594(m, b+336, b+320)
	a = m.M
	if fV != 0 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = N
	O = 4680878834919145472
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = O
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	fW = Fn2594(m, b+304, b+288)
	a = m.M
	if fW != 0 {
		goto b
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = P
	Q = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Q
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	fX = Fn2594(m, b+272, b+256)
	a = m.M
	if fX != 0 {
		goto b
	}
	co = 1
	goto a0
aN:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cp = f4
	goto aO
aQ:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ap
	aq = 4680890929547051008
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aq
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	gc = Fn2594(m, b+624, b+608)
	a = m.M
	if gc != 0 {
		goto b
	}
	goto a
aU:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = an
	ao = 4680889830035423232
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ao
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	gb = Fn2594(m, b+592, b+576)
	a = m.M
	if gb != 0 {
		goto b
	}
	goto a
aT:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aj
	ak = 4680887631012167680
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ak
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	f9 = Fn2594(m, b+560, b+544)
	a = m.M
	if f9 != 0 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = al
	am = 4680888730523795456
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = am
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	ga = Fn2594(m, b+528, b+512)
	a = m.M
	if ga != 0 {
		goto b
	}
	goto a
aS:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = 4680564374593601536
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	f8 = Fn2594(m, b+496, b+480)
	a = m.M
	if f8 != 0 {
		goto b
	}
	goto a
aR:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = af
	ag = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ag
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	f7 = Fn2594(m, b+464, b+448)
	a = m.M
	if f7 != 0 {
		goto b
	}
	goto a
aP:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ab
	ac = 4680885431988912128
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ac
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	f5 = Fn2594(m, b+432, b+416)
	a = m.M
	if f5 != 0 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ad
	ae = 4680886531500539904
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ae
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	f6 = Fn2594(m, b+400, b+384)
	a = m.M
	if f6 != 0 {
		goto b
	}
	goto a
aG:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cq = ge
	goto aH
aK:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = az
	aA = 4680894228081934336
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aA
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
	gj = Fn2594(m, b+784, b+768)
	a = m.M
	if gj != 0 {
		goto b
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aB
	aC = 4680898626128445440
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aC
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aB
	gk = Fn2594(m, b+752, b+736)
	a = m.M
	if gk != 0 {
		goto c
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aD
	aE = 4680899725640073216
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aE
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	gl = Fn2594(m, b+720, b+704)
	a = m.M
	if gl != 0 {
		goto c
	}
	goto a
aL:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ax
	ay = 4680897526616817664
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ay
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	gi = Fn2594(m, b+880, b+864)
	a = m.M
	if gi != 0 {
		goto b
	}
	goto a
aI:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = av
	aw = 4680896427105189888
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aw
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	gh = Fn2594(m, b+848, b+832)
	a = m.M
	if gh != 0 {
		goto b
	}
	goto a
aM:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = at
	au = 4680895327593562112
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = au
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	gg = Fn2594(m, b+816, b+800)
	a = m.M
	if gg != 0 {
		goto b
	}
	goto a
aJ:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ar
	as = 4680893128570306560
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = as
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	gf = Fn2594(m, b+688, b+672)
	a = m.M
	if gf != 0 {
		goto b
	}
	goto a
aA:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cr = gn
	goto aB
aE:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aL
	aM = 4680901374907514880
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aM
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	gs = Fn2594(m, b+976, b+960)
	a = m.M
	if gs != 0 {
		goto b
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aN
	aO = 4680903024174956544
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aO
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	gt = Fn2594(m, b+944, b+928)
	a = m.M
	if gt != 0 {
		goto c
	}
	goto a
aC:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aJ
	aK = 4680902474419142656
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aK
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aJ
	gr = Fn2594(m, b+1040, b+1024)
	a = m.M
	if gr != 0 {
		goto b
	}
	goto a
aF:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aH
	aI = 4680901924663328768
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aI
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	gq = Fn2594(m, b+1008, b+992)
	a = m.M
	if gq != 0 {
		goto b
	}
	goto a
aD:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aF
	aG = 4680900825151700992
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aG
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aF
	gp = Fn2594(m, b+912, b+896)
	a = m.M
	if gp != 0 {
		goto b
	}
	goto a
ay:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cs = gv
	goto az
ap:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ct = gy
	goto aq
av:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a7
	a8 = 4680911820267978752
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a8
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a7
	gH = Fn2594(m, b+1360, b+1344)
	a = m.M
	if gH != 0 {
		goto c
	}
	goto a
as:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a1
	a2 = 4680905223198212096
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a2
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a1
	gE = Fn2594(m, b+1200, b+1184)
	a = m.M
	if gE != 0 {
		goto b
	}
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a3
	a4 = 4680909621244723200
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = a4
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a3
	gF = Fn2594(m, b+1168, b+1152)
	a = m.M
	if gF != 0 {
		goto c
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = a5
	a6 = 4680910720756350976
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = a6
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a5
	gG = Fn2594(m, b+1136, b+1120)
	a = m.M
	if gG != 0 {
		goto c
	}
	goto a
aw:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aZ
	a0 = 4680908521733095424
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = a0
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aZ
	gD = Fn2594(m, b+1328, b+1312)
	a = m.M
	if gD != 0 {
		goto b
	}
	goto a
ax:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aX
	aY = 4680907422221467648
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aY
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aX
	gC = Fn2594(m, b+1296, b+1280)
	a = m.M
	if gC != 0 {
		goto b
	}
	goto a
au:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aV
	aW = 4680559976547090432
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aW
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aV
	gB = Fn2594(m, b+1264, b+1248)
	a = m.M
	if gB != 0 {
		goto b
	}
	goto a
at:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aT
	aU = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aU
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	gA = Fn2594(m, b+1232, b+1216)
	a = m.M
	if gA != 0 {
		goto b
	}
	goto a
ar:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aR
	aS = 4680904123686584320
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aS
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	gz = Fn2594(m, b+1104, b+1088)
	a = m.M
	if gz != 0 {
		goto b
	}
	goto a
ai:
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cu = gJ
	goto aj
ao:
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bh
	bi = 4680916218314489856
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bi
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bh
	gO = Fn2594(m, b+1744, b+1728)
	a = m.M
	if gO != 0 {
		goto b
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bj
	bk = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bk
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bj
	gP = Fn2594(m, b+1712, b+1696)
	a = m.M
	if gP == 0 {
		goto a
	}
	e = cm + l1
	hG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = hG
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = x
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = x
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eh
	Fn1693(m, b+3808, b+1680, b+1664)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a6
	}
	hH = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = hH
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bm
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bm
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ek
	r = b + 1648
	k = b + 1632
	gR = m.G0
	f = gR - 32
	m.G0 = f
	bn = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if bn != 1 {
		goto a7
	}
	el = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hI = *(*float64)(unsafe.Add(a, uint32(r)))
	hJ = *(*float64)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(el == 1) & base.F64_eq(hI, hJ)
h:
	m.G0 = f + 32
	if y != 0 {
		goto H
	}
	hM = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = hM
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bo
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bo
	es = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = es
	s = b + 1616
	l = b + 1600
	gT = m.G0
	g = gT - 32
	m.G0 = g
	bp = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if bp != 1 {
		goto a8
	}
	et = *(*int64)(unsafe.Add(a, uint32(l)+8))
	hN = *(*float64)(unsafe.Add(a, uint32(s)))
	hO = *(*float64)(unsafe.Add(a, uint32(l)))
	z = base.B2i32(et == 1) & base.F64_eq(hN, hO)
i:
	m.G0 = g + 32
	if z != 0 {
		goto G
	}
	hR = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hR
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bq
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eA
	t = b + 1584
	n = b + 1568
	gV = m.G0
	h = gV - 32
	m.G0 = h
	br = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if br != 1 {
		goto a9
	}
	eB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	hS = *(*float64)(unsafe.Add(a, uint32(t)))
	hT = *(*float64)(unsafe.Add(a, uint32(n)))
	A = base.B2i32(eB == 1) & base.F64_eq(hS, hT)
j:
	m.G0 = h + 32
	if A != 0 {
		goto m
	}
	hW = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = hW
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bs
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bs
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eI
	u = b + 1552
	o = b + 1536
	gX = m.G0
	i = gX - 32
	m.G0 = i
	bt = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if bt != 1 {
		goto ba
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	hX = *(*float64)(unsafe.Add(a, uint32(u)))
	hY = *(*float64)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(eJ == 1) & base.F64_eq(hX, hY)
k:
	m.G0 = i + 32
	if B != 0 {
		goto m
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = h1
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bu
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bu
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eQ
	v = b + 1520
	p = b + 1504
	gZ = m.G0
	j = gZ - 32
	m.G0 = j
	bv = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if bv != 1 {
		goto bb
	}
	eR = *(*int64)(unsafe.Add(a, uint32(p)+8))
	h2 = *(*float64)(unsafe.Add(a, uint32(v)))
	h3 = *(*float64)(unsafe.Add(a, uint32(p)))
	C = base.B2i32(eR == 1) & base.F64_eq(h2, h3)
l:
	m.G0 = j + 32
	if C == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4733283208366391296
	goto d
an:
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bf
	bg = 4680563275081973760
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bg
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bf
	gN = Fn2594(m, b+1488, b+1472)
	a = m.M
	if gN != 0 {
		goto b
	}
	goto a
am:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bd
	be = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = be
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bd
	gM = Fn2594(m, b+1456, b+1440)
	a = m.M
	if gM != 0 {
		goto b
	}
	goto a
al:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bb
	bc = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bc
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bb
	gL = Fn2594(m, b+1424, b+1408)
	a = m.M
	if gL != 0 {
		goto b
	}
	goto a
ak:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a9
	ba = 4680912919779606528
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ba
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a9
	gK = Fn2594(m, b+1392, b+1376)
	a = m.M
	if gK != 0 {
		goto b
	}
	goto a
a6:
	return
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cw = base.I32_wrap_i64(bn)
	if cw&-129 != 67 {
		goto bc
	}
	if cv&-129 == 67 {
		em = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = em
		en = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f))) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ep
		gS = Fn2594(m, f+16, f)
		a = m.M
		y = gS
		goto h
	}
bc:
	if cw != cv {
		y = 0
		goto h
	}
	hK = *(*float64)(unsafe.Add(a, uint32(r)))
	hL = *(*float64)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(base.I32_trunc_sat_f64_u(hK) == base.I32_trunc_sat_f64_u(hL))
	goto h
a8:
	cx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cy = base.I32_wrap_i64(bp)
	if cy&-129 != 67 {
		goto bd
	}
	if cx&-129 == 67 {
		eu = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(g))) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ex
		gU = Fn2594(m, g+16, g)
		a = m.M
		z = gU
		goto i
	}
bd:
	if cy != cx {
		z = 0
		goto i
	}
	hP = *(*float64)(unsafe.Add(a, uint32(s)))
	hQ = *(*float64)(unsafe.Add(a, uint32(l)))
	z = base.B2i32(base.I32_trunc_sat_f64_u(hP) == base.I32_trunc_sat_f64_u(hQ))
	goto i
a9:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cA = base.I32_wrap_i64(br)
	if cA&-129 != 67 {
		goto be
	}
	if cz&-129 == 67 {
		eC = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(h))) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = eF
		gW = Fn2594(m, h+16, h)
		a = m.M
		A = gW
		goto j
	}
be:
	if cA != cz {
		A = 0
		goto j
	}
	hU = *(*float64)(unsafe.Add(a, uint32(t)))
	hV = *(*float64)(unsafe.Add(a, uint32(n)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(hU) == base.I32_trunc_sat_f64_u(hV))
	goto j
ba:
	cB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cC = base.I32_wrap_i64(bt)
	if cC&-129 != 67 {
		goto bf
	}
	if cB&-129 == 67 {
		eK = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = eK
		eL = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = eL
		eM = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(i))) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eN
		gY = Fn2594(m, i+16, i)
		a = m.M
		B = gY
		goto k
	}
bf:
	if cC != cB {
		B = 0
		goto k
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(u)))
	h0 = *(*float64)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(hZ) == base.I32_trunc_sat_f64_u(h0))
	goto k
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cE = base.I32_wrap_i64(bv)
	if cE&-129 != 67 {
		goto bg
	}
	if cD&-129 == 67 {
		eS = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = eS
		eT = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j))) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = eV
		g0 = Fn2594(m, j+16, j)
		a = m.M
		C = g0
		goto l
	}
bg:
	if cE != cD {
		C = 0
		goto l
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(v)))
	h5 = *(*float64)(unsafe.Add(a, uint32(p)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(h4) == base.I32_trunc_sat_f64_u(h5))
	goto l
ab:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cF = g2
	goto ac
ah:
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bM
	bN = 4680920616361000960
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bN
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bM
	hb = Fn2594(m, b+2032, b+2016)
	a = m.M
	if hb != 0 {
		goto b
	}
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bO
	bP = 4680926113919139840
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bP
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bO
	hc = Fn2594(m, b+2000, b+1984)
	a = m.M
	if hc != 0 {
		goto c
	}
	goto a
af:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bG
	bH = 4680918417337745408
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bH
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bG
	g8 = Fn2594(m, b+1936, b+1920)
	a = m.M
	if g8 != 0 {
		goto b
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bI
	bJ = 4680425286372687872
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bJ
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bI
	g9 = Fn2594(m, b+1904, b+1888)
	a = m.M
	if g9 != 0 {
		goto c
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bK
	bL = 4680925014407512064
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bL
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bK
	ha = Fn2594(m, b+1872, b+1856)
	a = m.M
	if ha != 0 {
		goto c
	}
	goto a
ae:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bA
	bB = 4680917317826117632
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bB
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bA
	g5 = Fn2594(m, b+1840, b+1824)
	a = m.M
	if g5 != 0 {
		goto b
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bC
	bD = 4680922815384256512
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bD
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bC
	g6 = Fn2594(m, b+1808, b+1792)
	a = m.M
	if g6 != 0 {
		goto c
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bE
	bF = 4680923914895884288
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bF
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bE
	g7 = Fn2594(m, b+1776, b+1760)
	a = m.M
	if g7 != 0 {
		goto c
	}
	goto a
ad:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = by
	bz = 4680921715872628736
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bz
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = by
	g4 = Fn2594(m, b+2064, b+2048)
	a = m.M
	if g4 != 0 {
		goto b
	}
	goto a
ag:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bw
	bx = 4680919516849373184
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bx
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bw
	g3 = Fn2594(m, b+1968, b+1952)
	a = m.M
	if g3 != 0 {
		goto b
	}
	goto a
Z:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cG = he
	goto aa
V:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = hh
	goto W
e:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b0
	b1 = 4680933260744720384
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = b1
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b0
	hm = Fn2594(m, b+2224, b+2208)
	a = m.M
	if hm != 0 {
		goto c
	}
	goto o
f:
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bY
	bZ = 4680932161233092608
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bZ
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bY
	hl = Fn2594(m, b+2256, b+2240)
	a = m.M
	if hl != 0 {
		goto b
	}
	switch q + -109 {
	case 0:
		goto g
	default:
		goto a
	case 3:
		goto e
	}
n:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bW
	bX = 4680931061721464832
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bX
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bW
	hk = Fn2594(m, b+2288, b+2272)
	a = m.M
	if hk != 0 {
		goto b
	}
	switch q + -104 {
	case 0:
		goto f
	default:
		goto a
	case 5:
		goto g
	case 8:
		goto e
	}
Y:
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bU
	bV = 4680929962209837056
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bV
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bU
	hj = Fn2594(m, b+2320, b+2304)
	a = m.M
	if hj != 0 {
		goto b
	}
	switch q + -98 {
	case 0:
		goto n
	default:
		goto a
	case 6:
		goto f
	case 11:
		goto g
	case 14:
		goto e
	}
X:
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bS
	bT = 4680928862698209280
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bT
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bS
	hi = Fn2594(m, b+2192, b+2176)
	a = m.M
	if hi == 0 {
		goto o
	}
	goto b
R:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cH = hq
	goto S
T:
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b8
	b9 = 4680938208547045376
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = b9
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b8
	hs = Fn2594(m, b+2384, b+2368)
	a = m.M
	if hs != 0 {
		goto b
	}
	goto a
U:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b6
	b7 = 4680936559279603712
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b7
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b6
	hr = Fn2594(m, b+2352, b+2336)
	a = m.M
	if hr != 0 {
		goto b
	}
	goto a
N:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cI = hu
	goto O
Q:
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cc
	cd = 4680941507081928704
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cd
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cc
	hw = Fn2594(m, b+2448, b+2432)
	a = m.M
	if hw != 0 {
		goto b
	}
	goto a
P:
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ca
	cb = 4680939857814487040
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cb
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ca
	hv = Fn2594(m, b+2416, b+2400)
	a = m.M
	if hv != 0 {
		goto b
	}
	goto a
L:
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cJ = hy
	goto M
J:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cK = hB
	goto K
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, cC, cD, cE, ai, w, cF, cG, cH, cI, D, cJ, cK, E, aj, cL int64
	var cM, ak, al, cN, cO, cP, cQ, am, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, F, g, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, an, G, dl, ao, dm, dn, ap, x int64
	var do, dp, dq, dr, aq, ds, dt, ar, du, dv, dw, H, dx, dy, as, dz int64
	var dA, dB, dC, dD, dE, dF, I, at, au, av, dG, dH, aw, dI, dJ, dK int64
	var dL, dM, ax, dN, dO, dP, dQ, dR, dS, dT, ay, az, dU, dV, dW, dX int64
	var dY, J, dZ, d0, d1, d2, d3, d4, d5, d6, aA, d7, d8, d9, K, aB int64
	var aC, aD, f, aE, aF, aG, ea, aH, aI, d, eb, ec, aJ, aK, ed, ee int64
	var aL, ef, eg, eh, L, ei, ej, aM, ek, el, em, en, eo, ep, eq, N int64
	var aN, aO, aP, aQ, er, es, aR, et, eu, ev, ew, ex, aS, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aT, eL, eM, eN, aU, eO int64
	var eP, eQ, aV, aW, aX, aY, eR, eS, aZ, eT, eU, eV, O, eW, eX, a0 int64
	var eY, eZ, e0, e1, e2, a1, e3, a2, a3, e4, e5, a4, e6, e7, e8, e9 int64
	var fa, a5, fb, fc, fd, fe, ff, fg, fh, a6, a7, fi, fj, fk, fl, fm int64
	var fn, P, a8, fo, fp, fq, fr, a9, ba, fs, ft, bb, fu, bc, bd, fv int64
	var be, fw, fx, fy, fz, fA, fB, Q, bf, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var bg, R, bh int64
	var fZ, a, f0, bi, f1, S, f2, f3, f4, bj, y, z, f5, f6, f7, f8 int32
	var f9, ga, bk, h, gb, gc, gd, bl, ge, gf, gg, gh, bm, bn, gi, gj int32
	var gk, gl, bo, bp, bq, gm, gn, br, bs, bt, gp, gq, bu, gr, gs, bv int32
	var bw, bx, gt, by, bz, bA, gu, gv, gw, gx, gy, gz, gA, gB, gC, bB int32
	var bC, bD, T, A, gD, gE, gF, v, B, bE, gG, gH, gI, gJ, gK, gL int32
	var gM, bF, bG, bH, gN, gO, bI, bJ, bK, gP, gQ, bL, gR, gS, bM, bN int32
	var bO, gT, bP, bQ, bR, gU, gV, gW, gX, gY, gZ, g0, g1, g2, bS, bT int32
	var bU, g3, g4, bV, bW, bX, g5, g6, g7, g8, g9, bY, bZ, b0, ha, b1 int32
	var b2, b3, hb, hc, hd, he, hf, hg, hh, hi, hj, b4, U, b5, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht int32
	var b6, b7, hu, hv, hw, e, hx, hy, V, hz, hA, C, i, b8, W, b9 float64
	var j, ca, X, cb, hB, cc, k, cd, Y, ce, l, cf, Z, cg, ch, ci float64
	var hC, hD, n, cj, aa, ck, o, cl, ab, cm, hE, cn, p, co, ac, cp float64
	var q, cq, ad, cr, hF, hG, hH, r, cs, ae, ct, s, cu, af, cv, hI float64
	var t, cw, ag, cx, u, cy, ah, cz, hJ, hK, hL, cA, hM, cB, hN, hO float64
	_, _, _, _ = f5, gm, gN, g3
	c = 0
	fZ = m.G0
	a = fZ - 2176
	m.G0 = a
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
	cC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cD
	Fn2612(m, a+2112, a+1568, 87840, 1361168)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cE
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ai
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	w = ai & 4294967295
	if w != 7 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	bi = base.I32_trunc_sat_f64_u(b6)
	if bi != 0 {
		goto y
	}
	b7 = float64(0)
z:
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = b7
	if bi != 0 {
		goto k
	}
A:
	if w != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(b6) == 0 {
		goto l
	}
B:
	S = *(*int32)(unsafe.Add(b, _consts[0]))
	D = w
m:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cK
	Fn2612(m, a+2160, a+1520, 87920, 1361312)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = E
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aj
	if base.I32_wrap_i64(E) != 7 {
		goto C
	}
	hu = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(hu) == 0 {
		goto D
	}
C:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cM
	Fn2612(m, a+2160, a+1504, 87840, 1361384)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ak
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cO
	Fn2612(m, a+2160, a+1488, 88056, 1361456)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cQ
E:
	am = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = am
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cR
	if base.I32_wrap_i64(am) != 7 {
		goto F
	}
	hv = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(hv) == 0 {
		goto b
	}
F:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cV
	hw = *(*float64)(unsafe.Add(b, uint32(l3)))
	bj = base.I32_trunc_sat_f64_u(hw)
	y = S + bj
	e = float64(0)
G:
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = e
	z = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	f5 = base.B2i32(z != 72)
	if z != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	f6 = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(f6)
I:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if c0 != 1 {
		goto n
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if c1 != 1 {
		goto n
	}
	hx = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	hy = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_lt(hx, hy) != 0 {
		goto o
	}
J:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = d2
	Fn2612(m, a+2160, a+1424, 4208, 1362392)
	b = m.M
	gA = m.ExcPending
	if gA == 0 {
		d3 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
		*(*int64)(unsafe.Add(b, uint32(a)+2120)) = d3
		d4 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
		*(*int64)(unsafe.Add(b, uint32(a)+2112)) = d4
		goto E
	}
a:
	return
K:
	Fn2501(m, 42, 67560)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cI
	Fn1531(m, a+2096, a+1552, 4488, a+1536, 1361240, 1)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto A
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4607182418800017408
	if w == 0 {
		goto K
	}
	goto k
y:
	b7 = float64(1)
	goto z
l:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(b, uint32(l0))) = bh
	m.G0 = a + 2176
	return
b:
	hj = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	switch hj {
	case 0:
		goto L
	default:
	case 7:
		goto M
	}
N:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a))) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fV
	Fn1531(m, a+2160, a+16, 4488, a, 1363616, 1)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fX
g:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fY
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bg
	R = bg & 4294967295
	if R != 7 {
		D = R
		goto m
	}
	hO = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	if base.I32_trunc_sat_f64_u(hO) != 0 {
		D = R
		goto m
	}
	goto l
f:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 0
	goto b
D:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d6
	Fn2612(m, a+2160, a+960, 87784, 1362464)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aA
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = d7
	if aA != 1 {
		goto p
	}
	hC = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.F64_ne(hC, float64(18)) != 0 {
		goto p
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d9
	Fn2612(m, a+2160, a+944, 4488, 1362536)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = K
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aB
	switch base.I32_wrap_i64(K) {
	case 0:
		goto O
	default:
	case 7:
		goto P
	}
Q:
	aJ = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aK
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aK
	Fn1139(m, a+2160, a+768, a+752, -1595575382)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aL
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ef
	if aL == 1 {
		bF = a + 1968
		goto R
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eh
	Fn1001(m, a+2144, a+736)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bF = a + 2144
R:
	n = *(*float64)(unsafe.Add(b, uint32(bF)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
T:
	L = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	gN = base.B2i32(L == 1)
	if L == 1 {
		bI = l4
		goto U
	}
	ei = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ej
	Fn1001(m, a+1888, a+720)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	bI = a + 1888
U:
	o = *(*float64)(unsafe.Add(b, uint32(bI)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
W:
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_s(bK | bH)
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aM
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aM
	em = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = em
	Fn1531(m, a+2160, a+704, 88040, a+688, 1362608, 1)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eq
	Fn2612(m, a+2160, a+672, 87824, 1362680)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = N
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aN
	aO = N & 4294967295
	if aO != 7 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	hE = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bL = base.I32_trunc_sat_f64_u(hE)
	if bL != 0 {
		goto Y
	}
	cn = float64(0)
Z:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = cn
	if bL != 0 {
		goto q
	}
aa:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eI
	Fn448(m, a+2160, a+560, a+544, a+528)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto f
H:
	cW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cX
	Fn1690(m, a+2160, a+1472)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cZ
	goto I
o:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c7
	Fn2612(m, a+2032, a+1408, 67600, 1361528)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = e
	F = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	V = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if z != 72 {
		goto ab
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto r
	}
	h = base.I32_trunc_sat_f64_u(e)
ac:
	if 2147483646 < uint32(h) {
		goto s
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto s
	}
	gb = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(gb) <= uint32(h) {
		goto h
	}
	gc = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(gc) <= uint32(h) {
		goto h
	}
	gd = *(*int32)(unsafe.Add(b, uint32(y)+4))
	g = *(*int64)(unsafe.Add(b, uint32(S+gd+h<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g
i:
	G = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = G
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dl
	if base.I32_wrap_i64(G) != 0 {
		ap = G
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(bj)
	ao = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ao
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dm
	Fn1583(m, a+2000, a+1296, h)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	ap = dn
ae:
	hA = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	x = ap
	C = hA
af:
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = F
	if F != 1 {
		goto ag
	}
	if x != 1 {
		goto c
	}
	if base.F64_ne(V, C) != 0 {
		goto c
	}
t:
	gj = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if gj == 0 {
		goto ah
	}
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aq
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dt
	ar = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aq
	Fn1139(m, a+1984, a+1248, a+1232, -1595575382)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if du == 1 {
		bo = a + 1984
		goto ai
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dw
	Fn1001(m, a+2144, a+1216)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	bo = a + 2144
ai:
	i = *(*float64)(unsafe.Add(b, uint32(bo)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ak:
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	gm = base.B2i32(H == 1)
	if H == 1 {
		br = l4
		goto al
	}
	dx = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dy
	Fn1001(m, a+1888, a+1200)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	br = a + 1888
al:
	j = *(*float64)(unsafe.Add(b, uint32(br)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
an:
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_s(bt | bq)
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = as
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = as
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dB
	Fn1531(m, a+2160, a+1184, 88040, a+1168, 1361600, 1)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dF
	Fn2612(m, a+2160, a+1152, 87824, 1361672)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = I
	at = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = at
	au = I & 4294967295
	if au != 7 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 2
	hB = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bu = base.I32_trunc_sat_f64_u(hB)
	if bu != 0 {
		goto ap
	}
	cc = float64(0)
aq:
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = cc
	if bu != 0 {
		goto u
	}
ar:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dT
	Fn2612(m, a+2160, a+1040, 4488, 1362320)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ay
	dU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dX
	Fn448(m, a+2160, a+1024, a+1008, a+992)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dY
	J = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = J
	if 1 < uint64(J+-1) {
		goto as
	}
	ch = *(*float64)(unsafe.Add(b, uint32(l5)))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) != 1 {
		goto f
	}
	goto b
n:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c5
	f8 = Fn2606(m, a+1456, a+1440)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 != -1 {
		goto J
	}
	goto o
h:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = an
	goto i
j:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	hz = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	x = dk
	C = hz
	goto af
ab:
	if z&-129 != 67 {
		goto at
	}
	dc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = df
	Fn1086(m, a+2160, a+1360, a+1344)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto j
r:
	if base.F64_gt(e, float64(0)) != 0 {
		goto au
	}
	bk = 0
av:
	h = bk
	goto ac
au:
	bk = -1
	goto av
s:
	c8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = db
	Fn1683(m, a+2160, a+1328, a+1312)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto j
ad:
	if g&4398046511104 != 0 {
		bl = a + 2160
		*(*int64)(unsafe.Add(b, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
at:
	dg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dj
	Fn1683(m, a+2160, a+1392, a+1376)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto j
c:
	e = base.F64_add(e, float64(1))
	goto G
ag:
	bm = base.I32_wrap_i64(x)
	bn = base.I32_wrap_i64(F)
	if bn&-129 != 67 {
		goto aw
	}
	if bm&-129 == 67 {
		goto ax
	}
aw:
	if bn != bm {
		goto c
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(C) {
		goto t
	}
	goto c
ax:
	do = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dr
	gi = Fn2594(m, a+1280, a+1264)
	b = m.M
	if gi == 0 {
		goto c
	}
	goto t
ay:
	Fn2501(m, 42, 67560)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2501(m, 42, 67560)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bp = 0
		goto az
	}
	b8 = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), b8)), i)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aA
	}
	b9 = W
aB:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
az:
	bq = bp
	goto ak
aA:
	b9 = base.F64_add(W, b8)
	goto aB
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bs = 0
		goto aC
	}
	ca = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ca)), j)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aD
	}
	cb = X
aE:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
aC:
	bt = bs
	goto an
aD:
	cb = base.F64_add(X, ca)
	goto aE
u:
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = av
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dH
	aw = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = av
	Fn1139(m, a+1968, a+1136, a+1120, -1595575382)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if dI == 1 {
		bv = a + 1968
		goto aF
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dK
	Fn1001(m, a+2144, a+1104)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	bv = a + 2144
aF:
	k = *(*float64)(unsafe.Add(b, uint32(bv)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aH:
	if H == 1 {
		by = l4
		goto aI
	}
	dL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dM
	Fn1001(m, a+1888, a+1088)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	by = a + 1888
aI:
	l = *(*float64)(unsafe.Add(b, uint32(by)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aK:
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_s(bA | bx)
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ax
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ax
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dP
	Fn1531(m, a+2160, a+1072, 88040, a+1056, 1361744, 1)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dR
	goto ar
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4607182418800017408
	if au == 0 {
		goto ay
	}
	goto u
ap:
	cc = float64(1)
	goto aq
aG:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bw = 0
		goto aL
	}
	cd = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cd)), k)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aM
	}
	ce = Y
aN:
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
aL:
	bx = bw
	goto aH
aM:
	ce = base.F64_add(Y, cd)
	goto aN
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bz = 0
		goto aO
	}
	cf = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cf)), l)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aP
	}
	cg = Z
aQ:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
aO:
	bA = bz
	goto aK
aP:
	cg = base.F64_add(Z, cf)
	goto aQ
as:
	if J == 0 {
		goto f
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = d0
	gx = Fn2487(m, a+976)
	b = m.M
	if gx != 0 {
		goto b
	}
	goto f
aR:
	Fn2501(m, 42, 67560)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn2501(m, 42, 67560)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eK
	Fn2612(m, a+2160, a+512, 87784, 1362824)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aT
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eL
	if aT != 1 {
		goto d
	}
	hF = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_ne(hF, float64(13)) != 0 {
		goto d
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eN
	Fn2612(m, a+2160, a+496, 87936, 1362896)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aU
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eO
	if base.I32_wrap_i64(aU) != 7 {
		goto aT
	}
	hG = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.I32_trunc_sat_f64_u(hG) == 0 {
		goto d
	}
aT:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eQ
	Fn2612(m, a+2160, a+480, 87936, 1362968)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aV
	Fn2612(m, a+2160, a+464, 94056, 1363040)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if g0 != 7 {
		goto d
	}
	hH = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(hH) != 0 {
		goto d
	}
	if D == 0 {
		goto aR
	}
	aX = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aY
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aY
	Fn1139(m, a+2160, a+448, a+432, -1595575382)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aZ
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eT
	if aZ == 1 {
		bS = a + 1968
		goto aU
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eV
	Fn1001(m, a+2144, a+416)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	bS = a + 2144
aU:
	r = *(*float64)(unsafe.Add(b, uint32(bS)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aW:
	O = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	g3 = base.B2i32(O == 1)
	if O == 1 {
		bV = l4
		goto aX
	}
	eW = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eX
	Fn1001(m, a+1888, a+400)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	bV = a + 1888
aX:
	s = *(*float64)(unsafe.Add(b, uint32(bV)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aZ:
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_s(bX | bU)
	a0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = a0
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a0
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e0
	Fn1531(m, a+2160, a+384, 88040, a+368, 1363112, 1)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e2
	Fn2612(m, a+2016, a+352, 87824, 1363184)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a1
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = e3
	switch base.I32_wrap_i64(a1) {
	case 0:
		goto a0
	default:
	case 7:
		goto a1
	}
a2:
	a2 = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = a3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a3
	Fn1139(m, a+2160, a+336, a+320, -1595575382)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a4
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e6
	if a4 == 1 {
		bY = a + 1968
		goto a3
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e8
	Fn1001(m, a+2144, a+304)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bY = a + 2144
a3:
	t = *(*float64)(unsafe.Add(b, uint32(bY)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a5:
	if O == 1 {
		b1 = l4
		goto a6
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fa
	Fn1001(m, a+1888, a+288)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	b1 = a + 1888
a6:
	u = *(*float64)(unsafe.Add(b, uint32(b1)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
a8:
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_s(b3 | b0)
	a5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a5
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a5
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fd
	Fn1531(m, a+2160, a+272, 88040, a+256, 1363256, 1)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ff
a9:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fh
	Fn2612(m, a+2160, a+240, 4488, 1363328)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a6
	fi = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fl
	Fn448(m, a+2160, a+224, a+208, a+192)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fn
	Fn2612(m, a+2160, a+176, 87840, 1363400)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = P
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = a8
	if base.I32_wrap_i64(P) != 7 {
		goto ba
	}
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(hJ) == 0 {
		goto bb
	}
ba:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fp
	Fn2612(m, a+1952, a+160, 87808, 1363472)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fr
bc:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a9
	goto b
O:
	Fn2501(m, 42, 67560)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	hD = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(hD) != 0 {
		goto Q
	}
	bB = 72
	bC = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	bD = int32(*(*uint16)(unsafe.Add(b, uint32(bC<<1)+uint32(_consts[2]))))
	T = bC * 12
	A = *(*int32)(unsafe.Add(b, uint32(T)+uint32(_consts[3])))
	gD = *(*int32)(unsafe.Add(b, uint32(T)+uint32(_consts[4])))
	if uint32(gD) <= uint32(A) {
		goto bd
	}
	*(*int32)(unsafe.Add(b, uint32(T)+uint32(_consts[3]))) = A + bD
	gE = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(gE+int32(uint32(A)>>4)))) = uint8(bB)
	v = A
be:
	B = S + v
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(B)+4)) = v + 16
	bE = 0
	*(*int32)(unsafe.Add(b, uint32(B))) = bE
	aC = 4644706551632756736
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aC
	aD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aC
	Fn2574(m, v, bE, a+928)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(B))) = 1
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = f
	aE = 4644706551632756736
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aE
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aF
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(v)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aG
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ea
	Fn776(m, a+2160, a+912, a+896, a+880, a+864)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aI
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d
	Fn984(m, a+1760, a+848, a+832, a+816, a+800)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ec
	Fn2499(m, a+784)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	gF = Fn2503(m, bD, bB)
	b = m.M
	v = gF
	goto be
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bG = 0
		goto bf
	}
	cj = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cj)), n)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto bg
	}
	ck = aa
bh:
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ck))
bf:
	bH = bG
	goto T
bg:
	ck = base.F64_add(aa, cj)
	goto bh
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bJ = 0
		goto bi
	}
	cl = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cl)), o)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bj
	}
	cm = ab
bk:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
bi:
	bK = bJ
	goto W
bj:
	cm = base.F64_add(ab, cl)
	goto bk
q:
	aP = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aQ
	er = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aQ
	Fn1139(m, a+2160, a+656, a+640, -1595575382)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aR
	et = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = et
	if aR == 1 {
		bM = a + 1968
		goto bl
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ev
	Fn1001(m, a+2144, a+624)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	bM = a + 2144
bl:
	p = *(*float64)(unsafe.Add(b, uint32(bM)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bn:
	if L == 1 {
		bP = l4
		goto bo
	}
	ew = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ex
	Fn1001(m, a+1888, a+608)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	bP = a + 1888
bo:
	q = *(*float64)(unsafe.Add(b, uint32(bP)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bq:
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_s(bR | bO)
	aS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aS
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aS
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eA
	Fn1531(m, a+2160, a+592, 88040, a+576, 1362752, 1)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eC
	goto aa
X:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4607182418800017408
	if aO == 0 {
		goto aS
	}
	goto q
Y:
	cn = float64(1)
	goto Z
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bN = 0
		goto br
	}
	co = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), co)), p)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bs
	}
	cp = ac
bt:
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
br:
	bO = bN
	goto bn
bs:
	cp = base.F64_add(ac, co)
	goto bt
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bQ = 0
		goto bu
	}
	cq = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cq)), q)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bv
	}
	cr = ad
bw:
	bQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
bu:
	bR = bQ
	goto bq
bv:
	cr = base.F64_add(ad, cq)
	goto bw
d:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ft
	Fn2612(m, a+2160, a+144, 87840, 1363544)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hK = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = hK
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bb
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fu
	goto b
aV:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bT = 0
		goto bx
	}
	cs = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cs)), r)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto by
	}
	ct = ae
bz:
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ct))
bx:
	bU = bT
	goto aW
by:
	ct = base.F64_add(ae, cs)
	goto bz
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bW = 0
		goto bA
	}
	cu = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cu)), s)
	if base.F64_lt(af, float64(0)) != 0 {
		goto bB
	}
	cv = af
bC:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
bA:
	bX = bW
	goto aZ
bB:
	cv = base.F64_add(af, cu)
	goto bC
a1:
	hI = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(hI) == 0 {
		goto a9
	}
	goto a2
a0:
	Fn2501(m, 42, 67560)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bZ = 0
		goto bD
	}
	cw = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cw)), t)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto bE
	}
	cx = ag
bF:
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
bD:
	b0 = bZ
	goto a5
bE:
	cx = base.F64_add(ag, cw)
	goto bF
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		b2 = 0
		goto bG
	}
	cy = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cy)), u)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto bH
	}
	cz = ah
bI:
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
bG:
	b3 = b2
	goto a8
bH:
	cz = base.F64_add(ah, cy)
	goto bI
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 0
	goto bc
L:
	Fn2501(m, 42, 67560)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	hL = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(hL) != 0 {
		goto N
	}
	cA = *(*float64)(unsafe.Add(b, uint32(l2)))
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	b4 = base.I32_wrap_i64(bc)
	U = a + 2128
bJ:
	bd = *(*int64)(unsafe.Add(b, uint32(U)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bd
	fv = *(*int64)(unsafe.Add(b, uint32(U)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fv
	if base.I32_wrap_i64(bd) != 7 {
		goto bK
	}
	hM = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(hM) == 0 {
		goto g
	}
bK:
	cB = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	be = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if be != 1 {
		goto bL
	}
	if bc != 1 {
		goto e
	}
	if base.F64_ne(cB, cA) != 0 {
		goto e
	}
v:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 0
	goto g
bM:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fH
	Fn2612(m, a+2160, a+80, 4488, 1363760)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fJ
	ho = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if ho == 0 {
		goto bN
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fN
	Fn1531(m, a+2160, a+64, 4488, a+48, 1363832, 1)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fR
	goto g
e:
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fB
	Fn2612(m, a+2160, a+96, 87808, 1363688)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Q
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bf
	if base.I32_wrap_i64(Q) != 7 {
		goto w
	}
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	if base.I32_trunc_sat_f64_u(hN) != 0 {
		goto w
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fD
	Fn2612(m, a+2160, a+32, 4488, 1363904)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fF
	U = a + 2112
	goto bJ
bL:
	b5 = base.I32_wrap_i64(be)
	if b5&-129 != 67 {
		goto bO
	}
	if b4&-129 == 67 {
		goto bP
	}
bO:
	if b5 != b4 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cB) == base.I32_trunc_sat_f64_u(cA) {
		goto v
	}
	goto e
bP:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fz
	hk = Fn2594(m, a+128, a+112)
	b = m.M
	if hk == 0 {
		goto e
	}
	goto v
w:
	goto bM
bN:
	Fn2501(m, 42, 67560)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d3, b, bE, bF, d4, au, av, aw, y, d5, z, d6, d7, e, bG, ax int32
	var d8, d9, ea, bH, eb, ec, ed, bI, ac, bJ, ee, ef, ay, az, aA, eg int32
	var c, ad, bK, eh, ae, bL, ei, O, A, ej, h, bM, bN, ek, af, P int32
	var B, el, i, bO, bP, em, ag, Q, C, en, j, bQ, bR, eo, ah, R int32
	var D, ep, k, bS, bT, eq, ai, S, E, er, l, bU, bV, es, aj, et int32
	var aB, aC, aD, eu, aE, aF, aG, ev, aH, aI, aJ, ew, aK, aL, aM, ex int32
	var aN, aO, aP, F, ey, ez, f, bW, aQ, eA, eB, eC, bX, eD, eE, T int32
	var G, eF, n, bY, bZ, eG, ak, U, H, eH, o, b0, b1, eI, al, V int32
	var I, eJ, p, b2, b3, eK, am, W, J, eL, q, b4, b5, eM, an, X int32
	var K, eN, r, b6, b7, eO, ao, Y, L, eP, s, b8, b9, eQ, ap, eR int32
	var eS, eT, ca, cb, eU, eV, cc, aR, aS, Z, cd, eW, eX, ce, eY, cf int32
	var eZ, cg, ch, ci, e0, e1, e2, e3, e4, e5, e6, aT, aU, aV, e7, e8 int32
	var e9, aW, aX, aY, fa, fb, fc, aZ, a0, a1, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, cj, fn, a2, fo, fp, a3, fq, fr, fs, a4, a5, a6 int32
	var ft, fu, aa, N, fv, t, ck, cl, fw, aq, fx, fy, fz, fA, fB, fC int32
	var fD, ab, fE, a7, a8, a9, fF, fG, fH, fI, fJ, ba, bb, bc, bd, fK int32
	var fL, fM, be, bf, bg, fN, bh, bi, bj, fO, bk, bl, bm, fP, fQ, fR int32
	var fS, fT, bn, bo, bp, fU, cm, cn, bq, co, cp, fV, br, fW int32
	var d, bs, cq, cr, fX, fY, fZ, f0, f1, f2, cs, w, ct, cu, f3, f4 int64
	var f5, f6, f7, f8, f9, bt, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, gl, cv, gm, gn, gp, gq, cw, gr, gs, gt, gu, cx, gv, gw, gx int64
	var cy, gy, gz, gA, gB, gC, cz, gD, gE, gF, cA, gG, gH, gI, gJ, gK int64
	var cB, gL, gM, gN, cC, gO, gP, gQ, gR, gS, cD, gT, gU, gV, cE, gW int64
	var gX, gY, gZ, g0, cF, g1, g2, g3, cG, g4, g5, g6, g7, g8, cH, cI int64
	var g9, ha, hb, hc, cJ, cK, hd, he, hf, hg, cL, cM, hh, hi, hj, hk int64
	var cN, cO, hl, hm, hn, ho, cP, cQ, hp, hq, hr, hs, ht, hu, cR, x int64
	var cS, cT, hv, hw, hx, hy, hz, hA, hB, cU, cV, hC, hD, cW, hE, hF int64
	var hG, hH, hI, cX, hJ, hK, hL, cY, hM, hN, hO, hP, hQ, cZ, hR, hS int64
	var hT, c0, hU, hV, hW, hX, hY, c1, hZ, h0, h1, c2, h2, h3, h4, h5 int64
	var h6, c3, h7, h8, h9, c4, ia, ib, ic, id, ie, c5, ig, ih, ii, c6 int64
	var ij, ik, il, im, in, io, ip, c7, c8, iq, ir, c9, da, ar, is, it int64
	var iu, iv, iw, ix, db, u, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var dc, dd, iI, iJ, iK, iL, iM, iN, bu, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, bv, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, as, de, jc, jd, je, jf, bw, jg, jh, ji, jj, jk, jl, jm int64
	var bx, jn, jo, jp, jq, jr, js, jt, df, dg, ju, jv, jw, jx, dh, di int64
	var jy, jz, dj, dk, jA, jB, jC, jD, dl, dm, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, at, dn, jS, jT, do, dp, jU, jV int64
	var dq, jW, jX, jY, jZ, j0, j1, j2, dr, v, j3, j4, j5, j6, ds, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, dt, du, kl int64
	var km, kn, ko, dv, dw, kp, kq, kr, ks, dx, dy, kt, ku, kv, kw, kx int64
	var ky, kz, kA, kB, kC, dz, dA, kD, kE, kF, kG, dB, dC, kH, kI, kJ int64
	var kK, kL, kM, by, kN, kO, kP, kQ, kR, kS, kT, bz, kU, kV, kW, kX int64
	var kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, dD, dE, bA, bB, lc, bC, dF, bD, dG, g, ld, le float64
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu float64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, dH, dI float64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY float64
	var lZ, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, dJ float64
	var mk, ml, dK, dL, mm, dM, dN, dO, dP, dQ, dR, dS, dT, mn, mo, mp float64
	var dU, dV, mq, mr, ms, mt, dW, dX, dY, mu, mv, mw, mx, my, mz, dZ float64
	var d0, d1, d2, mA float64
	_, _, _, _, _, _, _ = d5, eT, eV, eW, e7, fF, fH
	d3 = m.G0
	b = d3 - 2784
	m.G0 = b
	bE = -1
	bF = 0
ar:
	if bE == 1 {
		ci = bF
		goto I
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bs == d {
		goto as
	}
	if bs != 7 {
		goto J
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(k8) != 0 {
		goto J
	}
as:
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d4 == 0 {
		goto at
	}
	cq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cq
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fY
	au = b + 200
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av < 6 {
		goto K
	}
	if av&2147483519 == 67 {
		goto K
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av != 7)|base.B2i32(base.I32_trunc_sat_f64_u(k9) != 0) != 0 {
		aw = au
		goto au
	}
K:
	aw = b + 184
au:
	fZ = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f0
a:
	m.G0 = b + 2784
	return
av:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k7
	goto a
b:
	fU = int32(m.ExcTag)
	k5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fU == 0 {
		goto aw
	}
	m.ExcPending = 1
ax:
	return
L:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fT == 0 {
		goto av
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k2
	bn = b + 232
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if bo < 6 {
		goto M
	}
	if bo&2147483519 == 67 {
		goto M
	}
	mA = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(bo != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mA) != 0) != 0 {
		bp = bn
		goto ay
	}
M:
	bp = b + 216
ay:
	k3 = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k4
	goto a
c:
	kL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kM
	Fn2612(m, b+2672, b+296, 91200, 1444040)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = by
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kN
	if 1 < uint64(by+-1) {
		goto az
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) != 1 {
		goto i
	}
N:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bz
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kU
	if 1 < uint64(bz+-1) {
		goto aA
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) != 1 {
		goto j
	}
O:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kY
	goto L
k:
	fO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fO == 0 {
		goto aB
	}
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dB
	dC = 4679482455151869952
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dC
	kH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kI
	bk = b + 1784
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if bl < 6 {
		goto P
	}
	if bl&2147483519 == 67 {
		goto P
	}
	mz = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.B2i32(bl != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mz) != 0) != 0 {
		bm = bk
		goto aC
	}
P:
	bm = b + 1768
aC:
	kJ = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kK
	goto a
l:
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fN == 0 {
		goto aD
	}
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dz
	dA = 4679483554663497728
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dA
	kD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kE
	bh = b + 1720
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if bi < 6 {
		goto Q
	}
	if bi&2147483519 == 67 {
		goto Q
	}
	my = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.B2i32(bi != 7)|base.B2i32(base.I32_trunc_sat_f64_u(my) != 0) != 0 {
		bj = bh
		goto aE
	}
Q:
	bj = b + 1704
aE:
	kF = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kG
	goto a
R:
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dx
	dy = 4682372521465479168
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dy
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	Fn1168(m, b+2640, b+1048, b+1032)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fM == 0 {
		goto aF
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ky
	be = b + 1016
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if bf < 6 {
		goto S
	}
	if bf&2147483519 == 67 {
		goto S
	}
	mx = *(*float64)(unsafe.Add(a, uint32(be)))
	if base.B2i32(bf != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mx) != 0) != 0 {
		bg = be
		goto aG
	}
S:
	bg = b + 1000
aG:
	kz = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kA
	goto a
d:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ks
	goto R
T:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if bd < 6 {
		goto d
	}
	mw = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.B2i32(bd == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mw) == 0) != 0 {
		goto d
	}
	if bd|128 == 195 {
		goto d
	}
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dv
	dw = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dw
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dv
	Fn1127(m, b+2656, b+1080, b+1064)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto b
	}
	goto R
m:
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fJ == 0 {
		goto aH
	}
	dt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dt
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = du
	kl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = km
	ba = b + 168
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb < 6 {
		goto U
	}
	if bb&2147483519 == 67 {
		goto U
	}
	mv = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.B2i32(bb != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mv) != 0) != 0 {
		bc = ba
		goto aI
	}
U:
	bc = b + 152
aI:
	kn = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto a
aJ:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = fI + -1
	goto m
aK:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kk
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = fG + -1
	goto a
aL:
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jR
	Fn2612(m, b+2032, b+632, 91200, 1444760)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = at
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = at
	if 1 < uint64(at+-1) {
		goto aM
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) != 1 {
		goto n
	}
V:
	do = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = do
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dp
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jV
	aa = b + 600
	N = b + 584
	fv = m.G0
	t = fv - 32
	m.G0 = t
	dq = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if dq != 1 {
		goto aN
	}
	jW = *(*int64)(unsafe.Add(a, uint32(N)+8))
	mq = *(*float64)(unsafe.Add(a, uint32(aa)))
	mr = *(*float64)(unsafe.Add(a, uint32(N)))
	aq = base.B2i32(jW == 1) & base.F64_eq(mq, mr)
o:
	m.G0 = t + 32
	if aq != 0 {
		goto aO
	}
	ab = b + 2688
p:
	j9 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ka
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fE == 0 {
		goto aP
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ke
	a7 = b + 472
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if a8 < 6 {
		goto W
	}
	if a8&2147483519 == 67 {
		goto W
	}
	mu = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(a8 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mu) != 0) != 0 {
		a9 = a7
		goto aQ
	}
W:
	a9 = b + 456
aQ:
	kf = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	goto a
aR:
	i6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i7
	Fn2612(m, b+2704, b+952, 69848, 1444472)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jb
	Fn2612(m, b+2112, b+936, 91200, 1444544)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = as
	de = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = de
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l5))) = de
	if 1 < uint64(as+-1) {
		goto aS
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto q
	}
X:
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fs == 0 {
		goto aT
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jL
	a4 = b + 696
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 < 6 {
		goto Y
	}
	if a5&2147483519 == 67 {
		goto Y
	}
	mp = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(a5 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mp) != 0) != 0 {
		a6 = a4
		goto aU
	}
Y:
	a6 = b + 680
aU:
	jM = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jN
	goto a
aV:
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i0
	Fn2612(m, b+2704, b+1128, 69688, 1444328)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i2
	Fn2612(m, b+2688, b+1112, 91200, 1444400)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bv
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i3
	if 1 < uint64(bv+-1) {
		goto aW
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	dN = float64(0)
	if base.F64_gt(dM, dN)|base.F64_lt(dM, dN) != 1 {
		goto r
	}
	goto T
aX:
	iM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iN
	Fn2612(m, b+2704, b+1224, 91200, 1444256)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bu
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iO
	if 1 < uint64(bu+-1) {
		goto aY
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) != 1 {
		goto s
	}
Z:
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fc == 0 {
		goto aZ
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iU
	aZ = b + 1192
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0 < 6 {
		goto aa
	}
	if a0&2147483519 == 67 {
		goto aa
	}
	mm = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.B2i32(a0 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mm) != 0) != 0 {
		a1 = aZ
		goto a0
	}
aa:
	a1 = b + 1176
a0:
	iV = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iW
	goto a
a1:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e9 == 0 {
		goto a2
	}
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dc
	dd = 4682370322442223616
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dd
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iJ
	aW = b + 1288
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if aX < 6 {
		goto ab
	}
	if aX&2147483519 == 67 {
		goto ab
	}
	ml = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.B2i32(aX != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ml) != 0) != 0 {
		aY = aW
		goto a3
	}
ab:
	aY = b + 1272
a3:
	iK = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iL
	goto a
I:
	if ci != 0 {
		goto aJ
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ar
	is = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ix
	Fn1682(m, b+2688, b+136, b+120, b+104)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if e1 == 6 {
		goto a4
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[32]))
	e3 = Fn2579(m, e2+147, l2)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto b
	}
	dJ = base.F64_convert_i32_u(e3)
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = dJ
	db = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = db
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = db
a4:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = u
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iB
	Fn566(m, b+2672, b+88, l2, b+72, b+56, b+40)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e6 == 0 {
		goto aK
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iF
	aT = b + 24
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU < 6 {
		goto ac
	}
	if aU&2147483519 == 67 {
		goto ac
	}
	mk = *(*float64)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(aU != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mk) != 0) != 0 {
		aV = aT
		goto a5
	}
ac:
	aV = b + 8
a5:
	iG = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iH
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = e8 + -1
	goto a
J:
	y = base.I32_wrap_i64(bs)
	d5 = base.B2i32(y != 33)
	if y != 33 {
		goto a6
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f2
	z = b + 2512
	d6 = 0
	d7 = m.G0
	e = d7 - 48
	m.G0 = e
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	la = *(*float64)(unsafe.Add(a, uint32(b+1848)))
	ax = bG + base.I32_trunc_sat_f64_u(la)
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if d8 == d6 {
		goto a7
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if d9 != 0 {
		goto a8
	}
a7:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cs
e:
	cu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cu
	f3 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f3
	bH = base.I32_wrap_i64(cu)
	if bH == 33 {
		goto a9
	}
	if bH != 6 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665034322607079424
ad:
	m.G0 = e + 48
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f7
	eb = Fn2593(m, b+1832, 7560, 8)
	a = m.M
	dE = base.F64_convert_i32_s(eb)
bb:
	if base.F64_eq(dE, float64(0)) != 0 {
		goto bc
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f9
	Fn2612(m, b+2496, b+344, 68240, 1443968)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = ed + l2
	bB = *(*float64)(unsafe.Add(a, uint32(bI)+120))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+128)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = bB
	if bt != 1 {
		goto bd
	}
	if ac != 1 {
		goto c
	}
	if base.F64_ne(bA, bB) != 0 {
		goto c
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto L
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
a6:
	if y == 6 {
		goto be
	}
	dD = float64(0)
bf:
	dE = dD
	goto bb
a8:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bG+ea)))
	if w == 0 {
		ct = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ct
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ct
		goto e
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
		goto e
	}
	if w&4398046511104 != 0 {
		Fn2482(m, e+32, w)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto e
ba:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665051914793123840
	goto ad
a9:
	f4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f5
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	lb = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lb))
	goto ad
be:
	dD = float64(1)
	goto bf
bc:
	if y&-129 != 67 {
		goto bg
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ef == 0 {
		goto bh
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gh
	ay = b + 376
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto af
	}
	if az&2147483519 == 67 {
		goto af
	}
	lc = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lc) != 0) != 0 {
		aA = ay
		goto bi
	}
af:
	aA = b + 360
bi:
	gi = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto a
bd:
	bJ = base.I32_wrap_i64(bt)
	if bJ&-129 != 67 {
		goto bj
	}
	if ac&127 == 67 {
		goto bk
	}
bj:
	if bJ != ac {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bA) == base.I32_trunc_sat_f64_u(bB) {
		goto ae
	}
	goto c
bk:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gd
	ee = Fn2594(m, b+328, b+312)
	a = m.M
	if ee == 0 {
		goto c
	}
	goto ae
bg:
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	c = eg + l2
	bC = *(*float64)(unsafe.Add(a, uint32(c)+136))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = base.I64_extend_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = bC
	dF = *(*float64)(unsafe.Add(a, uint32(l5)))
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cv != 1 {
		goto bl
	}
	if ad != 1 {
		goto f
	}
	if base.F64_eq(dF, bC) != 0 {
		goto k
	}
f:
	bD = *(*float64)(unsafe.Add(a, uint32(c)+152))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = base.I64_extend_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = bD
	dG = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cw != 1 {
		goto bm
	}
	if ae != 1 {
		goto g
	}
	if base.F64_eq(dG, bD) != 0 {
		goto l
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	g = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cx
	ld = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = ld
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cx
	O = b + 1688
	A = b + 1672
	ej = m.G0
	h = ej - 32
	m.G0 = h
	cy = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if cy != 1 {
		goto bn
	}
	gy = *(*int64)(unsafe.Add(a, uint32(A)+8))
	le = *(*float64)(unsafe.Add(a, uint32(O)))
	lf = *(*float64)(unsafe.Add(a, uint32(A)))
	af = base.B2i32(gy == 1) & base.F64_eq(le, lf)
t:
	m.G0 = h + 32
	if af != 0 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cz
	li = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = li
	gD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cz
	P = b + 1624
	B = b + 1608
	el = m.G0
	i = el - 32
	m.G0 = i
	cA = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if cA != 1 {
		goto bp
	}
	gG = *(*int64)(unsafe.Add(a, uint32(B)+8))
	lj = *(*float64)(unsafe.Add(a, uint32(P)))
	lk = *(*float64)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(gG == 1) & base.F64_eq(lj, lk)
u:
	m.G0 = i + 32
	if ag != 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cB
	ln = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = ln
	gL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cB
	Q = b + 1560
	C = b + 1544
	en = m.G0
	j = en - 32
	m.G0 = j
	cC = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if cC != 1 {
		goto br
	}
	gO = *(*int64)(unsafe.Add(a, uint32(C)+8))
	lo = *(*float64)(unsafe.Add(a, uint32(Q)))
	lp = *(*float64)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(gO == 1) & base.F64_eq(lo, lp)
v:
	m.G0 = j + 32
	if ah != 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cD
	ls = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ls
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cD
	R = b + 1496
	D = b + 1480
	ep = m.G0
	k = ep - 32
	m.G0 = k
	cE = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if cE != 1 {
		goto bt
	}
	gW = *(*int64)(unsafe.Add(a, uint32(D)+8))
	lt = *(*float64)(unsafe.Add(a, uint32(R)))
	lu = *(*float64)(unsafe.Add(a, uint32(D)))
	ai = base.B2i32(gW == 1) & base.F64_eq(lt, lu)
w:
	m.G0 = k + 32
	if ai != 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cF
	lx = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lx
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cF
	S = b + 1432
	E = b + 1416
	er = m.G0
	l = er - 32
	m.G0 = l
	cG = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if cG != 1 {
		goto bv
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	ly = *(*float64)(unsafe.Add(a, uint32(S)))
	lz = *(*float64)(unsafe.Add(a, uint32(E)))
	aj = base.B2i32(g4 == 1) & base.F64_eq(ly, lz)
x:
	m.G0 = l + 32
	if aj == 0 {
		goto bw
	}
	et = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if et == 0 {
		goto bx
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cH
	cI = 4679488502465822720
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cI
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ha
	aB = b + 1400
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC < 6 {
		goto ag
	}
	if aC&2147483519 == 67 {
		goto ag
	}
	lC = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(aC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lC) != 0) != 0 {
		aD = aB
		goto by
	}
ag:
	aD = b + 1384
by:
	hb = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto a
bh:
	gk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gl
	goto a
bl:
	bK = base.I32_wrap_i64(cv)
	if bK&-129 != 67 {
		goto bz
	}
	if ad&127 == 67 {
		goto bA
	}
bz:
	if bK != ad {
		goto f
	}
	if base.I32_trunc_sat_f64_u(dF) != base.I32_trunc_sat_f64_u(bC) {
		goto f
	}
	goto k
bA:
	gm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gq
	eh = Fn2594(m, b+1816, b+1800)
	a = m.M
	if eh != 0 {
		goto k
	}
	goto f
bm:
	bL = base.I32_wrap_i64(cw)
	if bL&-129 != 67 {
		goto bB
	}
	if ae&127 == 67 {
		goto bC
	}
bB:
	if bL != ae {
		goto g
	}
	if base.I32_trunc_sat_f64_u(dG) != base.I32_trunc_sat_f64_u(bD) {
		goto g
	}
	goto l
bC:
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gu
	ei = Fn2594(m, b+1752, b+1736)
	a = m.M
	if ei != 0 {
		goto l
	}
	goto g
bn:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = base.I32_wrap_i64(cy)
	if bN&-129 != 67 {
		goto bD
	}
	if bM&-129 == 67 {
		gz = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = gz
		gA = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = gA
		gB = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(h))) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = gC
		ek = Fn2594(m, h+16, h)
		a = m.M
		af = ek
		goto t
	}
bD:
	if bN != bM {
		af = 0
		goto t
	}
	lg = *(*float64)(unsafe.Add(a, uint32(O)))
	lh = *(*float64)(unsafe.Add(a, uint32(A)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(lg) == base.I32_trunc_sat_f64_u(lh))
	goto t
bw:
	if y != 33 {
		goto bE
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hu
	F = b + 2288
	ey = 0
	ez = m.G0
	f = ez - 48
	m.G0 = f
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	lH = *(*float64)(unsafe.Add(a, uint32(b+1368)))
	aQ = bW + base.I32_trunc_sat_f64_u(lH)
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eA == ey {
		goto bF
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if eB != 0 {
		goto bG
	}
bF:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cR
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cR
h:
	cT = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cT
	hv = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hv
	bX = base.I32_wrap_i64(cT)
	if bX == 33 {
		goto bH
	}
	if bX != 6 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665034322607079424
ah:
	m.G0 = f + 48
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hz
	eD = Fn2593(m, b+1352, 7576, 6)
	a = m.M
	dI = base.F64_convert_i32_s(eD)
bJ:
	if base.F64_eq(dI, float64(0)) != 0 {
		goto m
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hB
	Fn2612(m, b+2272, b+1336, 68240, 1444184)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cU
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = lJ
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cV
	lK = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cU
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cV
	T = b + 1320
	G = b + 1304
	eF = m.G0
	n = eF - 32
	m.G0 = n
	cW = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if cW != 1 {
		goto bK
	}
	hE = *(*int64)(unsafe.Add(a, uint32(G)+8))
	lL = *(*float64)(unsafe.Add(a, uint32(T)))
	lM = *(*float64)(unsafe.Add(a, uint32(G)))
	ak = base.B2i32(hE == 1) & base.F64_eq(lL, lM)
y:
	m.G0 = n + 32
	if ak != 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cX
	lP = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = lP
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cX
	U = b + 1256
	H = b + 1240
	eH = m.G0
	o = eH - 32
	m.G0 = o
	cY = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if cY != 1 {
		goto bL
	}
	hM = *(*int64)(unsafe.Add(a, uint32(H)+8))
	lQ = *(*float64)(unsafe.Add(a, uint32(U)))
	lR = *(*float64)(unsafe.Add(a, uint32(H)))
	al = base.B2i32(hM == 1) & base.F64_eq(lQ, lR)
z:
	m.G0 = o + 32
	if al != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cZ
	lU = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lU
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cZ
	V = b + 1160
	I = b + 1144
	eJ = m.G0
	p = eJ - 32
	m.G0 = p
	c0 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if c0 != 1 {
		goto bM
	}
	hU = *(*int64)(unsafe.Add(a, uint32(I)+8))
	lV = *(*float64)(unsafe.Add(a, uint32(V)))
	lW = *(*float64)(unsafe.Add(a, uint32(I)))
	am = base.B2i32(hU == 1) & base.F64_eq(lV, lW)
A:
	m.G0 = p + 32
	if am != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c1
	lZ = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = lZ
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	W = b + 984
	J = b + 968
	eL = m.G0
	q = eL - 32
	m.G0 = q
	c2 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if c2 != 1 {
		goto bN
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	l6 = *(*float64)(unsafe.Add(a, uint32(W)))
	l7 = *(*float64)(unsafe.Add(a, uint32(J)))
	an = base.B2i32(h2 == 1) & base.F64_eq(l6, l7)
B:
	m.G0 = q + 32
	if an != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c3
	ma = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ma
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c3
	X = b + 664
	K = b + 648
	eN = m.G0
	r = eN - 32
	m.G0 = r
	c4 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if c4 != 1 {
		goto bO
	}
	ia = *(*int64)(unsafe.Add(a, uint32(K)+8))
	mb = *(*float64)(unsafe.Add(a, uint32(X)))
	mc = *(*float64)(unsafe.Add(a, uint32(K)))
	ao = base.B2i32(ia == 1) & base.F64_eq(mb, mc)
C:
	m.G0 = r + 32
	if ao != 0 {
		goto aL
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c5
	mf = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = mf
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c5
	Y = b + 440
	L = b + 424
	eP = m.G0
	s = eP - 32
	m.G0 = s
	c6 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if c6 != 1 {
		goto bP
	}
	ij = *(*int64)(unsafe.Add(a, uint32(L)+8))
	mg = *(*float64)(unsafe.Add(a, uint32(Y)))
	mh = *(*float64)(unsafe.Add(a, uint32(L)))
	ap = base.B2i32(ij == 1) & base.F64_eq(mg, mh)
D:
	m.G0 = s + 32
	if ap == 0 {
		goto m
	}
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ip
	Fn2612(m, b+1968, b+408, 68272, 1444904)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c7
	iq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ir
	Fn2612(m, b+1952, b+392, 68256, 1444976)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = da
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(l5))) = da
	eT = 0
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	cb = ca + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = cb
	eU = *(*int32)(unsafe.Add(a, _consts[33]))
	if ca < eU {
		cf = cb
		goto ai
	}
	eV = 0
	cc = *(*int32)(unsafe.Add(a, _consts[31]))
	aR = *(*int32)(unsafe.Add(a, _consts[33]))
	if cc <= aR {
		cd = aR
		goto bQ
	}
	aS = aR
bR:
	if aS != 0 {
		goto bS
	}
	Z = 8
bT:
	if Z < cc {
		aS = Z
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = Z
	cd = Z
bQ:
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[34]))
	ce = Fn906(m, eX, cd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = ce
	if ce != 0 {
		goto bU
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679488502465822720
	goto a
bu:
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ex == 0 {
		goto bV
	}
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cP
	cQ = 4679479156616986624
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cQ
	hp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hq
	aN = b + 1464
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO < 6 {
		goto aj
	}
	if aO&2147483519 == 67 {
		goto aj
	}
	lG = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(aO != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lG) != 0) != 0 {
		aP = aN
		goto bW
	}
aj:
	aP = b + 1448
bW:
	hr = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	goto a
bs:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ew == 0 {
		goto bX
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cN
	cO = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cO
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hm
	aK = b + 1528
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if aL < 6 {
		goto ak
	}
	if aL&2147483519 == 67 {
		goto ak
	}
	lF = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(aL != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lF) != 0) != 0 {
		aM = aK
		goto bY
	}
ak:
	aM = b + 1512
bY:
	hn = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ho
	goto a
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ev == 0 {
		goto bZ
	}
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cL
	cM = 4679487402954194944
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cM
	hh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hi
	aH = b + 1592
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI < 6 {
		goto al
	}
	if aI&2147483519 == 67 {
		goto al
	}
	lE = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(aI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lE) != 0) != 0 {
		aJ = aH
		goto b0
	}
al:
	aJ = b + 1576
b0:
	hj = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hk
	goto a
bo:
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eu == 0 {
		goto b1
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cJ
	cK = 4679486303442567168
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cK
	hd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = he
	aE = b + 1656
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF < 6 {
		goto am
	}
	if aF&2147483519 == 67 {
		goto am
	}
	lD = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.B2i32(aF != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lD) != 0) != 0 {
		aG = aE
		goto b2
	}
am:
	aG = b + 1640
b2:
	hf = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hg
	goto a
bp:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bP = base.I32_wrap_i64(cA)
	if bP&-129 != 67 {
		goto b3
	}
	if bO&-129 == 67 {
		gH = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(i))) = gJ
		gK = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = gK
		em = Fn2594(m, i+16, i)
		a = m.M
		ag = em
		goto u
	}
b3:
	if bP != bO {
		ag = 0
		goto u
	}
	ll = *(*float64)(unsafe.Add(a, uint32(P)))
	lm = *(*float64)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(ll) == base.I32_trunc_sat_f64_u(lm))
	goto u
br:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = base.I32_wrap_i64(cC)
	if bR&-129 != 67 {
		goto b4
	}
	if bQ&-129 == 67 {
		gP = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = gQ
		gR = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(j))) = gR
		gS = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = gS
		eo = Fn2594(m, j+16, j)
		a = m.M
		ah = eo
		goto v
	}
b4:
	if bR != bQ {
		ah = 0
		goto v
	}
	lq = *(*float64)(unsafe.Add(a, uint32(Q)))
	lr = *(*float64)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(lq) == base.I32_trunc_sat_f64_u(lr))
	goto v
bt:
	bS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bT = base.I32_wrap_i64(cE)
	if bT&-129 != 67 {
		goto b5
	}
	if bS&-129 == 67 {
		gX = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = gX
		gY = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = gY
		gZ = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k))) = gZ
		g0 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = g0
		eq = Fn2594(m, k+16, k)
		a = m.M
		ai = eq
		goto w
	}
b5:
	if bT != bS {
		ai = 0
		goto w
	}
	lv = *(*float64)(unsafe.Add(a, uint32(R)))
	lw = *(*float64)(unsafe.Add(a, uint32(D)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(lv) == base.I32_trunc_sat_f64_u(lw))
	goto w
bv:
	bU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bV = base.I32_wrap_i64(cG)
	if bV&-129 != 67 {
		goto b6
	}
	if bU&-129 == 67 {
		g5 = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = g5
		g6 = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = g6
		g7 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l))) = g7
		g8 = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = g8
		es = Fn2594(m, l+16, l)
		a = m.M
		aj = es
		goto x
	}
b6:
	if bV != bU {
		aj = 0
		goto x
	}
	lA = *(*float64)(unsafe.Add(a, uint32(S)))
	lB = *(*float64)(unsafe.Add(a, uint32(E)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(lA) == base.I32_trunc_sat_f64_u(lB))
	goto x
b1:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679486303442567168
	goto a
bZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679487402954194944
	goto a
bX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680989885593550848
	goto a
bV:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679479156616986624
	goto a
bE:
	if 2 < uint32(y&-5) {
		goto b7
	}
	dH = float64(0)
b8:
	dI = dH
	goto bJ
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	x = *(*int64)(unsafe.Add(a, uint32(bW+eC)))
	if x == 0 {
		cS = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cS
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cS
		goto h
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
		goto h
	}
	if x&4398046511104 != 0 {
		Fn2482(m, f+32, x)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto h
bI:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665051914793123840
	goto ah
bH:
	hw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hx
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	lI = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lI))
	goto ah
b7:
	dH = float64(1)
	goto b8
bK:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = base.I32_wrap_i64(cW)
	if bZ&-129 != 67 {
		goto b9
	}
	if bY&-129 == 67 {
		hF = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = hF
		hG = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = hG
		hH = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = hH
		hI = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = hI
		eG = Fn2594(m, n+16, n)
		a = m.M
		ak = eG
		goto y
	}
b9:
	if bZ != bY {
		ak = 0
		goto y
	}
	lN = *(*float64)(unsafe.Add(a, uint32(T)))
	lO = *(*float64)(unsafe.Add(a, uint32(G)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(lN) == base.I32_trunc_sat_f64_u(lO))
	goto y
bL:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b1 = base.I32_wrap_i64(cY)
	if b1&-129 != 67 {
		goto ca
	}
	if b0&-129 == 67 {
		hN = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = hN
		hO = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = hO
		hP = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = hQ
		eI = Fn2594(m, o+16, o)
		a = m.M
		al = eI
		goto z
	}
ca:
	if b1 != b0 {
		al = 0
		goto z
	}
	lS = *(*float64)(unsafe.Add(a, uint32(U)))
	lT = *(*float64)(unsafe.Add(a, uint32(H)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(lS) == base.I32_trunc_sat_f64_u(lT))
	goto z
bM:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = base.I32_wrap_i64(c0)
	if b3&-129 != 67 {
		goto cb
	}
	if b2&-129 == 67 {
		hV = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = hV
		hW = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = hW
		hX = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = hX
		hY = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = hY
		eK = Fn2594(m, p+16, p)
		a = m.M
		am = eK
		goto A
	}
cb:
	if b3 != b2 {
		am = 0
		goto A
	}
	lX = *(*float64)(unsafe.Add(a, uint32(V)))
	lY = *(*float64)(unsafe.Add(a, uint32(I)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(lX) == base.I32_trunc_sat_f64_u(lY))
	goto A
bN:
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b5 = base.I32_wrap_i64(c2)
	if b5&-129 != 67 {
		goto cc
	}
	if b4&-129 == 67 {
		h3 = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = h3
		h4 = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = h4
		h5 = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = h5
		h6 = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = h6
		eM = Fn2594(m, q+16, q)
		a = m.M
		an = eM
		goto B
	}
cc:
	if b5 != b4 {
		an = 0
		goto B
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(W)))
	l9 = *(*float64)(unsafe.Add(a, uint32(J)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(l8) == base.I32_trunc_sat_f64_u(l9))
	goto B
bO:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b7 = base.I32_wrap_i64(c4)
	if b7&-129 != 67 {
		goto cd
	}
	if b6&-129 == 67 {
		ib = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = ic
		id = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = id
		ie = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = ie
		eO = Fn2594(m, r+16, r)
		a = m.M
		ao = eO
		goto C
	}
cd:
	if b7 != b6 {
		ao = 0
		goto C
	}
	md = *(*float64)(unsafe.Add(a, uint32(X)))
	me = *(*float64)(unsafe.Add(a, uint32(K)))
	ao = base.B2i32(base.I32_trunc_sat_f64_u(md) == base.I32_trunc_sat_f64_u(me))
	goto C
bP:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b9 = base.I32_wrap_i64(c6)
	if b9&-129 != 67 {
		goto ce
	}
	if b8&-129 == 67 {
		ik = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = ik
		il = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = il
		im = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = im
		in = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = in
		eQ = Fn2594(m, s+16, s)
		a = m.M
		ap = eQ
		goto D
	}
ce:
	if b9 != b8 {
		ap = 0
		goto D
	}
	mi = *(*float64)(unsafe.Add(a, uint32(Y)))
	mj = *(*float64)(unsafe.Add(a, uint32(L)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(mi) == base.I32_trunc_sat_f64_u(mj))
	goto D
ai:
	eZ = *(*int32)(unsafe.Add(a, _consts[34]))
	cg = eZ + cf*164 + -164
	ch = b + 1868
	if ch == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = 0
	goto I
bU:
	eY = *(*int32)(unsafe.Add(a, _consts[31]))
	cf = eY
	goto ai
bS:
	Z = aS << 1
	goto bT
cf:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682370322442223616
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4682371421953851392
	goto Z
aY:
	if bu == 0 {
		goto s
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iQ
	fb = Fn2487(m, b+1208)
	a = m.M
	if fb != 0 {
		goto Z
	}
	goto s
aZ:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iY
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4682371421953851392
	goto d
aW:
	if bv == 0 {
		goto r
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i5
	ff = Fn2487(m, b+1096)
	a = m.M
	if ff != 0 {
		goto T
	}
	goto r
q:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jf
	Fn2612(m, b+2688, b+904, 91200, 1444616)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bw
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jg
	if 1 < uint64(bw+-1) {
		goto cg
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		goto E
	}
an:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bx
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jn
	if 1 < uint64(bx+-1) {
		goto ch
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) != 1 {
		goto F
	}
ao:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jt
	cj = 0
	fn = Fn2593(m, b+840, cj, cj)
	a = m.M
	if fn != 0 {
		goto ci
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if a2 < 6 {
		goto G
	}
	mn = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(a2 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mn) == 0) != 0 {
		goto G
	}
	if a2|128 == 195 {
		goto G
	}
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = df
	dg = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dg
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = df
	Fn1127(m, b+2608, b+824, b+808)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto b
	}
cj:
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dh
	di = 4682373620977106944
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = di
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jz
	Fn1168(m, b+2576, b+792, b+776)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if a3 < 6 {
		goto H
	}
	mo = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.B2i32(a3 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mo) == 0) != 0 {
		goto H
	}
	if a3|128 == 195 {
		goto H
	}
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dj
	dk = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dk
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dj
	Fn1127(m, b+2560, b+760, b+744)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
ck:
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dl
	dm = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dm
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dl
	Fn1168(m, b+2640, b+728, b+712)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
cl:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jH
	goto X
aS:
	if as == 0 {
		goto q
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jd
	fi = Fn2487(m, b+920)
	a = m.M
	if fi != 0 {
		goto X
	}
	goto q
E:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jk
	Fn2612(m, b+2656, b+872, 320, 1444688)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jm
	goto an
cg:
	if bw == 0 {
		goto E
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ji
	fk = Fn2487(m, b+888)
	a = m.M
	if fk != 0 {
		goto an
	}
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto ao
ch:
	if bx == 0 {
		goto F
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jp
	fm = Fn2487(m, b+856)
	a = m.M
	if fm != 0 {
		goto ao
	}
	goto F
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4682374720488734720
	goto cl
G:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jx
	goto cj
H:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jD
	goto ck
aT:
	jO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jP
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto V
aM:
	if at == 0 {
		goto n
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jT
	fu = Fn2487(m, b+616)
	a = m.M
	if fu != 0 {
		goto V
	}
	goto n
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cl = base.I32_wrap_i64(dq)
	if cl&-129 != 67 {
		goto cm
	}
	if ck&-129 == 67 {
		jX = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = jX
		jY = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = jY
		jZ = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = jZ
		j0 = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = j0
		fw = Fn2594(m, t+16, t)
		a = m.M
		aq = fw
		goto o
	}
cm:
	if cl != ck {
		aq = 0
		goto o
	}
	ms = *(*float64)(unsafe.Add(a, uint32(aa)))
	mt = *(*float64)(unsafe.Add(a, uint32(N)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(ms) == base.I32_trunc_sat_f64_u(mt))
	goto o
aO:
	j1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j2
	Fn2612(m, b+2656, b+568, 68448, 1444832)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if fy == 6 {
		goto cn
	}
	fz = *(*int32)(unsafe.Add(a, _consts[32]))
	fA = Fn2579(m, fz+147, l2)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto b
	}
	dW = base.F64_convert_i32_u(fA)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dW
	dr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dr
cn:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j6
	Fn566(m, b+2640, b+552, l2, b+536, b+520, b+504)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto b
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(ds+-1) {
		goto co
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		ab = b + 2640
		goto p
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4682375820000362496
	ab = b + 2640
	goto p
co:
	if ds == 0 {
		goto ap
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j8
	fD = Fn2487(m, b+488)
	a = m.M
	if fD == 0 {
		goto ap
	}
	ab = b + 2640
	goto p
aP:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ki
	goto a
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aF:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kC
	goto a
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679483554663497728
	goto a
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679482455151869952
	goto a
i:
	kQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kR
	Fn2612(m, b+2640, b+264, 320, 1444112)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto b
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kT
	goto N
az:
	if by == 0 {
		goto i
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kP
	fQ = Fn2487(m, b+280)
	a = m.M
	if fQ != 0 {
		goto N
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto O
aA:
	if bz == 0 {
		goto j
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kW
	fS = Fn2487(m, b+248)
	a = m.M
	if fS != 0 {
		goto O
	}
	goto j
aw:
	cm = int32(k5)
	m.G0 = b
	cn = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = b + 1868
	cp = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cp == 0 {
		goto aq
	}
	if co == 0 {
		goto aq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fV == co {
		goto cp
	}
	br = 0
cq:
	if br != 0 {
		goto cr
	}
	Fn20(m, bq, cn)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	bE = br
	bF = cn
	goto ar
aq:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	br = cp
	goto cq
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var H, cj, b, a1, az, aA, aB, ae, Q, R, aC, aD, aE, aF, q, I int32
	var a2, x, W, t, r, s, u, ck, a3, cl, cm, cn, co, J, K, cp int32
	var a4, cq, a5, a6, aG, af, cr, cs, ct, cu, ag, cv, cw, ah, a7, a8 int32
	var a9, S, cx, cy, cz, cA, cB, cC, ba, bb, cD, cE, bc, aH, aI, ac int32
	var bd, cF, cG, be, cH, bf, cI, bg, bh, ai, aJ, aj, ak, al, am, an int32
	var ao, ap, cJ, aK, aL, cK, bi, cL, cM, cN, bj, aM, aN, ad, bk, cO int32
	var cP, bl, cQ, bm, cR, bn, bo, d, bp, aq, ar, f, g, e, k, l int32
	var c, bq, v, w, cS, cT, br, cU, aO, X, cV, cW, h, bs, aP, cX int32
	var cY, cZ, bt, c0, c1, bu, Y, c2, c3, i, bv, aQ, c4, c5, c6, bw int32
	var c7, c8, c9, da, db, dc, dd, de, df, bx, Z, aa, dg, dh, di, by int32
	var dj, bz, bA, aR, as, dk, dl, dm, dn, at, do, dp, au, bB, bC, bD int32
	var T, dq, dr, bE, ds, dt, du, dv, dw, dx, bF, dy, G, aS, aT, y int32
	var z, A, B, C, D, bG, dz, dA, dB, aU, L, N, dC, bH, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, bI, bJ, aV, bK, bL, dN, aW, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var bM, aX, O, dZ, p, d0, d1, d2, d3, P, d4, d5, av, aw, j, n float64
	var d6, bN, bO, d7, d8, d9, aY, ea, eb, bP, bQ, bR, ec, ed, E, F float64
	var ee, bS, ef, bT, bU, eg, eh, ei float64
	var o, bV, ej, ek, bW, bX, el, em, en, eo, ep, eq, er, es, et, bY int64
	var eu, bZ, b0, ev, ew, b1, b2, ex, ey, b3, b4, ez, eA, eB, eC, b5 int64
	var eD, eE, eF, eG, eH, eI, ab, b6, b7, eJ, eK, eL, eM, eN, eO, eP int64
	var ax, eQ, eR, eS, eT, eU, aZ, eV, ay, eW, eX, eY, eZ, e0, e1, b8 int64
	var e2, e3, b9, U, ca, cb, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, cc, V, cd, ce, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, cf, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, cg int64
	var ga, gb, gc, gd, ge, gf, gg, gh, a0, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, ch, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, ci int64
	_, _, _, _, _, _, _ = cC, cE, cF, cK, cN, cO, dy
	H = 0
	bM = float64(0)
	cj = m.G0
	b = cj - 1536
	m.G0 = b
	a1 = -1
	az = H
	aA = H
	aX = bM
	aB = H
	ae = H
	O = bM
	Q = H
	R = H
	aC = H
	aD = H
	aE = H
	aF = H
r:
	switch a1 + -1 {
	case 0:
		ai = az
		aJ = aA
		av = aX
		aj = ae
		aw = O
		ak = Q
		al = R
		am = aC
		an = aD
		ao = aE
		ap = aF
		goto h
	case 1:
		d = az
		bp = aA
		j = aX
		aq = aB
		ar = ae
		n = O
		f = Q
		g = R
		e = aC
		k = aD
		l = aE
		c = aF
		goto i
	default:
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = o
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	I = q + l1
	dZ = *(*float64)(unsafe.Add(a, uint32(I)+664))
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(I)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = dZ
	a2 = 1
	x = aB & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	W = ae & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = R
	t = b + 1424
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	r = I + 672
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	s = I + 664
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	u = b + 1440
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bV
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ej
	Fn2612(m, b+1400, b+864, 72416, 1176848)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = p
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ek
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bW
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	d0 = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = base.I64_extend_i32_u(a3) & 255
	if bW != 1 {
		goto s
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1448))
	if base.F64_eq(d1, float64(0)) != 0 {
		goto e
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 4620693217682128896
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bX
	el = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	if el != bX {
		goto t
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1400))
	if base.F64_lt(d2, float64(8)) == 0 {
		goto e
	}
j:
	if a3&255 != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	Fn2501(m, 42, 67560)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dY == 0 {
		goto w
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gF
x:
	m.G0 = b + 1536
	return
a:
	dM = int32(m.ExcTag)
	gD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dM == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(D))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = E
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(A))) = cg
	ee = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = ee
	if cg != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	bG = 1
	dz = aT & bG
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(dz)
	dA = aS & bG
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(dA)
	Fn2501(m, 42, 67560)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
B:
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = aK + -1
	f8 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f9
	G = ai
	E = av
	aS = aL
	aT = aj
	F = aw
	y = ak
	z = al
	A = am
	B = an
	C = ao
	D = ap
	goto k
i:
	if bp != 0 {
		goto C
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	bq = 1
	v = aq & bq
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	w = ar & bq
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	eQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	Fn1693(m, b+1320, b+496, b+480)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = j
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	d6 = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = d6
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eU
	Fn2612(m, b+1096, b+464, 67856, 1177208)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aZ
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eV
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1400))
	if base.I32_wrap_i64(aZ) == 7 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 4607182418800017408
E:
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = bN
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e1
	Fn1689(m, b+1064, b+448, b+432, b+416, b+400)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
F:
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1328)))
	if b8 != 7 {
		goto G
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1320))
	if base.I32_trunc_sat_f64_u(d7) == 0 {
		goto f
	}
G:
	aO = base.I32_wrap_i64(b8)
	if aO != 33 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e3
	X = b + 1048
	cV = 0
	cW = m.G0
	h = cW - 48
	m.G0 = h
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aP = bs + base.I32_trunc_sat_f64_u(d8)
	cX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cX == cV {
		goto I
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if cY != 0 {
		goto J
	}
I:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = b9
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = b9
c:
	cb = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cb
	e4 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = e4
	bt = base.I32_wrap_i64(cb)
	if bt == 33 {
		goto K
	}
	if bt != 6 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(X))) = 4665034322607079424
l:
	m.G0 = h + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e8
	c0 = Fn2593(m, b+368, 7576, 6)
	a = m.M
	aY = base.F64_convert_i32_s(c0)
M:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = aY
	if base.F64_eq(aY, float64(0)) != 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fa
	Fn2612(m, b+1032, b+352, 31232, 1177280)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fc
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu != 33 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	Y = b + 1016
	c2 = 0
	c3 = m.G0
	i = c3 - 48
	m.G0 = i
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = *(*float64)(unsafe.Add(a, uint32(b+336)))
	aQ = bv + base.I32_trunc_sat_f64_u(ea)
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c4 == c2 {
		goto O
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if c5 != 0 {
		goto P
	}
O:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cc
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cc
d:
	ce = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ce
	ff = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ff
	bw = base.I32_wrap_i64(ce)
	if bw == 33 {
		goto Q
	}
	if bw != 6 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665034322607079424
m:
	m.G0 = i + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fj
	c7 = Fn2593(m, b+320, 7560, 8)
	a = m.M
	bQ = base.F64_convert_i32_s(c7)
S:
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fn
	Fn575(m, b+1304, b+304, b+288)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fr
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	Fn693(m, b+1400, l1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	fs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fu
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fz
	Fn694(m, b+1000, l1, b+272, b+256, b+240, b+224)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
T:
	dd = *(*int32)(unsafe.Add(a, _consts[31]))
	bF = dd + -1
U:
	*(*int32)(unsafe.Add(a, _consts[31])) = bF + -1
	G = d
	E = j
	aS = aq
	aT = ar
	F = n
	y = f
	z = g
	A = e
	B = k
	C = l
	D = c
	goto k
h:
	cJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = base.B2i32(aJ == cJ)
	if aJ != 0 {
		goto B
	}
	cK = 0
	bi = aK + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bi
	cL = *(*int32)(unsafe.Add(a, _consts[33]))
	if aK < cL {
		bm = bi
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = av
	cM = aj & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(cM)
	cN = 0
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	if bj <= aM {
		bk = aM
		goto V
	}
	aN = aM
W:
	if aN != 0 {
		goto X
	}
	ad = 8
Y:
	if ad < bj {
		aN = ad
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ad
	bk = ad
V:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[34]))
	bl = Fn906(m, cP, bk*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = bl
	if bl != 0 {
		goto Z
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 4620693217682128896
	goto j
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	em = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ep
	cl = Fn2606(m, b+848, b+832)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 1 {
		goto j
	}
	goto e
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = et
	Fn1531(m, b+1384, b+816, 72416, b+800, 1176920, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = p
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bY
	d3 = *(*float64)(unsafe.Add(a, uint32(I)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = d3
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(W)
	J = I + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	K = I + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eu
	Fn2612(m, b+1224, b+784, 67848, 1176992)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	a4 = b + 1432
	cq = 2
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[2]))))
	aG = a5 * 12
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	if uint32(cr) <= uint32(af) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3]))) = af + a6
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	ct = 7
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(af)>>4)))) = uint8(ct)
	ag = af
ab:
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_convert_i32_u(ag)
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = cw + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(cq)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cv)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	a7 = ag + 16
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto ac
	}
	a9 = a8
ad:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a9
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ew
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1376)))
	b2 = 7
	S = base.B2i32(b1 == b2)
	P = *(*float64)(unsafe.Add(a, uint32(b)+1368))
	if b1 != b2 {
		goto ae
	}
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto af
	}
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ey
	Fn2612(m, b+1208, b+768, 69320, 1177064)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b3
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eC
	Fn1531(m, b+1192, b+752, 69320, b+736, 1062080, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = p
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b5
	d4 = *(*float64)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = d4
	if b5 != 0 {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	Fn2501(m, 42, 67560)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
aa:
	cu = Fn2503(m, a6, 7)
	a = m.M
	ag = cu
	goto ab
ac:
	a9 = a7
	goto ad
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 0
	goto ag
ah:
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eG
	Fn1531(m, b+1176, b+720, 67848, b+704, 1177136, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = p
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ab
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(I)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b7
	d5 = *(*float64)(unsafe.Add(a, uint32(I)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = d5
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b7
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eK
	eM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP
	Fn2440(m, b+1128, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 0
	ba = *(*int32)(unsafe.Add(a, _consts[31]))
	bb = ba + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bb
	cD = *(*int32)(unsafe.Add(a, _consts[33]))
	if ba < cD {
		bf = bb
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(x)
	cE = 0
	bc = *(*int32)(unsafe.Add(a, _consts[31]))
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	if bc <= aH {
		bd = aH
		goto ai
	}
	aI = aH
aj:
	if aI != 0 {
		goto ak
	}
	ac = 8
al:
	if ac < bc {
		aI = ac
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ac
	bd = ac
ai:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[34]))
	be = Fn906(m, cG, bd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = be
	if be != 0 {
		goto am
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cI = *(*int32)(unsafe.Add(a, _consts[34]))
	bg = cI + bf*164 + -164
	bh = b + 884
	if bh == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	ai = q
	aJ = 0
	av = p
	aj = S
	aw = P
	ak = J
	al = K
	am = t
	an = r
	ao = s
	ap = u
	goto h
am:
	cH = *(*int32)(unsafe.Add(a, _consts[31]))
	bf = cH
	goto o
ak:
	ac = aI << 1
	goto al
an:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cR = *(*int32)(unsafe.Add(a, _consts[34]))
	bn = cR + bm*164 + -164
	bo = b + 884
	if bo == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	d = ai
	bp = 0
	j = av
	aq = aL
	ar = aj
	n = aw
	f = ak
	g = al
	e = am
	k = an
	l = ao
	c = ap
	goto i
Z:
	cQ = *(*int32)(unsafe.Add(a, _consts[31]))
	bm = cQ
	goto n
X:
	ad = aN << 1
	goto Y
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = df + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	fO = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fO
	fP = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fT
	bx = 1
	Z = aq & bx
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(Z)
	aa = ar & bx
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	dg = *(*int32)(unsafe.Add(a, _consts[32]))
	dh = Fn2579(m, dg+454, de)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 6
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fV
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	bR = base.F64_convert_i32_u(dh)
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = bR
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(aa)
	by = b + 1272
	dj = 3
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[2]))))
	aR = bz * 12
	as = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	dk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	if uint32(dk) <= uint32(as) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3]))) = as + bA
	dl = *(*int32)(unsafe.Add(a, _consts[5]))
	dm = 7
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(as)>>4)))) = uint8(dm)
	at = as
aq:
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_convert_i32_u(at)
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	au = dp + at
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(dj)
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(do)
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 65536
	bB = at + 16
	bC = 2147483647
	if uint32(bB) < uint32(bC) {
		goto ar
	}
	bD = bC
as:
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bD
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1272))
	T = d + base.I32_trunc_sat_f64_u(ec)
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = 4679448370291408896
	*(*float64)(unsafe.Add(a, uint32(T)+24)) = bR
	dq = 49926
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(dq)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1384))
	*(*float64)(unsafe.Add(a, uint32(T)+40)) = ed
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*uint8)(unsafe.Add(a, uint32(T)+18)) = uint8(fW)
	dr = 3
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(dr)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if bE != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(Z)
	ds = Fn2581(m, 96184)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = base.F64_convert_i32_u(ds)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(aa)
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	Fn1456(m, b+952, b+592, 1062152, b+576)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(Z)
	Fn693(m, b+1256, l1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(aa)
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f2
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f7
	Fn694(m, b+936, l1, b+560, b+544, b+528, b+512)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[31]))
	bF = dx
	goto U
D:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	br = base.I32_trunc_sat_f64_u(bN)
	if br != 0 {
		goto av
	}
	bO = float64(0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = bO
	if br == 0 {
		goto F
	}
	goto E
av:
	bO = float64(1)
	goto aw
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fF
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	Fn693(m, b+1384, l1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(w)
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fL
	Fn694(m, b+984, l1, b+208, b+192, b+176, b+160)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto T
H:
	aY = base.F64_convert_i32_u(base.B2i32(2 < uint32(aO&-5)) & base.B2i32(aO&-129 != 67))
	goto M
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	U = *(*int64)(unsafe.Add(a, uint32(bs+cZ)))
	if U == 0 {
		ca = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = ca
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = ca
		goto c
	}
	if !(18444492273895866367 < uint64(U)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = U
		goto c
	}
	if U&4398046511104 != 0 {
		Fn2482(m, h+32, U)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(X))) = 4665051914793123840
	goto l
K:
	e5 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = e6
	Fn1283(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 195
	d9 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d9))
	goto l
N:
	if bu == 6 {
		goto ax
	}
	bP = float64(0)
ay:
	bQ = bP
	goto S
P:
	c6 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	V = *(*int64)(unsafe.Add(a, uint32(bv+c6)))
	if V == 0 {
		cd = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = cd
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cd
		goto d
	}
	if !(18444492273895866367 < uint64(V)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = V
		goto d
	}
	if V&4398046511104 != 0 {
		Fn2482(m, i+32, V)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665051914793123840
	goto m
Q:
	fg = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fh
	Fn1283(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	eb = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eb))
	goto m
ax:
	bP = float64(1)
	goto ay
ap:
	dn = Fn2503(m, bA, 7)
	a = m.M
	at = dn
	goto aq
ar:
	bD = bB
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(T)+6)) = uint16(bE)
	goto au
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	aU = 1
	L = aS & aU
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	N = aT & aU
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gd
	Fn1531(m, b+920, b+144, 72416, b+128, 1177352, aU)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gf
	if N != 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 4607182418800017408
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gh
	Fn2612(m, b+904, b+112, 69320, 1062224)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 2
	dE = *(*int32)(unsafe.Add(a, uint32(b)+912))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = base.F64_convert_i32_u(base.B2i32(dE != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ef) != 0))
aB:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a0
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gi
	if 1 < uint64(a0+-1) {
		goto aC
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1384))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto p
	}
g:
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ch
	eg = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = eg
	if ch != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	Fn2501(m, 42, 67560)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 2
	bH = base.I32_trunc_sat_f64_u(F)
	if bH != 0 {
		goto aE
	}
	bS = float64(0)
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = bS
	if bH == 0 {
		goto aB
	}
	goto aA
aE:
	bS = float64(1)
	goto aF
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1376)))
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gn
	Fn2612(m, b+1256, b+80, 69320, 1062296)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if gl != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	Fn2501(m, 42, 67560)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
aC:
	if a0 == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gk
	dF = Fn2487(m, b+96)
	a = m.M
	if dF == 0 {
		goto g
	}
	goto p
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	Fn1531(m, b+1240, b+64, 69320, b+48, 1177424, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gu
	goto g
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn1531(m, b+888, b+32, 67848, b+16, 1177496, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gA
	if L != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1487)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+1486)) = uint8(L)
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b))) = gC
	Fn2499(m, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
y:
	bI = int32(gD)
	m.G0 = b
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = b + 884
	bL = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if bL == 0 {
		goto q
	}
	if bK == 0 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if dN == bK {
		goto aH
	}
	aW = 0
aI:
	if aW != 0 {
		eh = *(*float64)(unsafe.Add(a, uint32(b)+1528))
		dO = *(*int32)(unsafe.Add(a, uint32(b)+1524))
		dP = *(*int32)(unsafe.Add(a, uint32(b)+1520))
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+1516))
		dR = *(*int32)(unsafe.Add(a, uint32(b)+1512))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+1508))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+1504))
		dU = *(*int32)(unsafe.Add(a, uint32(b)+1500))
		ei = *(*float64)(unsafe.Add(a, uint32(b)+1488))
		dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1487)))
		dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1486)))
		a1 = aW
		az = dP
		aA = bJ
		aX = eh
		aB = dW
		ae = dV
		O = ei
		Q = dU
		R = dT
		aC = dS
		aD = dR
		aE = dQ
		aF = dO
		goto r
	}
	Fn20(m, aV, bJ)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aW = bL
	goto aI
w:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	goto x
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aq, E, ba, bb, eq, er, F, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, bc, eD, eE, S, eF, eG, eH, bd, be, p, bf, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, bg, bh, eU, eV, bi, eW int64
	var eX, ar, eY, bj, bk, bl, eZ, e0, bm, bn, e1, e2, bo, e3, e4, bp int64
	var bq, br, e5, e6, e7, e8, e9, fa, fb, fc, bs, bt, bu, fd, fe, ff int64
	var bv, bw, bx, by, fg, fh, bz, bA, bB, fi, fj, fk, bC, bD, bE, bF int64
	var fl, fm, fn, fo, n, fp, bG, fq, fr, fs, ft, bH, bI, fu, fv, bJ int64
	var fw, fx, fy, bK, bL, q, bM, fz, fA, bN, fB, fC, fD, bO, bP, fE int64
	var fF, fG, fH, bQ, bR, bS, bT, fI, fJ, bU, bV, bW, bX, fK, fL, bY int64
	var bZ, b0, b1, fM, fN, fO, fP, b2, fQ, fR, as, fS, fT, fU, fV, fW int64
	var at, fX, fY, fZ, G, b3, f0, f1, T, b4, b5, f2, f3, f4, b6, b7 int64
	var b8, f5, f6, f7, b9, ca, cb, f8, f9, ga, cc, cd, ce, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj, cf, cg, gk, gl, gm, gn, ch, ci, cj, ck int64
	var gp, gq, cl, cm, cn, co, gr, gs, cp, cq, cr, cs, gt, gu, gv, gw int64
	var gx, b, r, gy, ct, gz, e, gA, gB, gC, gD, au, U, gE, V, W int32
	var cu, cv, cw, H, av, cx, cy, aw, ax, cz, cA, cB, gF, ay, gG, az int32
	var cC, cD, cE, cF, cG, v, k, cH, aA, gH, gI, gJ, gK, gL, X, gM int32
	var gN, gO, gP, gQ, gR, aB, cI, aC, gS, gT, gU, gV, gW, f, gX, gY int32
	var cJ, cK, aD, cL, w, Y, aE, cM, cN, cO, cP, aF, cQ, I, aG, cR int32
	var cS, cT, cU, Z, aH, J, cV, cW, cX, aI, aJ, cY, cZ, c0, c1, c2 int32
	var gZ, aK, g0, aL, c3, c4, c5, g1, g2, g3, g4, g5, aM, aa, c6, c7 int32
	var g6, c8, ab, aN, g7, c9, aO, da, db, K, dc, dd, s, de, g, x int32
	var ac, g8, aP, L, df, dg, dh, di, ad, dj, g9, ha, dk, dl, N, aQ int32
	var hb, dm, hc, dn, do, hd, dp, ae, he, aR, aS, af, dq, dr, hf, ag int32
	var aT, ah, hg, ds, O, dt, du, hh, dv, dw, hi, dx, aU, hj, hk, dy int32
	var aV, dz, dA, P, dB, hl, hm, aW, aX, aY, hn, dC, ho, y, hp, dD int32
	var dE, dF, hq, hr, hs, ai, aZ, ht, hu, dG, dH, dI, dJ, dK, dL, aj int32
	var hv, a0, a1, hw, dM, dN, hx, ak, dO, hy, dP, dQ, hz, dR, d, dS int32
	var dT, a2, al, z, hA, hB, hC, hD, a3, hE, a4, dU, dV, dW, dX, A int32
	var hF, hG, hH, dY, hI, hJ, hK, hL, hM, hN, h, hO, dZ, a5, d0, hP int32
	var d1, i, am, hQ, a6, hR, a7, d2, d3, d4, d5, hS, hT, d6, d7, hU int32
	var d8, hV, hW, d9, ea, hX, eb, ec, hY, ed, ee, ef, hZ, h0, h1, eg int32
	var h2, h3, h4, h5, h6, h7 int32
	var h8, an, h9, ao, l, ia, t, ap, B, j, C, eh, ei, ej, ek, el float64
	var ib, Q, ic, em, en, o, id, R, D, u, a8, ie, eo, ig, ep, ih float64
	var ii, a9 float64
	_, _ = gQ, hN
	c = 0
	gx = m.G0
	b = gx - 2032
	m.G0 = b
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
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == c {
		goto p
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(h8)
	if aq != 7 {
		goto M
	}
	if r == 0 {
		goto p
	}
M:
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(E) != 7 {
		ao = an
		F = E
		goto q
	}
	if base.I32_trunc_sat_f64_u(an) == 0 {
		ao = an
		F = E
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = E
	ba = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bb
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eq
	Fn1127(m, b+1984, b+1408, b+1392)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	er = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	ao = h9
	F = er
q:
	ct = base.I32_wrap_i64(F)
	if ct != 5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ao
r:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ex
	e = base.I32_wrap_i64(aq)
	if e != 33 {
		goto O
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	Fn1281(m, l0, b+16, b)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
c:
	m.G0 = b + 2032
	return
l:
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cf
	cg = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cg
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gn
	Fn1142(m, b+2016, b+208, b+192, b+176, 344506837)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ch = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ci
	cj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cj
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gq
	Fn1142(m, b+2016, b+160, b+144, b+128, 1217607948)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	cl = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cm
	cn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cn
	co = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	Fn1142(m, b+2016, b+112, b+96, b+80, -2091850227)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	cp = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cr
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gu
	Fn1142(m, b+2016, b+64, b+48, b+32, 378559351)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gw
	goto c
s:
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gj
	Fn1086(m, b+1904, b+304, b+288)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto l
t:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto u
	}
	a2 = base.I32_trunc_sat_f64_s(u)
P:
	if a2 != 0 {
		goto Q
	}
	if f == -1 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	z = al + base.I32_trunc_sat_f64_u(Q)
	hA = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(hA) <= uint32(f) {
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(hB) <= uint32(f) {
		goto v
	}
	hC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fy = *(*int64)(unsafe.Add(a, uint32(al+hC+f<<3)))
	if fy != 0 {
		goto S
	}
v:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto c
m:
	en = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	de = base.I32_trunc_sat_f64_u(en)
	if de == 0 {
		d = cJ
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = g + de
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if ac != 0 {
		goto T
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fp
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = en
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = g8 * 20
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	df = aP + L
	if base.I32_wrap_i64(n) != 5 {
		goto U
	}
	if aP < 1 {
		goto g
	}
	dg = base.I32_trunc_sat_f64_u(o)
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto V
	}
	di = dh
W:
	ad = L
X:
	dj = g + ad
	g9 = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	if g9 != di {
		goto Y
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dj+18))))
	if ha&255 == 5 {
		y = ad
		goto d
	}
Y:
	dk = ad + 20
	if dk < df {
		ad = dk
		goto X
	}
g:
	d = 0
b:
	u = base.F64_convert_i32_s(d)
	goto t
h:
	dc = (int32(uint32(K)>>15) ^ K) * -2048144777
	dd = (int32(uint32(dc)>>13) ^ dc) * -1028477379
	s = int32(uint32(dd)>>16) ^ dd
	goto m
Z:
	aM = w + aE
	if aE < 4 {
		ab = w
		aN = 374761393
		goto aa
	}
	aa = w
	c6 = 374761393
ab:
	c7 = aa + 4
	g6 = *(*int32)(unsafe.Add(a, uint32(Y+4+aa)))
	c8 = base.I32_rotl(g6*-1028477379+c6, int32(17)) * 668265263
	if aa+8 <= aM {
		aa = c7
		c6 = c8
		goto ab
	}
	ab = c7
	aN = c8
aa:
	if aM == ab {
		aO = aN
		goto ac
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y+ab)+4))
	c9 = -1
	aO = base.I32_rotl(g7&int32(int64(c9<<(uint((aM-ab)<<3)%32))^int64(c9))*-1028477379+aN, int32(17)) * 668265263
ac:
	da = (int32(uint32(aO)>>15) ^ aO) * -2048144777
	db = (int32(uint32(da)>>13) ^ da) * -1028477379
	s = int32(uint32(db)>>16) ^ db
	goto m
p:
	Fn2501(m, 42, 6192)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = ao
	if ct&-129 == 67 {
		es = *(*int64)(unsafe.Add(a, uint32(b)+2024))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = es
		et = *(*int64)(unsafe.Add(a, uint32(b)+2016))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = et
		goto r
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ev
	Fn982(m, b+2000, b+1376)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto r
O:
	if 11 < uint32(e+-80) {
		goto ad
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if eC&4294967167 == 67 {
		goto ae
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bc
af:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = S
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eF
	if base.I32_wrap_i64(S) != 1 {
		goto ag
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = S
	if S == 1 {
		t = l
		goto ah
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eH
	Fn1001(m, b+2016, b+320)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	t = ia
ah:
	if base.F64_gt(t, float64(0)) == 0 {
		goto w
	}
	if base.F64_le(t, float64(2.147483647e+09)) == 0 {
		goto w
	}
	if base.F64_eq(t, base.F64_trunc(t)) != 0 {
		goto ai
	}
w:
	if base.F64_ne(base.F64_sub(t, base.F64_trunc(t)), float64(0)) != 0 {
		goto x
	}
ai:
	ap = float64(0)
	gD = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	U = au + r
	gE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(au+(gE-V)+-4)))
	if W < gD {
		j = ap
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(U)))
	if -1 < cu {
		ax = cu
		goto y
	}
	if 83 <= uint32(e) {
		goto aj
	}
	H = 1
n:
	av = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if -1 < av {
		goto ak
	}
	if W < V {
		j = ap
		goto i
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(W-V), base.F64_convert_i32_u(H)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aw = base.I32_trunc_sat_f64_s(B)
al:
	if aw < 0 {
		j = ap
		goto i
	}
	ax = aw
y:
	j = base.F64_convert_i32_u(ax)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cB = base.I32_trunc_sat_f64_s(j)
am:
	if base.F64_ge(l, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(l, base.F64_convert_i32_s(cB)) != 0 {
		goto an
	}
x:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto c
B:
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aK = Fn2481(m, gZ, 7)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	aL = aB + aK
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aL))) = 281474976841728
	c3 = aK + 16
	c4 = 2147483647
	if uint32(c3) < uint32(c4) {
		goto ao
	}
	c5 = c4
ap:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aK)
	bs = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bs
	bt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bu
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bs
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ff
	Fn1142(m, b+2016, b+1168, b+1152, b+1136, 344506837)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	bv = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bx
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = by
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fh
	Fn1142(m, b+2016, b+1120, b+1104, b+1088, 1217607948)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if br != 1 {
		goto aq
	}
	em = float64(0)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = em
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bz
	bA = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bz
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fk
	Fn1142(m, b+2016, b+1072, b+1056, b+1040, -2091850227)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bC = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bE
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bF
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fm
	Fn1142(m, b+2016, b+1024, b+1008, b+992, 378559351)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto c
e:
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e6
	Fn1129(m, b+2016, b+976)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l1))) = e8
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gY != 7 {
		u = float64(0)
		goto t
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fc
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cK == 5 {
		s = cJ
		goto m
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aD = base.I32_trunc_sat_f64_u(ic)
	cL = 2147483647
	if uint32(aD) < uint32(cL) {
		goto as
	}
	w = cL
at:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(Y+aD)))
	if cK != 67 {
		goto Z
	}
	cM = 1
	cN = aE << (uint(cM) % 32)
	if cM <= cN {
		goto au
	}
	K = 374761393
	goto h
C:
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	if e != 67 {
		goto av
	}
D:
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*int32)(unsafe.Add(a, uint32(aB+r)))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ar
	aC = Fn1083(m, b+1280)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if aC == -1 {
		goto aw
	}
	if aC < cI {
		goto ax
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bj
j:
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1864)))
	if br != 0 {
		goto B
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		goto B
	}
av:
	Q = ej
	f = -1
	goto e
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	ei = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = ei
	ej = ei
	goto C
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	C = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = C
	if e != 72 {
		ej = C
		goto C
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eT
	X = Fn1083(m, b+1360)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if base.I32_wrap_i64(bg) != 195 {
		Q = C
		f = X
		goto e
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eh
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+base.I32_trunc_sat_f64_u(eh))))
	if gO != 6 {
		Q = C
		f = X
		goto e
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bh
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eV
	bi = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bh
	gP = Fn2594(m, b+1344, b+1328)
	a = m.M
	if gP == 0 {
		Q = C
		f = X
		goto e
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eX
	gQ = Fn1503(m, b+1312)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	Q = C
	f = X
	goto e
ae:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eE
	Fn1605(m, b+2016, b+1296)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto af
an:
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ay = Fn2481(m, gF, 7)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	az = au + ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = 281474976841728
	cC = ay + 16
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto ay
	}
	cE = cD
az:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ay)
	cF = e & 255
	switch cF + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto aA
	case 5:
		goto aB
	default:
	}
	if cF == 195 {
		goto s
	}
aA:
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eR
	Fn1121(m, b+1904, b+240, b+224)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto l
aj:
	if !(85 <= uint32(e)) {
		H = 2
		goto n
	}
	if !(87 <= uint32(e)) {
		H = 4
		goto n
	}
	if e == 90 {
		goto aC
	}
	cv = 8
aD:
	if e == 89 {
		goto aE
	}
	cw = cv
aF:
	H = cw
	goto n
aC:
	cv = 4
	goto aD
aE:
	cw = 2
	goto aF
z:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aG
	}
	cx = 2147483647
aH:
	if base.F64_ne(B, B) != 0 {
		goto aI
	}
	cy = cx
aJ:
	aw = cy
	goto al
ak:
	if av*H+V <= W {
		ax = av
		goto y
	}
	j = ap
	goto i
aG:
	cx = -2147483648
	goto aH
aI:
	cy = 0
	goto aJ
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aK
	}
	cz = 2147483647
aL:
	if base.F64_ne(j, j) != 0 {
		goto aM
	}
	cA = cz
aN:
	cB = cA
	goto am
aK:
	cz = -2147483648
	goto aL
aM:
	cA = 0
	goto aN
ay:
	cE = cC
	goto az
aB:
	if base.F64_gt(l, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto E
	}
	v = base.I32_trunc_sat_f64_u(l)
aO:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(l, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	k = b + 1888
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = cH + r
	gH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(gH) <= uint32(v) {
		goto aP
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(v) < uint32(gI) {
		goto aQ
	}
aP:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(k))) = be
f:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eN
	goto l
E:
	if base.F64_gt(l, float64(0)) != 0 {
		goto aR
	}
	cG = 0
aS:
	v = cG
	goto aO
aR:
	cG = -1
	goto aS
F:
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eL
	Fn1121(m, b+1888, b+272, b+256)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto f
aQ:
	gJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	p = *(*int64)(unsafe.Add(a, uint32(cH+gJ+v<<3)))
	if p == 0 {
		bf = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = bf
		*(*int64)(unsafe.Add(a, uint32(k))) = bf
		goto f
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		Fn2482(m, k, p)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
aw:
	if base.I32_wrap_i64(ar) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ek
	gV = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(ek))))
	if gV != 6 {
		goto o
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bo
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e4
	bp = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bo
	gW = Fn2594(m, b+1200, b+1184)
	a = m.M
	if gW == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_s(cI)
	goto j
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(r)
	el = base.F64_convert_i32_s(aC)
	if e != 195 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = el
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bl
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e0
	Fn1086(m, b+1856, b+1232, b+1216)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto j
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = el
	bm = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bn
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bn
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e2
	Fn1086(m, b+1856, b+1264, b+1248)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto j
o:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bq
	goto j
as:
	w = aD
	goto at
au:
	cO = cN + w
	cP = 0
	aF = cP
	cQ = cP
	I = w + 2
	aG = 374761393
aU:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(Y+I+2))))
	cS = int32(int64(cR&255<<(uint(aF)%32)) | int64(cQ))
	cT = aF + 8
	if cT != 32 {
		Z = cT
		aH = cS
		J = aG
		goto aV
	}
	cU = 0
	Z = cU
	aH = cU
	J = base.I32_rotl(cS*-1028477379+aG, int32(17)) * 668265263
aV:
	cV = int32(uint32(cR) >> 8)
	if cV == 0 {
		aI = Z
		aJ = aH
		goto aW
	}
	cW = int32(int64(cV<<(uint(Z)%32)) | int64(aH))
	cX = Z + 8
	if cX == 32 {
		goto aX
	}
	aI = cX
	aJ = cW
aW:
	if cO <= I {
		goto aY
	}
	c0 = aI
	c1 = aJ
	c2 = J
aZ:
	aF = c0
	cQ = c1
	I = I + 2
	aG = c2
	goto aU
aY:
	if aI == 0 {
		K = J
		goto h
	}
	K = base.I32_rotl(aJ*-1028477379+J, int32(17)) * 668265263
	goto h
aX:
	cY = base.I32_rotl(cW*-1028477379+J, int32(17)) * 668265263
	cZ = 0
	if I < cO {
		c0 = cZ
		c1 = cZ
		c2 = cY
		goto aZ
	}
	K = cY
	goto h
ao:
	c5 = c3
	goto ap
aq:
	em = float64(1)
	goto ar
T:
	if base.I32_wrap_i64(n) != 5 {
		goto a0
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if dF != 0 {
		goto a1
	}
	d = 0
	goto b
d:
	if y != 0 {
		goto a2
	}
	d = 0
	goto b
U:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dl&8 != 0 {
		goto a3
	}
	if aP < 1 {
		goto g
	}
	N = L
a4:
	aQ = g + N
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hb != s {
		goto a5
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if dm == base.I32_trunc_sat_f64_u(o) {
		y = N
		goto d
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dm)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bG
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fr
	hc = Fn2594(m, b+880, b+864)
	a = m.M
	if hc != 0 {
		y = N
		goto d
	}
a5:
	dn = N + 20
	if dn < df {
		N = dn
		goto a4
	}
	goto g
V:
	di = dg
	goto W
a3:
	if dl&32 == 0 {
		goto a6
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ft
	do = b + 2016
	hd = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	id = *(*float64)(unsafe.Add(a, uint32(b+928)))
	ae = dp + base.I32_trunc_sat_f64_u(id)
	he = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aR = dp + he
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+19)))
	af = aS & 31
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	dr = int32(1) << (uint(aS) % 32)
	if dr < 16 {
		ag = hd
		goto G
	}
	if 15 < uint32(af) {
		goto a7
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(af) % 32))
a8:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ag = base.I32_trunc_sat_f64_s(R)
G:
	aT = int32(int64(aR) + int64(int32(20)<<(uint(aS)%32)))
	if ag == 0 {
		goto a9
	}
	base.MemoryFill(m, aT, int32(0), ag)
a9:
	if dq < 1 {
		goto ba
	}
	ah = 0
bb:
	hg = *(*int32)(unsafe.Add(a, uint32(aR+ah*20)))
	ds = hg
bc:
	O = ds & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if dr < 32769 {
		goto bd
	}
	dt = 2
	du = aT + int32(uint32(O)>>(uint(dt)%32))*20 + O<<(uint(dt)%32)&12
	hh = *(*int32)(unsafe.Add(a, uint32(du)))
	if hh != 0 {
		goto I
	}
	dv = ah + 1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	aU = dv
be:
	if aU != dq {
		ah = aU
		goto bb
	}
ba:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(do))) = bH
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = bH
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	hk = hj & 223
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(hk)
a6:
	dy = g + L
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+19)))
	dz = int32(int64(dy) + int64(int32(20)<<(uint(aV)%32)))
	dA = s
bf:
	P = dA & int32(int64(int32(2)<<(uint(aV)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aV)%32) < 32769 {
		goto bg
	}
	dB = 2
	hl = *(*int32)(unsafe.Add(a, uint32(dz+int32(uint32(P)>>(uint(dB)%32))*20+P<<(uint(dB)%32)&12)))
	aW = hl
bh:
	if aW == 0 {
		goto g
	}
	aX = L + -20 + aW*20
	aY = g + aX
	hn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if hn != s {
		goto bi
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if dC == base.I32_trunc_sat_f64_u(o) {
		y = aX
		goto d
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(aY)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bI
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fv
	ho = Fn2594(m, b+912, b+896)
	a = m.M
	if ho != 0 {
		y = aX
		goto d
	}
bi:
	dA = P + 1
	goto bf
H:
	hf = Fn2490(m, R)
	a = m.M
	ag = hf
	goto G
a7:
	R = base.F64_convert_i32_s(int32(10) << (uint(af) % 32))
	goto a8
bj:
	dx = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(dx)
	aU = dx
	goto be
I:
	ds = O + 1
	goto bc
bd:
	dw = aT + O>>3*20 + O<<1&14
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	if hi == 0 {
		goto bj
	}
	goto I
bg:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(dz+P>>3*20+P<<1&14))))
	aW = hm
	goto bh
a2:
	hp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-hp), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto bk
	}
	if base.F64_lt(D, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(D)
		goto b
	}
bk:
	if base.F64_lt(D, float64(0)) != 0 {
		goto bl
	}
	dD = 2147483647
bm:
	if base.F64_ne(D, D) != 0 {
		goto bn
	}
	dE = dD
bo:
	d = dE
	goto b
bl:
	dD = -2147483648
	goto bm
bn:
	dE = 0
	goto bo
bp:
	d = aZ + 1
	goto b
a0:
	if ac != 1 {
		goto bq
	}
	d = 0
	goto b
a1:
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[38]))
	hs = *(*int32)(unsafe.Add(a, uint32(g+hr+ac*24)+8))
	ai = hs + g + 17
	aZ = hq
br:
	ht = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	if ht != base.I32_trunc_sat_f64_u(o) {
		goto bs
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if hu&255 == 5 {
		goto bp
	}
bs:
	dG = aZ + 1
	if dF != dG {
		ai = ai + 12
		aZ = dG
		goto br
	}
	d = 0
	goto b
bq:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[38]))
	dJ = ac * 24
	dK = dI + dJ
	dL = g + dK
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+6)))
	if 11 < uint32(aj) {
		goto bt
	}
	if aj == 0 {
		d = dH
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	a0 = g + hv + 8
	a1 = 0
bu:
	hw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if hw == s {
		goto bv
	}
	dM = a1 + 1
	if aj != dM {
		a0 = a0 + 12
		a1 = dM
		goto bu
	}
	d = 0
	goto b
J:
	hy = *(*int32)(unsafe.Add(a, uint32(g+dO+dJ)+8))
	dP = g + hy + ak*12
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != base.I32_trunc_sat_f64_u(o) {
		goto bw
	}
	d = ak
	goto b
bv:
	ak = a1 + 1
	dO = dI
	goto J
bt:
	dN = Fn1585(m, dK, aj, s)
	a = m.M
	if dN == 0 {
		d = dH
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, _consts[38]))
	ak = dN
	dO = hx
	goto J
bw:
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(dP+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dQ)
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bJ
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fx
	hz = Fn2594(m, b+960, b+944)
	a = m.M
	if hz != 0 {
		goto bx
	}
	dR = 0
by:
	d = dR
	goto b
bx:
	dR = ak
	goto by
u:
	if base.F64_lt(u, float64(0)) != 0 {
		goto bz
	}
	dS = 2147483647
bA:
	if base.F64_ne(u, u) != 0 {
		goto bB
	}
	dT = dS
bC:
	a2 = dT
	goto P
bz:
	dS = -2147483648
	goto bA
bB:
	dT = 0
	goto bC
Q:
	hN = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*int32)(unsafe.Add(a, _consts[38]))
	ie = *(*float64)(unsafe.Add(a, uint32(l1)))
	dZ = h + base.I32_trunc_sat_f64_u(ie)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if a5 != 0 {
		goto bD
	}
	d0 = dZ + 12
bE:
	hP = *(*int32)(unsafe.Add(a, uint32(d0)))
	if a5 != 0 {
		goto bF
	}
	d1 = 20
bG:
	i = a2 + -1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+hP+d1*i+16))))
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a6 = Fn2481(m, hQ, 7)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	a7 = h + a6
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = 281474976841728
	d2 = a6 + 16
	d3 = 2147483647
	if uint32(d2) < uint32(d3) {
		goto bH
	}
	d4 = d3
bI:
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d4
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(a6)
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fR
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if am&1 == 0 {
		goto bJ
	}
	d5 = h + base.I32_trunc_sat_f64_u(eo)
	hS = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+6)))
	if hT != 0 {
		goto bK
	}
	d6 = i*20 + 8
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(h+d6+hS)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(d7)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 195
	if d7 != 0 {
		goto bM
	}
	as = 0
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = as
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fU
	Fn1142(m, b+2016, b+848, b+832, b+816, -1892672149)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fW
	ig = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	d8 = h + base.I32_trunc_sat_f64_u(ig)
	hV = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(d8)+6)))
	if hW != 0 {
		goto bO
	}
	d9 = i*20 + 8
bP:
	ea = *(*int32)(unsafe.Add(a, uint32(h+d9+hV)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(ea)
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	if ea != 0 {
		goto bQ
	}
	at = 0
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = at
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fZ
	Fn1142(m, b+2016, b+800, b+784, b+768, 1512546099)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(am)>>2) & 1)
	b9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b9
	ca = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ca
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cb
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ga
	Fn1142(m, b+2016, b+640, b+624, b+608, -2091850227)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	eg = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(am)>>(uint(eg)%32)) & eg)
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cc
	cd = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cc
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gd
	Fn1142(m, b+2016, b+592, b+576, b+560, 378559351)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gf
	goto c
R:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto c
S:
	hD = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a3 = Fn2481(m, hD, 7)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	a4 = al + a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 281474976841728
	dU = a3 + 16
	dV = 2147483647
	if uint32(dU) < uint32(dV) {
		goto bT
	}
	dW = dV
bU:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(a3)
	a8 = base.F64_convert_i32_s(f)
	if -1 < f {
		A = f
		goto bV
	}
	if base.F64_gt(a8, float64(0)) != 0 {
		goto bW
	}
	dX = 0
bX:
	A = dX
bV:
	if 2147483646 < uint32(A) {
		goto K
	}
	if base.F64_ne(a8, base.F64_convert_i32_u(A)) != 0 {
		goto K
	}
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(hF) <= uint32(A) {
		goto bY
	}
	hG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(A) < uint32(hG) {
		goto bZ
	}
bY:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bL
k:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fA
b0:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bO
	bP = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bP
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fH
	Fn1142(m, b+2016, b+512, b+496, b+480, 344506837)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	bQ = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bR
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bS
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fJ
	Fn1142(m, b+2016, b+464, b+448, b+432, 1217607948)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	bU = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bV
	bW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bW
	bX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fL
	Fn1142(m, b+2016, b+416, b+400, b+384, -2091850227)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	bY = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bZ
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b0
	b1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fN
	Fn1142(m, b+2016, b+368, b+352, b+336, 378559351)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	goto c
bT:
	dW = dU
	goto bU
bW:
	dX = -1
	goto bX
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = a8
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bN
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fD
	Fn1121(m, b+1920, b+544, b+528)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto b0
bZ:
	hH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(al+hH+A<<3)))
	if q == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bM
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bM
		goto k
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = q
		goto k
	}
	if q&4398046511104 != 0 {
		dY = b + 2016
		*(*int64)(unsafe.Add(a, uint32(dY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
bD:
	d0 = h + hO + a5*24 + 8
	goto bE
bF:
	d1 = 12
	goto bG
bH:
	d4 = d2
	goto bI
bJ:
	eb = h + base.I32_trunc_sat_f64_u(eo)
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+6)))
	if hY != 0 {
		goto b1
	}
	ed = h + ec + i*20
	ep = *(*float64)(unsafe.Add(a, uint32(ed)+8))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(ed)+17)))
	if G != 58 {
		a9 = ep
		T = G
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = G
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	Fn2591(m, b+2016, b+752)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	a9 = ih
	T = f0
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	b4 = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b5
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f4
	Fn1142(m, b+2016, b+736, b+720, b+704, 344506837)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(am)>>3) & 1)
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b6
	b7 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f7
	Fn1142(m, b+2016, b+688, b+672, b+656, 1217607948)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bS
bK:
	d6 = i<<3 + i&-8 + 8
	goto bL
bM:
	as = 6
	goto bN
bO:
	d9 = i<<3 + i&-8 + 8
	goto bP
bQ:
	at = 6
	goto bR
b1:
	ee = h + ec
	ef = i << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(ee+i+ef&-64))))
	ii = *(*float64)(unsafe.Add(a, uint32(ee+ef+i&-8+8)))
	a9 = ii
	T = f1
	goto L
}
func Fn1650(m *base.Module) {
	return
}
func Fn1671(m *base.Module, l0 int32) {
	return
}
func Fn2473(m *base.Module) {
	return
}
