package p81

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p80"
	"unsafe"
)

func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dm, b, dn, do, dp, e, d, dq, c, f, h, dr, ds, dt, aa, ab int32
	var du, ac, dv, dw, dx, dy, dz, v, ad, ae, dA, dB, dC, dD, w, af int32
	var ag, dE, dF, dG, dH, x, ah, ai, dI, dJ, dK, dL, y, aj, ak, dM int32
	var dN, dO, dP, z, al, am, dQ, dR, dS, dT, A, an, ao, dU, dV, dW int32
	var dX, B, ap, aq, dY, dZ, d0, d1, C, ar, as, d2, d3, d4, d5, D int32
	var at, au, d6, d7, d8, d9, E, av, aw, ea, eb, ec, ed, F, ax, ay int32
	var ee, ef, eg, eh, G, az, aA, ei, ej, ek, el, H, aB, aC, em, en int32
	var eo, ep, I, aD, aE, eq, er, es, et, J, aF, aG, eu, ev, ew, ex int32
	var ey, ez, eA, K, aH, aI, eB, eC, eD, eE, L, aJ, aK, eF, eG, eH int32
	var eI, N, aL, aM, eJ, eK, eL, eM, O, aN, aO, eN, eO, eP, eQ, P int32
	var aP, aQ, eR, eS, eT, eU, Q, aR, aS, eV, eW, eX, eY, R, aT, aU int32
	var eZ, e0, e1, e2, S, aV, aW, e3, e4, e5, e6, T, aX, aY, e7, e8 int32
	var e9, fa, U, aZ, a0, fb, fc, fd, fe, V, a1, a2, ff, fg, fh, fi int32
	var W, a3, a4, fj, fk, fl, fm, fn, fo, fp, a5, fq, a6, a7, fr, fs int32
	var a8, ft, a9, ba, fu, fv, X, bb, bc, fw, fx, fy, bd, be, fz, fA int32
	var bf, fB, bg, bh, fC, fD, bi, fE, bj, bk, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, bl, bm, fQ, fR, fS, fT, fU, fV, fW, fX, bn int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var g, ga, gb, gc, gd, bo, ge, gf, gg, bp, bq, gh, gi, gj, gk, br int64
	var gl, i, gm, gn, gp, gq, gr, gs, gt, gu, gv, bs, gw, gx, gy, bt int64
	var bu, gz, gA, gB, gC, gD, gE, gF, gG, gH, bv, gI, gJ, gK, bw, bx int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, by, gU, gV, gW, bz, bA, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, bB, g6, g7, g8, bC, bD, g9, ha int64
	var hb, hc, hd, he, hf, hg, hh, bE, hi, hj, hk, bF, bG, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, bH, hu, hv, hw, bI, bJ, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, bK, hG, hH, hI, bL, bM, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, bN, hS, hT, hU, bO, bP, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, bQ, h4, h5, h6, bR, bS, h7, h8, h9, ia, ib, ic, id int64
	var ie, ig, bT, ih, ii, ij, bU, bV, ik, il, im, in, io, ip, iq, ir int64
	var is, bW, it, iu, iv, bX, bY, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var bZ, iF, iG, iH, b0, b1, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, b2 int64
	var iR, iS, iT, b3, b4, iU, iV, iW, iX, iY, iZ, i0, i1, i2, b5, i3 int64
	var i4, i5, b6, b7, i6, i7, i8, i9, ja, jb, jc, jd, je, b8, jf, jg int64
	var jh, b9, ca, ji, jj, jk, jl, cb, Y, j, jm, jn, jo, jp, jq, jr int64
	var js, jt, ju, jv, jw, jx, jy, cc, jz, jA, jB, cd, ce, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, cf, jL, jM, jN, cg, ch, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, ci, jX, jY, jZ, cj, ck, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, cl, j9, ka, kb, cm, cn, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, co, kl, km, kn, cp, cq, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, cr, kx, ky, kz, cs, ct, kA, kB, kC, kD, kE, kF, kG, kH int64
	var kI, cu, kJ, kK, kL, cv, cw, kM, kN, kO, kP, kQ, kR, kS, kT, kU int64
	var cx, kV, kW, kX, cy, cz, kY, kZ, k0, k1, k2, k3, k4, k5, k6, cA int64
	var k7, k8, k9, cB, cC, la, lb, lc, ld, le, lf, lg, lh, li, cD, lj int64
	var lk, ll, cE, cF, lm, ln, lo, lp, lq, lr, ls, lt, lu, cG, lv, lw int64
	var lx, cH, cI, ly, lz, lA, lB, lC, lD, lE, lF, lG, cJ, lH, lI, lJ int64
	var cK, cL, lK, lL, lM, lN, cM, Z, k, lO, lP, lQ, lR, lS, lT, lU int64
	var lV, cN, l, lW, cO, cP, n, lX, cQ, cR, o, lY, cS, cT, p, lZ int64
	var cU, l4, l5, l6, l7, l8, cV, l9, ma, mb, cW, cX, mc, md, me, mf int64
	var cY, q, mg, cZ, c0, r, mh, c1, c2, s, mi, c3, c4, t, mj, c5 int64
	var c6, u, mk, c7, c8, c9, ml, mm, da, mn, mo, mp, mq, mr, db, ms int64
	var mt, mu, mv, mw, dc, mx, my, mz, mA, mB, mC, mD, mE, mF, dd, mG int64
	var de, df, dg, dh, mH, mI, di, dj, dk, mJ, mK, mL, mM, mN, mO, mP int64
	var mQ, mR, mS, mT, mU, mV, mW, mX, dl int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd float64
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt float64
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ float64
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ float64
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of float64
	var og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov float64
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL float64
	var oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1 float64
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph float64
	var pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px float64
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN float64
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0 float64
	_, _ = dp, fQ
	dm = m.G0
	b = dm - 6432
	m.G0 = b
	if 33030144 <= uint32(b+4384) {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(dn-(b+4384)) < 131073 {
		goto b
	}
	Fn8678(m, b+4384)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g
	dp = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	d = Fn10114(m, l1, 13)
	a = m.M
	dq = Fn10113(m, e+4803, d)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	f = d + c
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+192)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+184)) = base.F64_convert_i32_u(dq)
	Fn10056(m, d)
	a = m.M
	dr = Fn10113(m, e+4806, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = base.F64_convert_i32_u(dr)
	Fn10056(m, d)
	a = m.M
	ds = Fn10113(m, e+4808, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+176)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+168)) = base.F64_convert_i32_u(ds)
	Fn10056(m, d)
	a = m.M
	dt = Fn10113(m, e+4810, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+88)) = base.F64_convert_i32_u(dt)
	Fn10056(m, d)
	a = m.M
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gb
	aa = 2
	Fn9120(m, b+4272, aa)
	a = m.M
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gd
	mY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mY))+24)) = 4607182418800017408
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mZ))+16)) = uint8(aa)
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	ab = c + base.I32_trunc_sat_f64_u(m0)
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(du)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if ac != 0 {
		goto c
	}
	dv = Fn10115(m, 538384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(dv)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bo
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gg
	Fn9394(m, b+4272, b+3072, 2328288, b+3056)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
d:
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bp
	bq = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bq
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bp
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gk
	Fn9304(m, b+4272, b+3040, b+3024, b+3008)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = br
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gl
	if base.I32_wrap_i64(br) == 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = i
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = i
	Fn9166(m, b+4272, b+2992, 538408, b+2976, 4473672, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gs
	dz = Fn10113(m, e+4776, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dz)
	v = 2
	Fn9120(m, b+4272, v)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gu
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m1))+24)) = 4607182418800017408
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m2))+16)) = uint8(v)
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m3))+32)) = m4
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m5))+17)) = uint8(gv)
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ad = c + base.I32_trunc_sat_f64_u(m6)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(v)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if ae != 0 {
		goto f
	}
	dA = Fn10115(m, 538432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(dA)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bs
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gy
	Fn9394(m, b+4272, b+2960, 2328360, b+2944)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
g:
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bt
	bu = 4681798026639966208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bu
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bt
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gC
	Fn9304(m, b+4272, b+2928, b+2912, b+2896)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gE
	dD = Fn10113(m, e+4777, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dD)
	w = 2
	Fn9120(m, b+4272, w)
	a = m.M
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gG
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m7))+24)) = 4607182418800017408
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m8))+16)) = uint8(w)
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	na = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m9))+32)) = na
	nb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nb))+17)) = uint8(gH)
	nc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	af = c + base.I32_trunc_sat_f64_u(nc)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(w)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if ag != 0 {
		goto h
	}
	dE = Fn10115(m, 538488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(dE)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bv
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gK
	Fn9394(m, b+4272, b+2880, 2328432, b+2864)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
i:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	bx = 4692872582632833024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bx
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bw
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gO
	Fn9304(m, b+4272, b+2848, b+2832, b+2816)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gQ
	dH = Fn10113(m, e+4778, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dH)
	x = 2
	Fn9120(m, b+4272, x)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gS
	nd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nd))+24)) = 4607182418800017408
	ne = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ne))+16)) = uint8(x)
	nf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nf))+32)) = ng
	nh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nh))+17)) = uint8(gT)
	ni = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ah = c + base.I32_trunc_sat_f64_u(ni)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(x)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if ai != 0 {
		goto j
	}
	dI = Fn10115(m, 538520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_u(dI)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = by
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gW
	Fn9394(m, b+4272, b+2800, 2328504, b+2784)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
k:
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bz
	bA = 4692412849333469184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bA
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bz
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g0
	Fn9304(m, b+4272, b+2768, b+2752, b+2736)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g2
	dL = Fn10113(m, e+4779, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dL)
	y = 2
	Fn9120(m, b+4272, y)
	a = m.M
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g4
	nj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nj))+24)) = 4607182418800017408
	nk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nk))+16)) = uint8(y)
	nl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nl))+32)) = nm
	nn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nn))+17)) = uint8(g5)
	no = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aj = c + base.I32_trunc_sat_f64_u(no)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(y)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if ak != 0 {
		goto l
	}
	dM = Fn10115(m, 538552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(dM)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bB
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g8
	Fn9394(m, b+4272, b+2720, 2328576, b+2704)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
m:
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bC
	bD = 4692676594685181952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bD
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bC
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hc
	Fn9304(m, b+4272, b+2688, b+2672, b+2656)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = he
	dP = Fn10113(m, e+4780, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dP)
	z = 2
	Fn9120(m, b+4272, z)
	a = m.M
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hg
	np = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(np))+24)) = 4607182418800017408
	nq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nq))+16)) = uint8(z)
	nr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ns = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nr))+32)) = ns
	nt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nt))+17)) = uint8(hh)
	nu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	al = c + base.I32_trunc_sat_f64_u(nu)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(z)
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if am != 0 {
		goto n
	}
	dQ = Fn10115(m, 538584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(dQ)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bE
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hk
	Fn9394(m, b+4272, b+2640, 2328648, b+2624)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
o:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bF
	bG = 4692677144440995840
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bG
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bF
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ho
	Fn9304(m, b+4272, b+2608, b+2592, b+2576)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hq
	dT = Fn10113(m, e+4781, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dT)
	A = 2
	Fn9120(m, b+4272, A)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hs
	nv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nv))+24)) = 4607182418800017408
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nw))+16)) = uint8(A)
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nx))+32)) = ny
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nz))+17)) = uint8(ht)
	nA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	an = c + base.I32_trunc_sat_f64_u(nA)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(A)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if ao != 0 {
		goto p
	}
	dU = Fn10115(m, 538616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(dU)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bH
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hw
	Fn9394(m, b+4272, b+2560, 2328720, b+2544)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
q:
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bI
	bJ = 4692037091234676736
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bJ
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bI
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hA
	Fn9304(m, b+4272, b+2528, b+2512, b+2496)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hC
	dX = Fn10113(m, e+4782, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(dX)
	B = 2
	Fn9120(m, b+4272, B)
	a = m.M
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hE
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nB))+24)) = 4607182418800017408
	nC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nC))+16)) = uint8(B)
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nD))+32)) = nE
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nF))+17)) = uint8(hF)
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ap = c + base.I32_trunc_sat_f64_u(nG)
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(B)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if aq != 0 {
		goto r
	}
	dY = Fn10115(m, 538648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(dY)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bK
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hI
	Fn9394(m, b+4272, b+2480, 2328792, b+2464)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
s:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bL
	bM = 4692678106513670144
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bM
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bL
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hM
	Fn9304(m, b+4272, b+2448, b+2432, b+2416)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hO
	d1 = Fn10113(m, e+4783, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(d1)
	C = 2
	Fn9120(m, b+4272, C)
	a = m.M
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hQ
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nH))+24)) = 4607182418800017408
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nI))+16)) = uint8(C)
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nJ))+32)) = nK
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nL))+17)) = uint8(hR)
	nM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ar = c + base.I32_trunc_sat_f64_u(nM)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(C)
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if as != 0 {
		goto t
	}
	d2 = Fn10115(m, 538680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(d2)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bN
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hU
	Fn9394(m, b+4272, b+2400, 2328864, b+2384)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
u:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bO
	bP = 4692678381391577088
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bP
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bO
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hY
	Fn9304(m, b+4272, b+2368, b+2352, b+2336)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h0
	d5 = Fn10113(m, e+4784, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(d5)
	D = 2
	Fn9120(m, b+4272, D)
	a = m.M
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h2
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nN))+24)) = 4607182418800017408
	nO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nO))+16)) = uint8(D)
	nP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nP))+32)) = nQ
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nR))+17)) = uint8(h3)
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	at = c + base.I32_trunc_sat_f64_u(nS)
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(D)
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if au != 0 {
		goto v
	}
	d6 = Fn10115(m, 538712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(d6)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bQ
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = h6
	Fn9394(m, b+4272, b+2320, 2328936, b+2304)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
w:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bR
	bS = 4692678793708437504
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bS
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bR
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ia
	Fn9304(m, b+4272, b+2288, b+2272, b+2256)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ic
	d9 = Fn10113(m, e+4785, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(d9)
	E = 2
	Fn9120(m, b+4272, E)
	a = m.M
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ie
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nT))+24)) = 4607182418800017408
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nU))+16)) = uint8(E)
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nV))+32)) = nW
	nX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nX))+17)) = uint8(ig)
	nY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	av = c + base.I32_trunc_sat_f64_u(nY)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(E)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if aw != 0 {
		goto x
	}
	ea = Fn10115(m, 538744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(ea)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bT
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ij
	Fn9394(m, b+4272, b+2240, 2329008, b+2224)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
y:
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bU
	bV = 4692636462510768128
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bV
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bU
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = in
	Fn9304(m, b+4272, b+2208, b+2192, b+2176)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ip
	ed = Fn10113(m, e+4786, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(ed)
	F = 2
	Fn9120(m, b+4272, F)
	a = m.M
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ir
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nZ))+24)) = 4607182418800017408
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n0))+16)) = uint8(F)
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n1))+32)) = n2
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n3))+17)) = uint8(is)
	n4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ax = c + base.I32_trunc_sat_f64_u(n4)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(F)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if ay != 0 {
		goto z
	}
	ee = Fn10115(m, 538776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(ee)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bW
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iv
	Fn9394(m, b+4272, b+2160, 2329080, b+2144)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
A:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bX
	bY = 4692679206025297920
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bY
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bX
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iz
	Fn9304(m, b+4272, b+2128, b+2112, b+2096)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iB
	eh = Fn10113(m, e+4787, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eh)
	G = 2
	Fn9120(m, b+4272, G)
	a = m.M
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iD
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n5))+24)) = 4607182418800017408
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n6))+16)) = uint8(G)
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n7))+32)) = n8
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n9))+17)) = uint8(iE)
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	az = c + base.I32_trunc_sat_f64_u(oa)
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(G)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if aA != 0 {
		goto B
	}
	ei = Fn10115(m, 538808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(ei)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bZ
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iH
	Fn9394(m, b+4272, b+2080, 2329152, b+2064)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
C:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = b0
	b1 = 4692679755781111808
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = b1
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b0
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iL
	Fn9304(m, b+4272, b+2048, b+2032, b+2016)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iN
	el = Fn10113(m, e+4788, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(el)
	H = 2
	Fn9120(m, b+4272, H)
	a = m.M
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iP
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ob))+24)) = 4607182418800017408
	oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oc))+16)) = uint8(H)
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(od))+32)) = oe
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(of))+17)) = uint8(iQ)
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aB = c + base.I32_trunc_sat_f64_u(og)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(H)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if aC != 0 {
		goto D
	}
	em = Fn10115(m, 538840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(em)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b2
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iT
	Fn9394(m, b+4272, b+2000, 2329224, b+1984)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
E:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b3
	b4 = 4687625163389272064
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b4
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b3
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iX
	Fn9304(m, b+4272, b+1968, b+1952, b+1936)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iZ
	ep = Fn10113(m, e+4789, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(ep)
	I = 2
	Fn9120(m, b+4272, I)
	a = m.M
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i1
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oh))+24)) = 4607182418800017408
	oi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oi))+16)) = uint8(I)
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oj))+32)) = ok
	ol = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ol))+17)) = uint8(i2)
	om = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aD = c + base.I32_trunc_sat_f64_u(om)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(I)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if aE != 0 {
		goto F
	}
	eq = Fn10115(m, 538872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(eq)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b5
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i5
	Fn9394(m, b+4272, b+1920, 2329296, b+1904)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
G:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b6
	b7 = 4692871002084868096
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = b7
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b6
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i9
	Fn9304(m, b+4272, b+1888, b+1872, b+1856)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jb
	et = Fn10113(m, e+4790, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(et)
	J = 2
	Fn9120(m, b+4272, J)
	a = m.M
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jd
	on = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(on))+24)) = 4607182418800017408
	oo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oo))+16)) = uint8(J)
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(op))+32)) = oq
	or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(or))+17)) = uint8(je)
	os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aF = c + base.I32_trunc_sat_f64_u(os)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(J)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if aG != 0 {
		goto H
	}
	eu = Fn10115(m, 538904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(eu)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b8
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jh
	Fn9394(m, b+4272, b+1840, 2329368, b+1824)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
I:
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = b9
	ca = 4692871139523821568
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ca
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b9
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jl
	Fn9304(m, b+4272, b+1808, b+1792, b+1776)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cb
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cb
	if base.I32_wrap_i64(Y) == 0 {
		goto J
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = j
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = j
	Fn9166(m, b+4272, b+1760, 482552, b+1744, 4474824, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jp
	ey = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if ey == 0 {
		goto K
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jt
	Fn9166(m, b+4272, b+1728, 482576, b+1712, 4474896, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jv
	eA = Fn10113(m, e+4791, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eA)
	K = 2
	Fn9120(m, b+4272, K)
	a = m.M
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jx
	ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ot))+24)) = 4607182418800017408
	ou = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ou))+16)) = uint8(K)
	ov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ov))+32)) = ow
	ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ox))+17)) = uint8(jy)
	oy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aH = c + base.I32_trunc_sat_f64_u(oy)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(K)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if aI != 0 {
		goto L
	}
	eB = Fn10115(m, 538936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(eB)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cc
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jB
	Fn9394(m, b+4272, b+1696, 2329440, b+1680)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
M:
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cd
	ce = 4683384072163033088
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ce
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cd
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jF
	Fn9304(m, b+4272, b+1664, b+1648, b+1632)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jH
	eE = Fn10113(m, e+4792, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eE)
	L = 2
	Fn9120(m, b+4272, L)
	a = m.M
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jJ
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oz))+24)) = 4607182418800017408
	oA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oA))+16)) = uint8(L)
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oB))+32)) = oC
	oD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oD))+17)) = uint8(jK)
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aJ = c + base.I32_trunc_sat_f64_u(oE)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(L)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if aK != 0 {
		goto N
	}
	eF = Fn10115(m, 538968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(eF)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cf
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jN
	Fn9394(m, b+4272, b+1616, 2329512, b+1600)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
O:
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cg
	ch = 4689130394807697408
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ch
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cg
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jR
	Fn9304(m, b+4272, b+1584, b+1568, b+1552)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jT
	eI = Fn10113(m, e+4793, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eI)
	N = 2
	Fn9120(m, b+4272, N)
	a = m.M
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jV
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oF))+24)) = 4607182418800017408
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oG))+16)) = uint8(N)
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oH))+32)) = oI
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oJ))+17)) = uint8(jW)
	oK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aL = c + base.I32_trunc_sat_f64_u(oK)
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(N)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if aM != 0 {
		goto P
	}
	eJ = Fn10115(m, 539000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(eJ)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ci
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jZ
	Fn9394(m, b+4272, b+1536, 2329584, b+1520)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
Q:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cj
	ck = 4692730608193896448
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ck
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cj
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j3
	Fn9304(m, b+4272, b+1504, b+1488, b+1472)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j5
	eM = Fn10113(m, e+4794, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eM)
	O = 2
	Fn9120(m, b+4272, O)
	a = m.M
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j7
	oL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oL))+24)) = 4607182418800017408
	oM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oM))+16)) = uint8(O)
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oN))+32)) = oO
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oP))+17)) = uint8(j8)
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aN = c + base.I32_trunc_sat_f64_u(oQ)
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(O)
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if aO != 0 {
		goto R
	}
	eN = Fn10115(m, 539032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(eN)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cl
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kb
	Fn9394(m, b+4272, b+1456, 2329656, b+1440)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
S:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cm
	cn = 4692865985563066368
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cn
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cm
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kf
	Fn9304(m, b+4272, b+1424, b+1408, b+1392)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kh
	eQ = Fn10113(m, e+4795, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eQ)
	P = 2
	Fn9120(m, b+4272, P)
	a = m.M
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kj
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oR))+24)) = 4607182418800017408
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oS))+16)) = uint8(P)
	oT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oT))+32)) = oU
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oV))+17)) = uint8(kk)
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aP = c + base.I32_trunc_sat_f64_u(oW)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(P)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if aQ != 0 {
		goto T
	}
	eR = Fn10115(m, 539064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(eR)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = co
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kn
	Fn9394(m, b+4272, b+1376, 2329728, b+1360)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
U:
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cp
	cq = 4692867222513647616
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cq
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kr
	Fn9304(m, b+4272, b+1344, b+1328, b+1312)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kt
	eU = Fn10113(m, e+4796, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eU)
	Q = 2
	Fn9120(m, b+4272, Q)
	a = m.M
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kv
	oX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oX))+24)) = 4607182418800017408
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oY))+16)) = uint8(Q)
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oZ))+32)) = o0
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o1))+17)) = uint8(kw)
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aR = c + base.I32_trunc_sat_f64_u(o2)
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(Q)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if aS != 0 {
		goto V
	}
	eV = Fn10115(m, 539096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(eV)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cr
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kz
	Fn9394(m, b+4272, b+1296, 2329800, b+1280)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
W:
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cs
	ct = 4692867428672077824
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ct
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cs
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kD
	Fn9304(m, b+4272, b+1264, b+1248, b+1232)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kF
	eY = Fn10113(m, e+4797, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eY)
	R = 2
	Fn9120(m, b+4272, R)
	a = m.M
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kH
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o3))+24)) = 4607182418800017408
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o4))+16)) = uint8(R)
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o5))+32)) = o6
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o7))+17)) = uint8(kI)
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aT = c + base.I32_trunc_sat_f64_u(o8)
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(R)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if aU != 0 {
		goto X
	}
	eZ = Fn10115(m, 539128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(eZ)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cu
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kL
	Fn9394(m, b+4272, b+1216, 2329872, b+1200)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
Y:
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cv
	cw = 4692868115866845184
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cw
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cv
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kP
	Fn9304(m, b+4272, b+1184, b+1168, b+1152)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kR
	e2 = Fn10113(m, e+4798, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(e2)
	S = 2
	Fn9120(m, b+4272, S)
	a = m.M
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kT
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(o9))+24)) = 4607182418800017408
	pa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pa))+16)) = uint8(S)
	pb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	pc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pb))+32)) = pc
	pd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pd))+17)) = uint8(kU)
	pe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aV = c + base.I32_trunc_sat_f64_u(pe)
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(S)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if aW != 0 {
		goto Z
	}
	e3 = Fn10115(m, 539160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(e3)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cx
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kX
	Fn9394(m, b+4272, b+1136, 2329944, b+1120)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
aa:
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cy
	cz = 4692869284097949696
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cz
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cy
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k1
	Fn9304(m, b+4272, b+1104, b+1088, b+1072)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = k3
	e6 = Fn10113(m, e+4799, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(e6)
	T = 2
	Fn9120(m, b+4272, T)
	a = m.M
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k5
	pf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pf))+24)) = 4607182418800017408
	pg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pg))+16)) = uint8(T)
	ph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	pi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ph))+32)) = pi
	pj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pj))+17)) = uint8(k6)
	pk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aX = c + base.I32_trunc_sat_f64_u(pk)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(T)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if aY != 0 {
		goto ab
	}
	e7 = Fn10115(m, 539192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(e7)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cA
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k9
	Fn9394(m, b+4272, b+1056, 2330016, b+1040)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
ac:
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cB
	cC = 4692869490256379904
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cC
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cB
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ld
	Fn9304(m, b+4272, b+1024, b+1008, b+992)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lf
	fa = Fn10113(m, e+4800, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fa)
	U = 2
	Fn9120(m, b+4272, U)
	a = m.M
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lh
	pl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pl))+24)) = 4607182418800017408
	pm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pm))+16)) = uint8(U)
	pn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	po = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pn))+32)) = po
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pp))+17)) = uint8(li)
	pq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aZ = c + base.I32_trunc_sat_f64_u(pq)
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(U)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if a0 != 0 {
		goto ad
	}
	fb = Fn10115(m, 539224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(fb)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cD
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ll
	Fn9394(m, b+4272, b+976, 2330088, b+960)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
ae:
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cE
	cF = 4692869765134286848
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cF
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cE
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lp
	Fn9304(m, b+4272, b+944, b+928, b+912)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lr
	fe = Fn10113(m, e+4801, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fe)
	V = 2
	Fn9120(m, b+4272, V)
	a = m.M
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lt
	pr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pr))+24)) = 4607182418800017408
	ps = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ps))+16)) = uint8(V)
	pt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	pu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pt))+32)) = pu
	pv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pv))+17)) = uint8(lu)
	pw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a1 = c + base.I32_trunc_sat_f64_u(pw)
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(V)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	if a2 != 0 {
		goto af
	}
	ff = Fn10115(m, 539256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(ff)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cG
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lx
	Fn9394(m, b+4272, b+896, 2330160, b+880)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
ag:
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cH
	cI = 4692866191721496576
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cI
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cH
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lB
	Fn9304(m, b+4272, b+864, b+848, b+832)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lD
	fi = Fn10113(m, e+4802, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fi)
	W = 2
	Fn9120(m, b+4272, W)
	a = m.M
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lF
	px = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(px))+24)) = 4607182418800017408
	py = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(py))+16)) = uint8(W)
	pz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	pA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pz))+32)) = pA
	pB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pB))+17)) = uint8(lG)
	pC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a3 = c + base.I32_trunc_sat_f64_u(pC)
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(W)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if a4 != 0 {
		goto ah
	}
	fj = Fn10115(m, 539288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(fj)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cJ
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lJ
	Fn9394(m, b+4272, b+816, 2330232, b+800)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
ai:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cK
	cL = 4686714492883566592
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cL
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lL
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cK
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lN
	Fn9304(m, b+4272, b+784, b+768, b+752)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cM
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cM
	if base.I32_wrap_i64(Z) == 0 {
		goto aj
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = k
	lO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	Fn9166(m, b+4272, b+736, 128816, b+720, 4475832, 1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lR
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if fn == 0 {
		goto ak
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lV
	Fn9166(m, b+4272, b+704, 312776, b+688, 4475904, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = c + fp
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+3680)))
	pD = *(*float64)(unsafe.Add(a, uint32(a5)+3672))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cN
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lW
	Fn9881(m, b+4272, b+672, b+656)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	pE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cO)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = pE
	if uint32(base.I32_wrap_i64(cO)) < 3 {
		goto al
	}
	Fn10056(m, d)
	a = m.M
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(a6)
	a7 = c + a6
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+3872)))
	pF = *(*float64)(unsafe.Add(a, uint32(a7)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cP
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cP
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lX
	Fn9881(m, b+4272, b+640, b+624)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	pG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(cQ)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = pG
	if uint32(base.I32_wrap_i64(cQ)) < 3 {
		goto am
	}
	Fn10056(m, d)
	a = m.M
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	fs = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = c + fs
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+3328)))
	pH = *(*float64)(unsafe.Add(a, uint32(a8)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cR
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lY
	Fn9881(m, b+4272, b+608, b+592)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	pI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+208)) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(f)+200)) = pI
	if uint32(base.I32_wrap_i64(cS)) < 3 {
		goto an
	}
	Fn10056(m, d)
	a = m.M
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(a9)
	ba = c + a9
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+3552)))
	pJ = *(*float64)(unsafe.Add(a, uint32(ba)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cT
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cT
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lZ
	Fn9881(m, b+4272, b+576, b+560)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	pK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(cU)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = pK
	if uint32(base.I32_wrap_i64(cU)) < 3 {
		goto ao
	}
	Fn10056(m, d)
	a = m.M
ao:
	l4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l5
	fv = Fn10113(m, e+4805, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fv)
	X = 2
	Fn9120(m, b+4272, X)
	a = m.M
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l7
	pL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pL))+24)) = 4607182418800017408
	pM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pM))+16)) = uint8(X)
	pN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	pO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pN))+32)) = pO
	pP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pP))+17)) = uint8(l8)
	pQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	bb = c + base.I32_trunc_sat_f64_u(pQ)
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(X)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	if bc != 0 {
		goto ap
	}
	fw = Fn10115(m, 539320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(fw)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cV
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mb
	Fn9394(m, b+4272, b+544, 2330304, b+528)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
aq:
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cW
	cX = 4683588581325799424
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cX
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cW
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mf
	Fn9304(m, b+4272, b+512, b+496, b+480)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(bd)
	be = c + bd
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(be)+3840)))
	pR = *(*float64)(unsafe.Add(a, uint32(be)+3832))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cY
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mg
	Fn9881(m, b+4272, b+464, b+448)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	pS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(cZ)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = pS
	if uint32(base.I32_wrap_i64(cZ)) < 3 {
		goto ar
	}
	Fn10056(m, d)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = c + fA
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+3888)))
	pT = *(*float64)(unsafe.Add(a, uint32(bf)+3880))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mh
	Fn9881(m, b+4272, b+432, b+416)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	pU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+128)) = uint8(c1)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = pU
	if uint32(base.I32_wrap_i64(c1)) < 3 {
		goto as
	}
	Fn10056(m, d)
	a = m.M
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(bg)
	bh = c + bg
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+3904)))
	pV = *(*float64)(unsafe.Add(a, uint32(bh)+3896))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c2
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mi
	Fn9881(m, b+4272, b+400, b+384)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	pW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(c3)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = pW
	if uint32(base.I32_wrap_i64(c3)) < 3 {
		goto at
	}
	Fn10056(m, d)
	a = m.M
at:
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = c + fD
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+3920)))
	pX = *(*float64)(unsafe.Add(a, uint32(bi)+3912))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c4
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mj
	Fn9881(m, b+4272, b+368, b+352)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	pY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(f)+152)) = pY
	if uint32(base.I32_wrap_i64(c5)) < 3 {
		goto au
	}
	Fn10056(m, d)
	a = m.M
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(bj)
	bk = c + bj
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+3936)))
	pZ = *(*float64)(unsafe.Add(a, uint32(bk)+3928))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c6
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mk
	Fn9881(m, b+4272, b+336, b+320)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(c7)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = p0
	if uint32(base.I32_wrap_i64(c7)) < 3 {
		goto av
	}
	Fn10056(m, d)
	a = m.M
av:
	fG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fG == 0 {
		goto aw
	}
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c8
	c9 = 4692880210494750720
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c9
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	Fn9166(m, b+4368, b+304, 312776, b+288, 4475976, 1)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = Fn10113(m, e+4812, d)
	a = m.M
	da = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = da
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(fI)
	mn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	Fn9166(m, b+4272, b+272, 482552, b+256, 4476192, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mr
	fK = Fn10113(m, e+4813, d)
	a = m.M
	db = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = db
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(fK)
	ms = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	Fn9166(m, b+4272, b+240, 482576, b+224, 4476408, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mw
	fM = Fn10115(m, 539408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fM)
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mx
	Fn9552(m, b+4272, b+208)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mz
	fO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if fO == 0 {
		goto ax
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mD
	Fn9166(m, b+4272, b+192, 538408, b+176, 4476480, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mF
	bl = e + 8627
	bm = 0
	fQ = Fn10113(m, bl, bm)
	a = m.M
	fR = Fn10113(m, bl, bm)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(fR)
	dd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mG
	Fn10157(m, b+4272, b+160, 376, 4476552)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = df
	dg = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dh
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	Fn9136(m, b+4272, b+144, b+128, b+112, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = Fn10113(m, e+4814, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(fU)
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = di
	dj = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dj
	dk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mL
	Fn9430(m, b+4272, b+96, b+80, b+64)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if fW == 0 {
		goto ay
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mP
	Fn9166(m, b+4272, b+48, 539472, b+32, 4476696, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mT
	bn = 0
	fY = Fn10113(m, e+4815, bn)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fY)
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if fZ == bn {
		goto az
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mX
	Fn9166(m, b+4272, b+16, 539552, b, 4476768, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 == 0 {
		dl = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
		*(*int64)(unsafe.Add(a, uint32(l0))) = dl
		m.G0 = b + 6432
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(ac)
	goto d
az:
	Fn10017(m, 42, 96824)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(ad)+6)) = uint16(ae)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(af)+6)) = uint16(ag)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(ah)+6)) = uint16(ai)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(aj)+6)) = uint16(ak)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(am)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(ao)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(aq)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(ar)+6)) = uint16(as)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(at)+6)) = uint16(au)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(av)+6)) = uint16(aw)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(ay)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(aA)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(aB)+6)) = uint16(aC)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(aE)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(aF)+6)) = uint16(aG)
	goto I
L:
	*(*uint16)(unsafe.Add(a, uint32(aH)+6)) = uint16(aI)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(aJ)+6)) = uint16(aK)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(aL)+6)) = uint16(aM)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(aN)+6)) = uint16(aO)
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(aP)+6)) = uint16(aQ)
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(aR)+6)) = uint16(aS)
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(aT)+6)) = uint16(aU)
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(aV)+6)) = uint16(aW)
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(aX)+6)) = uint16(aY)
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(aZ)+6)) = uint16(a0)
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(a1)+6)) = uint16(a2)
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(a3)+6)) = uint16(a4)
	goto ai
ap:
	*(*uint16)(unsafe.Add(a, uint32(bb)+6)) = uint16(bc)
	goto aq
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eP, b, eQ, eR, z, eS, eT, eU, d, f, aO, aP, aQ, aR, x, aS int32
	var eV, eW, A, I, eX, j, aT, eY, eZ, e0, e1, e2, e3, e4, aU, aV int32
	var aW, aX, aY, e5, aZ, W, e6, k, a0, e7, e8, e9, X, fa, fb, fc int32
	var a1, a2, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, a3 int32
	var a4, fq, fr, Y, fs, ft, a5, a6, fu, fv, fw, fx, fy, fz, Z, a7 int32
	var a8, fA, fB, fC, a9, g, fD, fE, ba, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, bb, fR, bc, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, bd, be, f6, f7, f8, aa, q, f9, bf, ga int32
	var gb, gc, gd, ge, gf, bg, p, bh, bi, gg, gh, gi, gj, bj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, bk, bl, ab, bm, r, gG, bn, gH, gI, gJ, gK, gL, gM int32
	var bo, h, gN, gO, bp, gP, gQ, gR, gS, gT, gU, gV, ac, bq, ad, gW int32
	var gX, br, gY, bs, l, gZ, g0, bt, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, bu, bv, bw, e, hb, hc, hd, he, hf, bx, hg, hh, hi, hj int32
	var hk, B, C, s, hl, by, bz, ae, hm, hn, ho, hp, hq, hr, hs, ht int32
	var bA, af, hu, hv, hw, hx, hy, hz, bB, hA, hB, hC, hD, hE, bC, n int32
	var hF, hG, bD, hH, hI, hJ, hK, hL, bE, o, hM, hN, bF, hO, hP, J int32
	var K, bG, bH, hQ, hR int32
	var c, bI, y, bJ, bK, hS, hT, hU, hV, hW, hX, hY, hZ, h0, bL, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, bM, ia, ib, ic, id, ie, ig, ih int64
	var ii, bN, bO, bP, bQ, ij, ag, bR, bS, bT, bU, ik, ah, bV, bW, il int64
	var im, bX, bY, in, io, bZ, ip, b0, b1, iq, ir, is, it, t, iu, iv int64
	var u, b2, b3, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, b4, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, b5, iP, iQ, b6, b7, iR, iS, iT, iU int64
	var b8, iV, iW, iX, iY, b9, ca, cb, cc, cd, ce, iZ, i0, ai, i1, cf int64
	var i2, i3, i4, cg, ch, i5, i6, i7, i8, ci, cj, i9, ja, ck, jb, jc int64
	var cl, cm, aj, ak, cn, co, jd, je, jf, jg, jh, ji, cp, cq, jj, jk int64
	var jl, jm, cr, jn, jo, jp, cs, ct, al, am, jq, jr, js, jt, ju, jv int64
	var jw, jx, cu, cv, jy, jz, cw, jA, jB, cx, i, jC, jD, jE, jF, jG int64
	var cy, cz, jH, jI, L, jJ, cA, cB, an, ao, jK, jL, jM, jN, jO, jP int64
	var N, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, cC, j0, j1, cD, cE int64
	var ap, aq, j2, j3, j4, j5, j6, j7, cF, cG, ar, as, j8, j9, ka, kb int64
	var O, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, at, au, cH, cI, cJ int64
	var km, cK, cL, kn, ko, kp, kq, kr, ks, kt, cM, cN, cO, ku, kv, kw int64
	var cP, kx, ky, kz, kA, kB, kC, kD, kE, kF, cQ, cR, cS, cT, kG, kH int64
	var kI, kJ, D, kK, av, cU, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, kY, kZ, aw, cV, k0, k1, k2, k3, cW, cX, k4, k5, cY int64
	var k6, k7, k8, k9, ax, ay, cZ, c0, la, lb, c1, c2, lc, ld, c3, c4 int64
	var le, lf, lg, lh, li, lj, c5, c6, lk, ll, c7, c8, c9, lm, E, ln int64
	var lo, da, db, dc, dd, lp, lq, de, lr, ls, lt, lu, df, dg, dh, di int64
	var dj, dk, dl, lv, lw, dm, lx, ly, dn, lz, lA, lB, lC, lD, lE, lF int64
	var lG, lH, do, dp, lI, lJ, lK, lL, dq, lM, lN, lO, dr, ds, lP, lQ int64
	var lR, lS, lT, lU, dt, lV, lW, du, dv, lX, lY, lZ, l6, l7, l8, dw int64
	var dx, P, l9, ma, dy, mb, mc, md, me, mf, mg, mh, dz, mi, mj, mk int64
	var ml, mm, mn, mo, dA, dB, mp, mq, mr, ms, mt, mu, dC, dD, mv, dE int64
	var mw, mx, dF, dG, my, dH, mz, mA, dI, dJ, Q, mB, R, mC, mD, S int64
	var mE, mF, mG, mH, dK, mI, mJ, mK, mL, mM, dL, dM, mN, dN, mO, mP int64
	var mQ, dO, az, aA, dP, mR, mS, dQ, dR, aB, dS, T, v, aC, dT, dU int64
	var mT, mU, mV, mW, dV, dW, mX, mY, mZ, m0, m1, m2, dX, dY, m3, m4 int64
	var m5, m6, dZ, d0, m7, d1, m8, m9, na, nb, nc, aD, d2, d3, w, d4 int64
	var d5, nd, ne, nf, ng, d6, d7, nh, ni, nj, nk, d8, d9, nl, ea, nm int64
	var nn, no, np, nq, eb, nr, ns, ec, ed, nt, nu, ee, ef, eg, eh, nv int64
	var nw, nx, ny, nz, nA, nB, nC, ei, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, ej, ek, aE, aF, nO, nP, nQ, nR, nS, nT, nU, nV, el int64
	var nW, nX, nY, nZ, n0, em, n1, n2, n3, n4, n5 int64
	var n6, F, n7, n8, n9, en, eo, G, oa, ob, aG, oc, od, ep, eq, oe float64
	var er, es, et, eu, ev, ew, aH, of, ex, ey, ez, og, oh, oi, eA, eB float64
	var oj, eC, eD, ok, ol, om, on, aI, aJ, oo, eE, aK, op, eF, eG, oq float64
	var H, eH, eI, eJ, U, or, os, ot, ou, ov, eK, ow, eL, ox, oy, oz float64
	var oA, eM, aL, oB, eN, aM, aN, oC, V, oD, oE, oF, oG, oH, eO, oI float64
	var oJ, oK, oL, oM, oN, oO float64
	eP = m.G0
	b = eP - 6528
	m.G0 = b
	if 33030144 <= uint32(b+4432) {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(eQ-(b+4432)) < 131073 {
		goto s
	}
	Fn8678(m, b+4432)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	z = Fn10114(m, l1, 2)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eS != 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
X:
	eT = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eT != 0 {
		goto Y
	}
	bI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bI
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = y
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = y
	bK = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = y
	Fn9121(m, l5, b+3184, b+3168, b+3152)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	f = d + z
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(aO)
	aP = d + aO
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[74]))))
	n6 = *(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hY
	aQ = 2
	Fn9120(m, b+4320, aQ)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	aR = base.I32_trunc_sat_f64_u(F)
	x = d + aR
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = n7
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(hZ)
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = n8
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(h0)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aQ)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if aS != 0 {
		goto Z
	}
	eV = Fn10115(m, 593072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(eV)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bL
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = h3
	Fn9394(m, b+6512, b+3136, 2346936, b+3120)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
aa:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = h5
	A = b + 3872
	I = b + 3104
	eX = m.G0
	j = eX - 48
	m.G0 = j
	aT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aT == 6 {
		goto ab
	}
	if aT != 33 {
		goto ac
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = h7
	Fn8721(m, j+32, j+16)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = h9
	Fn8779(m, A, j)
	a = m.M
t:
	m.G0 = j + 48
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if 1 < uint64(bM+-1) {
		goto ad
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) == 1 {
		goto u
	}
v:
	Fn10017(m, 42, 243456)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
Z:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aS)
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	eY = *(*int32)(unsafe.Add(a, _consts[11]))
	n9 = *(*float64)(unsafe.Add(a, uint32(I)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+base.I32_trunc_sat_f64_u(n9))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[77]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(e0)>>4) & 1)
	goto t
ac:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto t
u:
	Fn9120(m, b+4304, 4)
	a = m.M
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = id
	Fn10157(m, b+4288, b+3072, 376, 4543512)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ii
	Fn9306(m, b+6512, b+3056, b+3040)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bO = bN + -1
	if 3 < uint64(bO) {
		goto c
	}
	switch base.I32_wrap_i64(bO) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ae
	}
	bP = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(bP) {
		goto af
	}
	bQ = bP
ag:
	ag = bQ
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ag
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto d
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ah
	}
	bT = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(bT) {
		goto ai
	}
	bU = bT
aj:
	ah = bU
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ah
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bW
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bW
	Fn9895(m, b+4416, b+3024, b+3008, b+2992, 2, b+3856)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = oa
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bX)
	if uint32(base.I32_wrap_i64(bX)) < 3 {
		goto ak
	}
	Fn10056(m, z)
	a = m.M
ak:
	aU = 0
	aV = Fn10106(m, aU, 2)
	a = m.M
	aW = d + aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bY == 0 {
		goto y
	}
	if bY != 7 {
		goto al
	}
	ob = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ob) == 0 {
		goto y
	}
al:
	in = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = io
am:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bZ
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ip
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b0
	b1 = bZ & 4294967295
	if b1 == 72 {
		goto an
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ir
	Fn9115(m, b+4368, b+2976)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = it
	Fn10116(m, b+2960)
	a = m.M
an:
	aG = base.F64_convert_i32_u(aV)
	oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	aZ = base.I32_trunc_sat_f64_u(oc)
	W = d + aZ
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	k = 0
z:
	if b1 != 72 {
		goto ao
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a0 <= k {
		goto e
	}
	if uint32(a0) <= uint32(k) {
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(e7) <= uint32(k) {
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+e8+k<<3)))
	if t == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(t) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = t
g:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mN
	if base.I32_wrap_i64(dM) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(aZ)
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mO
	Fn9424(m, b+6512, b+544, k)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mQ
aq:
	B = b + 4320
	C = k + 1
h:
	dO = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dO
	az = *(*int64)(unsafe.Add(a, uint32(B)+8))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = az
	eO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	s = base.I32_wrap_i64(az)
	if uint32(s+-80) < 12 {
		aC = aA
		goto A
	}
	dP = 0
	if s == 72 {
		T = dP
		goto B
	}
	if s == 195 {
		T = dP
		goto B
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mS
	Fn9115(m, b+6512, b+528)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dQ
	Fn10116(m, b+512)
	a = m.M
	oI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	by = base.I32_trunc_sat_f64_u(oI)
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	dS = aB & 4294967295
	if dS != 0 {
		goto C
	}
	if by != 0 {
		goto C
	}
	T = aB
B:
	if s != 72 {
		aC = T
		goto A
	}
	bz = base.I32_trunc_sat_f64_u(eO)
	ae = d + bz
	hm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hm == 0 {
		goto i
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if hn == 0 {
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+ho)))
	if v == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(v) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = v
j:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d0
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m7
	if base.I32_wrap_i64(d0) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(bz)
	d1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d1
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = m8
	Fn9424(m, b+6512, b+496, 0)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = na
as:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nc
	aD = T
D:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d2
	if s != 72 {
		goto at
	}
	bA = base.I32_trunc_sat_f64_u(eO)
	af = d + bA
	hu = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(hu) < 2 {
		goto k
	}
	hv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(hv) <= 1 {
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+hw)+8))
	if w == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(w) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
l:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d9
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nl
	if base.I32_wrap_i64(d9) != 0 {
		goto av
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(bA)
	ea = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ea
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nm
	Fn9424(m, b+4240, b+320, 1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
av:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = no
E:
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nq
	bB = 0
	eb = aD
aw:
	if eb != 0 {
		goto ax
	}
	if bB == 0 {
		goto ay
	}
ax:
	Fn10117(m)
	a = m.M
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ns
	Fn9116(m, b+6512, b+304)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	hB = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if hB == 0 {
		goto az
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ec
	Fn10157(m, b+4208, b+288, 111680, 4543584)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nu
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	Fn10157(m, b+4160, b+272, 593104, 4543656)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eg
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ny
	Fn9870(m, b+4128, b+256, b+240, b+224)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nA
	bC = 5
	Fn9120(m, b+4096, bC)
	a = m.M
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	n = d + base.I32_trunc_sat_f64_u(oJ)
	hF = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(hF)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681760093488807936
	oK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = oK
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 4693342142817370112
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(nB)
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 0
	hG = 707
	*(*uint16)(unsafe.Add(a, uint32(n)+18)) = uint16(hG)
	oL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = oL
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(nC)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if bD != 0 {
		goto aA
	}
	hH = Fn10115(m, 593176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(hH)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ei
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nF
	Fn9394(m, b+6512, b+208, 2347008, b+192)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
aB:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nL
	Fn9870(m, b+6512, b+176, b+160, b+144)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nN
	k = C
	goto z
ad:
	if bM == 0 {
		goto v
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ib
	e1 = Fn10003(m, b+3088)
	a = m.M
	if e1 == 0 {
		goto v
	}
	goto u
c:
	ag = bN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto w
ae:
	if base.F64_ge(G, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto c
	}
aC:
	ij = Fn9997(m, G)
	a = m.M
	ag = ij
	goto w
af:
	bQ = 9221120237041090560
	goto ag
d:
	ah = bR<<43 | base.I64_extend_i32_u(aR) | -2251799813685248
	goto x
ah:
	if base.F64_ge(F, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto d
	}
aD:
	ik = Fn9997(m, F)
	a = m.M
	ah = ik
	goto x
ai:
	bU = 9221120237041090560
	goto aj
y:
	aX = 0
	aY = Fn10106(m, aX, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aY))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(aY)
	goto am
f:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = dL
	goto g
e:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if iy != 0 {
		goto aE
	}
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(oe) == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	a = m.M
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iA
	Fn9116(m, b+6512, b+2912)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 0
	iB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iC
	Fn10157(m, b+4400, b+2896, 103928, 4543800)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iG
	Fn9881(m, b+3664, b+2880, b+2864)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(b4+-1) {
		goto aG
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) != 1 {
		goto m
	}
n:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b6
	b7 = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b7
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b6
	Fn9900(m, b+4064, b+2768, b+2752)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iU
	Fn3491(m, b+6512, b+2736)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	if 1 < uint64(b8+-1) {
		goto aH
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	ew = float64(0)
	if base.F64_gt(ev, ew)|base.F64_lt(ev, ew) == 1 {
		goto F
	}
b:
	a3 = 0
	a4 = Fn10106(m, a3, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+a4))) = a3
	aH = base.F64_convert_i32_u(a4)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aH
	fq = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(fq)
	Fn10056(m, z)
	a = m.M
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cd
	ce = 4683884624831578112
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ce
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ce
	Fn9900(m, b+6512, b+2672, b+2656)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ai
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = i1
	if ai == 0 {
		goto G
	}
	if ai != 7 {
		goto aI
	}
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if base.I32_trunc_sat_f64_u(of) == 0 {
		goto G
	}
aI:
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	fs = Fn10113(m, Y+7450, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(fs)
	cf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cf
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = i4
	Fn9892(m, b+6512, b+2640, b+2624)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	a5 = 0
	a6 = Fn10106(m, a5, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+a6))) = a5
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cg
	ch = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ch
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = i5
	Fn9900(m, b+4048, b+2608, b+2592)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i8
	Fn10157(m, b+6512, b+2576, 101728, 4610040)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ci
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ja
	Fn9881(m, b+3584, b+2560, b+2544)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(ck+-1) {
		goto aJ
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ey = float64(0)
	if base.F64_gt(ex, ey)|base.F64_lt(ex, ey) == 1 {
		goto H
	}
I:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jx
	Fn10157(m, b+6512, b+2288, 98624, 4610256)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cu
	jy = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jz
	Fn9881(m, b+3520, b+2272, b+2256)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(cw+-1) {
		goto aK
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto J
	}
K:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kl
	Fn10157(m, b+6512, b+1776, 262976, 4640064)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = at
	Fn10157(m, b+6512, b+1760, 593312, 4640136)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(bd)
	be = d + bd
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(be)+1104)))
	ol = *(*float64)(unsafe.Add(a, uint32(be)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cJ
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = km
	Fn10157(m, b+6512, b+1744, 465008, 4640208)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	kn = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ko
	Fn10157(m, b+4224, b+1728, 97528, 4640280)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if kp&4294967167 != 67 {
		goto aL
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = kr
aM:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cN
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = 4693579225012109312
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 4681425292198150144
	aa = 3
	Fn10143(m, b+4192, aa, b+3360)
	a = m.M
	Fn9120(m, b+6512, aa)
	a = m.M
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = kv
	om = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	q = d + base.I32_trunc_sat_f64_u(om)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4693578881414725632
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4693351213788299264
	f9 = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(f9)
	on = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = on
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(kw)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aa)
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if bf != 0 {
		goto aN
	}
	ga = Fn10115(m, 620808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(ga)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cP
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kz
	Fn9394(m, b+6512, b+1696, 2377176, b+1680)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
aO:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kF
	Fn9870(m, b+6512, b+1664, b+1648, b+1632)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cQ
	Fn10157(m, b+6512, b+1616, 593496, 4640352)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cS
	kG = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kH
	Fn10157(m, b+4112, b+1600, 214592, 4640424)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kJ
	Fn10157(m, b+6512, b+1584, 128032, 4640496)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = D
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = kK
	if D == 0 {
		goto aP
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if D != 7 {
		av = D
		aJ = aI
		goto L
	}
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		av = D
		aJ = aI
		goto L
	}
aP:
	av = 7
	aJ = float64(0)
L:
	bg = 3
	Fn9120(m, b+4000, bg)
	a = m.M
	oo = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	p = d + base.I32_trunc_sat_f64_u(oo)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(av)
	bh = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = 4693580255804260352
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bg)
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	if bi != 0 {
		goto aQ
	}
	gg = Fn10115(m, 620896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(gg)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cU
	kL = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kN
	Fn9394(m, b+6512, b+1568, 2377248, b+1552)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
aR:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kT
	Fn9870(m, b+3984, b+1536, b+1520, b+1504)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kZ
	Fn9870(m, b+6512, b+1488, b+1472, b+1456)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
aS:
	bj = 72
	eE = base.F64_convert_i32_u(a6)
aT:
	aK = float64(0)
	aw = 7
	cV = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if cV == 0 {
		E = aw
		H = aK
		goto o
	}
	if cV != 7 {
		goto aU
	}
	op = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	if base.I32_trunc_sat_f64_u(op) == 0 {
		E = aw
		H = aK
		goto o
	}
aU:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k1
	Fn8216(m, b+3968, gk, b+1440)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k3
	Fn10157(m, b+6512, b+1424, 596896, 4641360)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cW
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = k5
	Fn9881(m, b+3312, b+1408, b+1392)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cY+-1) {
		goto aV
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto M
	}
N:
	li = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lj
	Fn10157(m, b+6512, b+1232, 220952, 4641648)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ll
	Fn9881(m, b+6512, b+1216, b+1200)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c7
	Fn10157(m, b+6512, b+1184, 3152, 4641720)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c9
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lm
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	E = c9
	H = oq
o:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lo
	Fn10157(m, b+6512, b+1168, 262976, 4641792)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = da
	Fn10157(m, b+6512, b+1152, 609056, 4641864)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dc
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lq
	Fn9881(m, b+3296, b+1136, b+1120)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(de+-1) {
		goto aW
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto O
	}
P:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dh
	Fn10157(m, b+6512, b+1056, 613808, 4642008)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dk
	dl = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dl
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	eJ = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eJ
	bl = d + bk
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[84]))))
	U = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[85])))
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = U
	dm = base.I64_extend_i32_u(ab) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dm
	bm = 3
	Fn9120(m, b+6512, bm)
	a = m.M
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ly
	or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	r = d + base.I32_trunc_sat_f64_u(or)
	gG = 195
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(gG)
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = U
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if bn != 0 {
		goto aX
	}
	gH = Fn10115(m, 621392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(gH)
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dn
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lB
	Fn9394(m, b+6512, b+1040, 2377680, b+1024)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
aY:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lF
	Fn6919(m, b+6512, gJ, b+1008, b+992)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lH
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = do
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dp
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dp
	Fn3492(m, b+4224, gL, b+976)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bo = 6
	Fn9120(m, b+6512, bo)
	a = m.M
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lJ
	os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	h = d + base.I32_trunc_sat_f64_u(os)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693584860009201664
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4663002425118949376
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = U
	gN = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(gN)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ab)
	ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = ot
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(lK)
	ou = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ou
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(lL)
	gO = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(gO)
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	if bp != 0 {
		goto aZ
	}
	gP = Fn10115(m, 621432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(gP)
	dq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dq
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lO
	Fn9394(m, b+6512, b+960, 2377752, b+944)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
a0:
	dr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dr
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ds
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dr
	Fn9876(m, b+6512, b+928, b+912, b+896, b+880)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = aH
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if dt == 0 {
		goto a1
	}
	if dt != 7 {
		goto Q
	}
	ov = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ov) != 0 {
		goto Q
	}
a1:
	lV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lW
	Fn10157(m, b+6512, b+864, 621496, 4642080)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = du
a2:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = l8
	Fn10157(m, b+6512, b+848, 214592, 4642296)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	Fn10157(m, b+6512, b+832, 128032, 4642368)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = P
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l9
	if P == 0 {
		goto R
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if P != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(eK) == 0 {
		goto R
	}
a3:
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = gV
	eL = eK
	dy = P
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eL
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mc
	Fn10157(m, b+6512, b+816, 621792, 4642224)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mg
	Fn2987(m, b+6496, ad, b+800, b+784)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	br = d + ad
	oy = *(*float64)(unsafe.Add(a, uint32(br)+uint32(_consts[85])))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[84]))))
	bs = 5
	Fn9120(m, b+3216, bs)
	a = m.M
	oz = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	l = d + base.I32_trunc_sat_f64_u(oz)
	gZ = 49922
	*(*uint16)(unsafe.Add(a, uint32(l)+18)) = uint16(gZ)
	g0 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(g0)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(mh)
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(gY)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = ox
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = oy
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	if bt != 0 {
		goto a5
	}
	g1 = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(g1)
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dz
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mk
	Fn9394(m, b+6480, b+768, 2378112, b+752)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
a6:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mo
	Fn10157(m, b+6512, b+736, 427440, 4642440)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dA
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mq
	Fn9881(m, b+6512, b+720, b+704)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aG
	mt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mu
	Fn10157(m, b+6512, b+688, 214592, 4642512)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dC
	Fn10157(m, b+6512, b+672, 135192, 4642584)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mv
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	oA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(oA) == 1 {
		goto a7
	}
	eM = float64(0)
a8:
	if base.I32_wrap_i64(dE) == 2 {
		goto a9
	}
	aL = float64(0)
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aL
	mw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mx
	Fn10157(m, b+6512, b+656, 214592, 4642656)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dF
	Fn10157(m, b+6512, b+640, 135208, 4642728)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = my
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 2
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.I32_trunc_sat_f64_u(oB) == 1 {
		goto bb
	}
	eN = float64(0)
bc:
	if base.I32_wrap_i64(dH) == 2 {
		goto bd
	}
	aM = float64(0)
be:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aM
	mz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mA
	Fn10157(m, b+6512, b+624, 214592, 4642800)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dI
	Fn10157(m, b+6512, b+608, 128032, 4642872)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	if Q == 0 {
		goto bf
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if Q != 7 {
		V = aN
		R = Q
		goto S
	}
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		V = aN
		R = Q
		goto S
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 37
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(bu)
	bv = d + bu
	mB = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[84]))))
	oC = *(*float64)(unsafe.Add(a, uint32(bv)+uint32(_consts[85])))
	V = oC
	R = mB
S:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = V
	mC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mD
	bw = 15
	Fn9120(m, b+3952, bw)
	a = m.M
	oD = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	e = d + base.I32_trunc_sat_f64_u(oD)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aH
	hb = 18439
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(hb)
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = oE
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(mE)
	hc = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(hc)
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = oF
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(mF)
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = oG
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = aG
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(mG)
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = aL
	hd = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(hd)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = aM
	*(*float64)(unsafe.Add(a, uint32(e)+112)) = V
	he = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(he)
	*(*uint8)(unsafe.Add(a, uint32(e)+90)) = uint8(R)
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	*(*float64)(unsafe.Add(a, uint32(e)+120)) = oH
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	hf = 1799
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(hf)
	*(*uint8)(unsafe.Add(a, uint32(e)+91)) = uint8(mH)
	*(*uint8)(unsafe.Add(a, uint32(e)+94)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = S
	*(*float64)(unsafe.Add(a, uint32(e)+144)) = eE
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if bx != 0 {
		goto bg
	}
	hg = Fn10115(m, 621936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(hg)
	dK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dK
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mK
	Fn9394(m, b+6512, b+592, 2378184, b+576)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
bh:
	hi = *(*int32)(unsafe.Add(a, uint32(f)))
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mM
	Fn5616(m, l0, hi, b+560)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
bi:
	m.G0 = b + 6528
	return
ao:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iv
	Fn9207(m, b+4256, b+2944)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	X = d + base.I32_trunc_sat_f64_u(od)
	fa = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(fa) < 3 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(fb) <= 2 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+fc)+16))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = u
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if 1 < uint64(b3+-1) {
		goto bk
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) != 1 {
		B = b + 4256
		C = k
		goto h
	}
	goto e
ap:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
p:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b2
	goto q
bj:
	if u&4398046511104 != 0 {
		a1 = b + 3824
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
bk:
	a2 = b + 4256
	if b3 == 0 {
		B = a2
		C = k
		goto h
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ix
	fd = Fn10003(m, b+2928)
	a = m.M
	if fd == 0 {
		B = a2
		C = k
		goto h
	}
	goto e
m:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iK
	Fn10157(m, b+4384, b+2832, 103960, 4543872)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iO
	Fn9881(m, b+3648, b+2816, b+2800)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if 1 < uint64(b5+-1) {
		goto bl
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	eu = float64(0)
	if base.F64_gt(et, eu)|base.F64_lt(et, eu) == 1 {
		goto n
	}
	goto b
aG:
	if b4 == 0 {
		goto m
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iI
	fh = Fn10003(m, b+2848)
	a = m.M
	if fh != 0 {
		goto n
	}
	goto m
bl:
	if b5 == 0 {
		goto b
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iQ
	fk = Fn10003(m, b+2784)
	a = m.M
	if fk == 0 {
		goto b
	}
	goto n
F:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iY
	Fn10157(m, b+6512, b+2704, 214592, 4544016)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b9
	Fn10157(m, b+6512, b+2688, 368, 4544088)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cb
	goto b
aH:
	if b8 == 0 {
		goto b
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iW
	fn = Fn10003(m, b+2720)
	a = m.M
	if fn == 0 {
		goto b
	}
	goto F
G:
	Fn10017(m, 42, 97192)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cl
	Fn10157(m, b+6512, b+2512, 597888, 4610112)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ak
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cn
	co = 4684135863238524928
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aj
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = je
	Fn9870(m, b+4032, b+2496, b+2480, b+2464)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(Z)
	a7 = d + Z
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[84]))))
	ez = *(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ez
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(a8) & 255
	Fn3494(m, b+4352, Z, b+2448, b+2432)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cq
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cq
	Fn3492(m, b+4336, fB, b+2416)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	a9 = 6
	Fn9120(m, b+6512, a9)
	a = m.M
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jk
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	g = d + base.I32_trunc_sat_f64_u(og)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693517171324616704
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4663002425118949376
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ez
	fD = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fD)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(a8)
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = oh
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(jl)
	oi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = oi
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(jm)
	fE = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	if ba != 0 {
		goto bm
	}
	fF = Fn10115(m, 613544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(fF)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cr
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jp
	Fn9394(m, b+6512, b+2400, 2370120, b+2384)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
bn:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cs
	Fn10157(m, b+6512, b+2368, 599336, 4610184)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = al
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jv
	Fn9876(m, b+6512, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto aS
aJ:
	if ck == 0 {
		goto I
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jc
	fx = Fn10003(m, b+2528)
	a = m.M
	if fx == 0 {
		goto I
	}
	goto H
bm:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ba)
	goto bn
J:
	fN = Fn10113(m, Y+7452, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(fN)
	cx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cx
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = i
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i
	Fn7140(m, b+6512, b+2224, fO, b+2208, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cy = 4683776322936242176
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cz
	jH = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jI
	Fn9900(m, b+6512, b+2128, b+2112)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = L
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jJ
	if L == 0 {
		goto T
	}
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	bb = base.I32_trunc_sat_f64_u(oj)
	if L != 7 {
		goto bo
	}
	if bb == 0 {
		goto T
	}
bo:
	fR = Fn10113(m, Y+7451, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(fR)
	bc = base.I32_wrap_i64(L)
	if bc == 81 {
		goto bp
	}
	if bc != 72 {
		goto bq
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d+bb)+12))
	if fS == 0 {
		goto br
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cA
	Fn10157(m, b+6512, b+1952, 97256, 4639920)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = an
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = jN
	Fn9870(m, b+6512, b+1936, b+1920, b+1904)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jP
bs:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jX
U:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))))
	ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	bj = f3
	eE = ok
	goto aT
aK:
	if cw == 0 {
		goto K
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jB
	fM = Fn10003(m, b+2240)
	a = m.M
	if fM == 0 {
		goto K
	}
	goto J
V:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kj
	goto U
r:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = O
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = O
	Fn9106(m, b+6512, b+2000, b+1984, b+1968)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kh
	goto V
T:
	Fn10017(m, 42, 97192)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cF
	Fn10157(m, b+6512, b+1840, 97256, 6266616)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ar
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kb
	Fn9870(m, b+4336, b+1824, b+1808, b+1792)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto U
bp:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jZ
	Fn8778(m, b+3424, b+2096)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 1 < uint64(cC+-1) {
		goto bt
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto W
	}
	goto r
br:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = N
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = N
	Fn8733(m, b+6512, b+1888, b+1872, b+1856)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jV
	goto bs
W:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cD
	Fn10157(m, b+6512, b+2064, 97256, 4639992)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ap
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j5
	Fn9870(m, b+6512, b+2048, b+2032, b+2016)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j7
	goto V
bt:
	if cC == 0 {
		goto r
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = j1
	fW = Fn10003(m, b+2080)
	a = m.M
	if fW == 0 {
		goto r
	}
	goto W
aL:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kt
	Fn9072(m, b+6512, b+1712)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto aM
aN:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bf)
	goto aO
aQ:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(bi)
	goto aR
M:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = k9
	Fn10157(m, b+6512, b+1360, 262976, 4641432)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ax
	Fn10157(m, b+6512, b+1344, 221328, 4641504)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cZ
	la = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lb
	Fn10157(m, b+6512, b+1328, 596912, 4641576)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c1
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ld
	Fn9881(m, b+6512, b+1312, b+1296)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c4
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c3
	Fn9870(m, b+6512, b+1280, b+1264, b+1248)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	E = aw
	H = aK
	goto o
aV:
	if cY == 0 {
		goto N
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = k7
	gp = Fn10003(m, b+1376)
	a = m.M
	if gp == 0 {
		goto N
	}
	goto M
O:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lu
	Fn10157(m, b+6512, b+1088, 262976, 4641936)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dg
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dg
	Fn5617(m, l0, gD, b+1072)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto bi
aW:
	if de == 0 {
		goto P
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ls
	gB = Fn10003(m, b+1104)
	a = m.M
	if gB == 0 {
		goto P
	}
	goto O
aX:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bn)
	goto aY
aZ:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bp)
	goto a0
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4693585959520829440
	goto a2
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(ac)
	bq = d + ac
	ma = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[84]))))
	ow = *(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	ad = ac
	eL = ow
	dy = ma
	goto a4
a5:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bt)
	goto a6
a7:
	eM = float64(1)
	goto a8
a9:
	aL = eM
	goto ba
bb:
	eN = float64(1)
	goto bc
bd:
	aM = eN
	goto be
bg:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bx)
	goto bh
i:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = dZ
	goto j
C:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = m2
	Fn9207(m, b+6512, b+480)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dX
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = m4
	Fn9207(m, b+6512, b+464)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = m6
	bB = base.B2i32(dS == 0) | base.B2i32(by != 0)
	eb = aB
	goto aw
A:
	if s&-129 != 67 {
		goto bu
	}
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dT
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dU
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dU
	Fn9060(m, b+6512, b+416, b+400)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mW
	aD = aC
	goto D
ar:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto j
bu:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	Fn9878(m, b+6512, b+448, b+432)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = m0
	aD = aC
	goto D
k:
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d8
	goto l
at:
	if s&-129 != 67 {
		goto bv
	}
	d4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = d4
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d5
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	Fn9060(m, b+6512, b+352, b+336)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ng
	goto E
au:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto l
bv:
	d6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d6
	d7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d7
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d7
	Fn9878(m, b+6512, b+384, b+368)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nk
	goto E
az:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ej
	Fn10157(m, b+6512, b+128, 593104, 4543728)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nR
	Fn9870(m, b+4176, b+112, b+96, b+80)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = nT
	bE = 5
	Fn9120(m, b+4144, bE)
	a = m.M
	oM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	o = d + base.I32_trunc_sat_f64_u(oM)
	hM = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(hM)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4681760093488807936
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = oN
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = 4693342142817370112
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(nU)
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = 0
	hN = 707
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(hN)
	oO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(o)+56)) = oO
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(nV)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	if bF != 0 {
		goto bw
	}
	hO = Fn10115(m, 593232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(hO)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = el
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nY
	Fn9394(m, b+6512, b+64, 2347080, b+48)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
bx:
	J = Fn10049(m, e6, 72)
	a = m.M
	K = d + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	bG = 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + bG
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n0
	Fn10109(m, J, bH, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(J)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b))) = n3
	Fn9301(m, b+6512, b+bG, b)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = n5
	k = C
	goto z
aA:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bD)
	goto aB
bw:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(bF)
	goto bx
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dq, b, dr, ds, ba, dt, du, dv, bb, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, d, e, dJ, ab, dK, dL, dM, dN, dO, n int32
	var g, ac, dP, dQ, dR, dS, dT, bc, o, bd, av, dU, dV, dW, dX, dY int32
	var dZ, d0, be, ad, ae, d1, d2, d3, d4, d5, bf, p, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, bg, ee, ef, eg, eh, ei, ej, ek, el, em, en, bh int32
	var q, bi, aw, eo, ep, eq, er, es, et, eu, af, ev, ew, ex, ey, ez int32
	var bj, r, bk, ax, eA, eB, eC, eD, eE, eF, eG, f, eH, eI, eJ, ay int32
	var bl, bm, eK, bn, s, bo, az, eL, eM, eN, eO, eP, eQ, aA, bp, t int32
	var bq, aB, eR, eS, eT, eU, eV, eW, eX, aC, br, u, bs, aD, eY, eZ int32
	var e0, e1, e2, e3, e4, bt, bu, v, bv, aE, e5, e6, e7, e8, e9, fa int32
	var fb, bw, bx, w, by, aF, fc, fd, fe, ff, fg, fh, fi, fj, bz, bA int32
	var fk, aG, fl, bB, ag, fm, fn, fo, bC, ah, bD, bE, aH, fp, fq, U int32
	var bF, bG, fr, fs, ft, bH, bI, bJ, bK, bL, fu, bM, bN, fv, fw, V int32
	var fx, fy, fz, fA, bO, bP, aI, ai, fB, fC, fD, fE, x, bQ, fF, aj int32
	var bR, aJ, bS, y, bT, aK, fG, fH, fI, fJ, fK, fL, fM, bU, bV, aL int32
	var ak, fN, fO, fP, fQ, z, bW, fR, al, bX, aM, bY, A, bZ, aN, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, b0, b1, aO, am, f0, f1, f2, f3, B int32
	var b2, f4, an, b3, f5, f6, f7, f8, ao, ap, b4, b5, f9, ga, gb int32
	var c, aq, gc, gd, ge, gf, gg, b6, b7, gh, gi, gj, gk, ar, gl, gm int64
	var gn, gp, gq, gr, gs, b8, gt, gu, gv, gw, gx, gy, aP, aQ, gz, gA int64
	var gB, gC, gD, gE, gF, gG, b9, ca, gH, gI, gJ, gK, as, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, C, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, cb, aR, hm, cc, hn, cd, ho, ce, aS, hp, hq, hr, aT int64
	var hs, ht, hu, hv, hw, D, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, cf, cg, hP, ch, hQ, hR, hS, hT int64
	var hU, aU, hV, hW, ci, cj, aV, aW, ck, hX, hY, hZ, h0, h1, cl, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, cm, ib, ic, cn, co, aX, aY, cp int64
	var id, ie, ig, ih, ii, cq, cr, cs, ct, cu, ij, ik, il, im, in, cv int64
	var io, ip, iq, ir, is, it, iu, E, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, cw, aZ, iI, cx, iJ, iK, cy, a0, cz, a1, at int64
	var W, iL, iM, iN, a2, iO, iP, iQ, iR, iS, F, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, cA, cB, jb int64
	var cC, jc, jd, je, cD, jf, jg, jh, a3, ji, jj, jk, jl, jm, jn, jo int64
	var G, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, cE, cF, jB int64
	var cG, jC, jD, jE, jF, jG, jH, jI, H, jJ, jK, jL, jM, jN, jO, jP int64
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, cH, cI, j1, cJ, j2 int64
	var j3, j4, j5, j6, j7, j8, I, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, kn, ko, kp, kq, cK, cL, kr, cM, ks, kt, ku int64
	var kv, kw, kx, ky, kz, J, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, cN, cO, kT, cP, kU, kV, kW int64
	var kX, kY, cQ, kZ, k0, K, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int64
	var lb, lc, ld, le, lf, lg, lh, li, lj, cR, cS, lk, cT, ll, lm, ln int64
	var lo, lp, a4, lq, lr, ls, lt, lu, lv, lw, cU, lx, ly, lz, lA, lB int64
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int64
	var lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, cV int64
	var cW, cX, cY, cZ, c0, mb, mc, L, md, me, mf, mg, mh, mi, mj, mk int64
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, N, mx, my, mz int64
	var mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, c1, c2, mN int64
	var mO, mP, mQ, c3, mR, mS, mT, mU, mV, c4, mW, mX, mY, mZ, m0, m1 int64
	var m2, c5, c6, m3, c7, m4, m5, m6, m7, m8, a5, m9, na, nb, nc, nd int64
	var ne, nf, c8, c9, ng, da, nh, ni, nj, nk, nl, db, nm, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, au int64
	var nw, nx, dc, dd, ny, l, h, nz, nA, nB, i, nC, nD, nE, nF, nG float64
	var a6, j, nH, a7, nI, nJ, de, df, nK, nL, dg, dh, nM, nN, nO, nP float64
	var nQ, nR, di, k, nS, nT, a8, nU, nV, nW, dj, dk, dl, O, nX, nY float64
	var P, nZ, Q, n0, X, n1, Y, n2, dm, dn, n3, Z, R, aa, n4, n5 float64
	var do, a9, dp, n6, S, n7, T, n8, n9 float64
	_, _, _, _, _ = dK, dP, d1, ev, eH
	dq = m.G0
	b = dq - 5248
	m.G0 = b
	if 33030144 <= uint32(b+3184) {
		goto V
	}
	dr = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(dr-(b+3184)) < 131073 {
		goto V
	}
	Fn8678(m, b+3184)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
V:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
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
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aq
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gc
	if aq == c {
		goto W
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	ba = base.I32_trunc_sat_f64_u(nw)
	if aq != 7 {
		goto aM
	}
	if ba == 0 {
		goto W
	}
aM:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	dv = Fn10113(m, du+2830, dt)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(dv)
	bb = base.I32_wrap_i64(aq)
	if bb == 81 {
		goto aN
	}
	if bb != 72 {
		goto aO
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+ba)+12))
	if dy == dw {
		goto aP
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gg
	Fn10157(m, b+3104, b+2416, 97256, 3756264)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b6
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gh
	Fn9870(m, b+5232, b+2400, b+2384, b+2368)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
aQ:
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gq
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = nx
X:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gR
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = d + l1
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	l = base.F64_convert_i32_u(l1)
	h = float64(0)
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dK = base.B2i32(ab != 72)
	if ab != 72 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	nz = *(*float64)(unsafe.Add(a, uint32(l2)))
	dL = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nz))))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(dL)
aT:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if gU != 1 {
		goto Y
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if gV != 1 {
		goto Y
	}
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_lt(nA, nB) == 0 {
		goto Z
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = h
	if ab != 72 {
		goto aV
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	q = base.I32_trunc_sat_f64_u(h)
aW:
	if 2147483646 < uint32(q) {
		goto ab
	}
	if base.F64_ne(h, base.F64_convert_i32_u(q)) != 0 {
		goto ab
	}
	nP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = base.I32_trunc_sat_f64_u(nP)
	aw = d + bi
	eo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(eo) <= uint32(q) {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(ep) <= uint32(q) {
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	E = *(*int64)(unsafe.Add(a, uint32(d+eq+q<<3)))
	if E == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(E) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aZ
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iI
	if base.I32_wrap_i64(aZ) != 0 {
		cy = aZ
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(bi)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cx
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iJ
	Fn9424(m, b+3120, b+1472, q)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	cy = iK
aY:
	nR = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	a0 = cy
	di = nR
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = di
	cz = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cz) {
		goto a0
	}
	a1 = cz
a1:
	if a1 == 0 {
		goto a2
	}
	at = a1
a3:
	W = a0
	k = float64(0)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = k
	af = base.I32_wrap_i64(W)
	ev = base.B2i32(af != 72)
	if af != 72 {
		goto a5
	}
	nS = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ew = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nS))))
	a2 = 1
	a8 = base.F64_convert_i32_u(ew)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = a8
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if iO != 1 {
		goto ac
	}
	if a2 != 1 {
		goto ac
	}
	nU = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_lt(nU, a8) != 0 {
		goto ad
	}
a7:
	h = base.F64_add(h, float64(1))
	goto aR
a:
	return
ae:
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gP
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ny
	goto X
h:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = as
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = as
	Fn9106(m, b+5232, b+2464, b+2448, b+2432)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto ae
W:
	Fn10017(m, 42, 97192)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gG
	Fn10157(m, b+3024, b+2304, 97256, 6216072)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ca
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gH
	Fn9870(m, b+3136, b+2288, b+2272, b+2256)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto X
aN:
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gs
	Fn8778(m, b+2816, b+2560)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if 1 < uint64(b8+-1) {
		goto a8
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto af
	}
	goto h
aP:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ar
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ar
	Fn8733(m, b+5232, b+2352, b+2336, b+2320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aQ
af:
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gy
	Fn10157(m, b+5232, b+2528, 97256, 3756336)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aP
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gC
	Fn9870(m, b+5232, b+2512, b+2496, b+2480)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto ae
a8:
	if b8 == 0 {
		goto h
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gu
	dC = Fn10003(m, b+2544)
	a = m.M
	if dC == 0 {
		goto h
	}
	goto af
aS:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gT
	Fn9872(m, b+3152, b+2240)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aT
Z:
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	g = n + l1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dP = base.B2i32(ac != 72)
	i = float64(0)
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = i
	if ac != 72 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	nC = *(*float64)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(nC))))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(dQ)
bb:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if g4 != 1 {
		goto bc
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_lt(i, nD) != 0 {
		goto ag
	}
bd:
	m.G0 = b + 5248
	return
Y:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gZ
	dN = Fn10149(m, b+2224, b+2208)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == -1 {
		goto aU
	}
	goto Z
ba:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g1
	Fn9872(m, b+5232, b+2192)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g3
	goto bb
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = i
	if ac != 72 {
		goto be
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	o = base.I32_trunc_sat_f64_u(i)
bf:
	if 2147483646 < uint32(o) {
		goto ai
	}
	if base.F64_ne(i, base.F64_convert_i32_u(o)) != 0 {
		goto ai
	}
	nE = *(*float64)(unsafe.Add(a, uint32(l0)))
	bd = base.I32_trunc_sat_f64_u(nE)
	av = n + bd
	dU = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(dU) <= uint32(o) {
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(dV) <= uint32(o) {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	C = *(*int64)(unsafe.Add(a, uint32(n+dW+o<<3)))
	if C == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(C) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = C
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aR
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hm
	if base.I32_wrap_i64(aR) != 0 {
		ce = aR
		goto bh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(bd)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cc
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hn
	Fn9424(m, b+5232, b+2048, o)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cd
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ho
	ce = cd
bh:
	nG = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	aS = ce
	a6 = nG
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = a6
	be = base.I32_trunc_sat_f64_u(a6)
	ad = n + be
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aS
	ae = base.I32_wrap_i64(aS)
	j = float64(0)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = j
	d1 = base.B2i32(ae != 72)
	if ae != 72 {
		goto bk
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aT = 1
	a7 = base.F64_convert_i32_u(d2)
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = a7
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if hs != 1 {
		goto aj
	}
	if aT != 1 {
		goto aj
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_lt(nI, a7) != 0 {
		goto ak
	}
bm:
	i = base.F64_add(i, float64(1))
	goto a9
bc:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g8
	dS = Fn10149(m, b+2176, b+2160)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != -1 {
		goto bd
	}
	goto ag
i:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cb
	goto j
k:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	aS = hl
	a6 = nF
	goto bi
be:
	if ac&-129 != 67 {
		goto bn
	}
	hd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hg
	Fn9060(m, b+5232, b+2112, b+2096)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto k
ah:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bo
	}
	bc = 0
bp:
	o = bc
	goto bf
bo:
	bc = -1
	goto bp
ai:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hc
	Fn9878(m, b+5232, b+2080, b+2064)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto k
bg:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto j
bn:
	hh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hk
	Fn9878(m, b+5232, b+2144, b+2128)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto k
bk:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hq
	Fn9872(m, b+5232, b+2032)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	aT = hr
	a7 = nH
	goto bl
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = j
	if ae != 72 {
		goto bq
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto al
	}
	p = base.I32_trunc_sat_f64_u(j)
br:
	if 2147483646 < uint32(p) {
		goto am
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto am
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(d6) <= uint32(p) {
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(d7) <= uint32(p) {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	D = *(*int64)(unsafe.Add(a, uint32(n+d8+p<<3)))
	if D == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(D) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = D
m:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cg
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hP
	if base.I32_wrap_i64(cg) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(be)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ch
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hQ
	Fn9424(m, b+5232, b+1888, p)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hS
bt:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hU
n:
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(aU+-1) {
		goto bu
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto an
	}
b:
	j = base.F64_add(j, float64(1))
	goto bj
aj:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hw
	d4 = Fn10149(m, b+2016, b+2000)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != -1 {
		goto bm
	}
	goto ak
l:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cf
	goto m
bq:
	if ae&-129 != 67 {
		goto bv
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hG
	Fn9060(m, b+5232, b+1952, b+1936)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hI
	goto n
al:
	if base.F64_gt(j, float64(0)) != 0 {
		goto bw
	}
	bf = 0
bx:
	p = bf
	goto br
bw:
	bf = -1
	goto bx
am:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hA
	Fn9878(m, b+5232, b+1920, b+1904)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hC
	goto n
bs:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto m
bv:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hM
	Fn9878(m, b+5232, b+1984, b+1968)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hO
	goto n
an:
	bg = base.I32_wrap_i64(aU)
	if bg == 81 {
		goto by
	}
	if bg != 72 {
		goto bz
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(nJ))+12))
	if ee == 0 {
		goto bA
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ci
	Fn10157(m, b+5232, b+1728, 435952, 3756480)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aV
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	nK = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ck
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hZ
	Fn9870(m, b+5232, b+1712, b+1696, b+1680)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = h1
bB:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = h8
	goto b
bu:
	if aU == 0 {
		goto b
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hW
	ed = Fn10003(m, b+1872)
	a = m.M
	if ed == 0 {
		goto b
	}
	goto an
ao:
	it = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iu
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = l
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	nO = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cv
	io = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cv
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iq
	Fn9055(m, b+5232, b+1760, b+1744)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = is
	goto ao
bz:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cq
	Fn10157(m, b+5232, b+1632, 435952, 6216216)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ct
	nN = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = nN
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cs
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cu
	il = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = il
	Fn9870(m, b+5232, b+1616, b+1600, b+1584)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = in
	goto b
by:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ia
	Fn8778(m, b+2576, b+1856)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(cm+-1) {
		goto bC
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto ap
	}
	goto o
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = l
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	nL = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cl
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cl
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h4
	Fn8739(m, b+5232, b+1664, b+1648)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = h6
	goto bB
ap:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cn
	Fn10157(m, b+5232, b+1824, 435952, 3756552)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aX
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	nM = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cp
	id = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ig
	Fn9870(m, b+5232, b+1808, b+1792, b+1776)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ii
	goto ao
bC:
	if cm == 0 {
		goto o
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ic
	ei = Fn10003(m, b+1840)
	a = m.M
	if ei == 0 {
		goto o
	}
	goto ap
f:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cw
	goto g
p:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	a0 = iH
	di = nQ
	goto aZ
aV:
	if ab&-129 != 67 {
		goto bD
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iC
	Fn9060(m, b+5232, b+1536, b+1520)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto p
aa:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bE
	}
	bh = 0
bF:
	q = bh
	goto aW
bE:
	bh = -1
	goto bF
ab:
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iy
	Fn9878(m, b+5232, b+1504, b+1488)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto p
aX:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto g
bD:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iG
	Fn9878(m, b+5232, b+1568, b+1552)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto p
a0:
	a1 = 9221120237041090560
	goto a1
a2:
	at = -2243003720663040
	goto a3
a5:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iM
	Fn9872(m, b+5232, b+1456)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	a2 = iN
	a8 = nT
	goto a6
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = k
	if af != 72 {
		goto bG
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto aq
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto aq
	}
	r = base.I32_trunc_sat_f64_u(k)
bH:
	if 2147483646 < uint32(r) {
		goto ar
	}
	if base.F64_ne(k, base.F64_convert_i32_u(r)) != 0 {
		goto ar
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bk = base.I32_trunc_sat_f64_u(nV)
	ax = d + bk
	eA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(eA) <= uint32(r) {
		goto q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(eB) <= uint32(r) {
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	F = *(*int64)(unsafe.Add(a, uint32(d+eC+r<<3)))
	if F == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(F) {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = F
r:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cB
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jb
	if base.I32_wrap_i64(cB) != 0 {
		goto bJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bk)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cC
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jc
	Fn9424(m, b+3088, b+1312, r)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
bJ:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = je
s:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cD
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jf
	f = base.I32_wrap_i64(cD)
	eH = base.B2i32(f != 72)
	if f != 72 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	nW = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	eI = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nW))))
	dj = base.F64_convert_i32_u(eI)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dj
	dl = dj
bL:
	if base.F64_eq(dl, float64(1)) != 0 {
		au = W
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = l
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+464)))
	O = *(*float64)(unsafe.Add(a, uint32(e)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(ay) & 255
	if f != 72 {
		bm = ay
		goto as
	}
	if ay&255 != 1 {
		goto u
	}
	if base.F64_gt(O, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto at
	}
	s = base.I32_trunc_sat_f64_u(O)
bM:
	if 2147483646 < uint32(s) {
		goto au
	}
	if base.F64_ne(O, base.F64_convert_i32_u(s)) != 0 {
		goto au
	}
	nY = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bo = base.I32_trunc_sat_f64_u(nY)
	az = d + bo
	eL = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eL) <= uint32(s) {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(eM) <= uint32(s) {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	G = *(*int64)(unsafe.Add(a, uint32(d+eN+s<<3)))
	if G == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(G) {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = G
w:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cF
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jB
	if base.I32_wrap_i64(cF) != 0 {
		goto bO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(bo)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cG
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jC
	Fn9424(m, b+5232, b+1184, s)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jE
bO:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jG
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = l
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jI
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+480)))
	P = *(*float64)(unsafe.Add(a, uint32(e)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(aA) & 255
	if f != 72 {
		goto bP
	}
	if aA&255 != 1 {
		goto y
	}
	if base.F64_gt(P, float64(-1)) == 0 {
		goto av
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto av
	}
	t = base.I32_trunc_sat_f64_u(P)
bQ:
	if 2147483646 < uint32(t) {
		goto aw
	}
	if base.F64_ne(P, base.F64_convert_i32_u(t)) != 0 {
		goto aw
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bq = base.I32_trunc_sat_f64_u(nZ)
	aB = d + bq
	eR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(eR) <= uint32(t) {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(eS) <= uint32(t) {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	H = *(*int64)(unsafe.Add(a, uint32(d+eT+t<<3)))
	if H == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(H) {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = H
A:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cI
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j1
	if base.I32_wrap_i64(cI) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(bq)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = j2
	Fn9424(m, b+5232, b+1072, t)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j4
bS:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = j6
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = l
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = j8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+496)))
	Q = *(*float64)(unsafe.Add(a, uint32(e)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(aC) & 255
	if f != 72 {
		goto bT
	}
	if aC&255 != 1 {
		goto C
	}
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ax
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ax
	}
	u = base.I32_trunc_sat_f64_u(Q)
bU:
	if 2147483646 < uint32(u) {
		goto ay
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(u)) != 0 {
		goto ay
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bs = base.I32_trunc_sat_f64_u(n0)
	aD = d + bs
	eY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(eY) <= uint32(u) {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(eZ) <= uint32(u) {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	I = *(*int64)(unsafe.Add(a, uint32(d+e0+u<<3)))
	if I == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(I) {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = I
E:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cL
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kr
	if base.I32_wrap_i64(cL) != 0 {
		goto bW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(bs)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ks
	Fn9424(m, b+5232, b+960, u)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ku
bW:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kw
F:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ky
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bt != 72 {
		goto bX
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if kz != 1 {
		goto G
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.F64_gt(X, float64(-1)) == 0 {
		goto az
	}
	if base.F64_lt(X, float64(4.294967296e+09)) == 0 {
		goto az
	}
	v = base.I32_trunc_sat_f64_u(X)
bY:
	if 2147483646 < uint32(v) {
		goto aA
	}
	if base.F64_ne(X, base.F64_convert_i32_u(v)) != 0 {
		goto aA
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bv = base.I32_trunc_sat_f64_u(n1)
	aE = d + bv
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(e5) <= uint32(v) {
		goto H
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(e6) <= uint32(v) {
		goto H
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = *(*int64)(unsafe.Add(a, uint32(d+e7+v<<3)))
	if J == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(J) {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = J
I:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cO
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kT
	if base.I32_wrap_i64(cO) != 0 {
		goto b0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(bv)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cP
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kU
	Fn9424(m, b+5232, b+848, v)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kW
b0:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kY
J:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cQ
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kZ
	bw = base.I32_wrap_i64(cQ)
	if bw != 72 {
		goto b1
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if k0 != 1 {
		goto K
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_gt(Y, float64(-1)) == 0 {
		goto aB
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) == 0 {
		goto aB
	}
	w = base.I32_trunc_sat_f64_u(Y)
b2:
	if 2147483646 < uint32(w) {
		goto aC
	}
	if base.F64_ne(Y, base.F64_convert_i32_u(w)) != 0 {
		goto aC
	}
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	by = base.I32_trunc_sat_f64_u(n2)
	aF = d + by
	fc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(fc) <= uint32(w) {
		goto L
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(fd) <= uint32(w) {
		goto L
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = *(*int64)(unsafe.Add(a, uint32(d+fe+w<<3)))
	if K == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(K) {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = K
M:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cS
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lk
	if base.I32_wrap_i64(cS) != 0 {
		goto b4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(by)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cT
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ll
	Fn9424(m, b+5232, b+736, w)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ln
b4:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lp
N:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a4
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lq
	if 1 < uint64(a4+-1) {
		goto b5
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto O
	}
aD:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if fx != 72 {
		goto b6
	}
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	fy = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(n6))+12))
	if fy == 0 {
		goto b7
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cX
	Fn10157(m, b+5232, b+384, 111680, 3756408)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cZ
	fA = 3
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[97]))))
	aI = bO * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98])))
	fB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	if uint32(fB) <= uint32(ai) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98]))) = ai + bP
	fC = *(*int32)(unsafe.Add(a, _consts[100]))
	fD = 72
	*(*uint8)(unsafe.Add(a, uint32(fC+int32(uint32(ai)>>4)))) = uint8(fD)
	x = ai
b9:
	bQ = 0
	fF = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = fF + x
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mc
	Fn10109(m, x, 0, b+368)
	a = m.M
	bR = d + x
	*(*int64)(unsafe.Add(a, uint32(bR)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(bR))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+432)))
	S = *(*float64)(unsafe.Add(a, uint32(e)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(aJ) & 255
	if f != 72 {
		goto ca
	}
	if aJ&255 != 1 {
		goto P
	}
	if base.F64_gt(S, float64(-1)) == 0 {
		goto aE
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto aE
	}
	y = base.I32_trunc_sat_f64_u(S)
cb:
	if 2147483646 < uint32(y) {
		goto aF
	}
	if base.F64_ne(S, base.F64_convert_i32_u(y)) != 0 {
		goto aF
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bT = base.I32_trunc_sat_f64_u(n7)
	aK = d + bT
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(fG) <= uint32(y) {
		goto Q
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(fH) <= uint32(y) {
		goto Q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	L = *(*int64)(unsafe.Add(a, uint32(d+fI+y<<3)))
	if L == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(L) {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = L
R:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c9
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ng
	if base.I32_wrap_i64(c9) != 0 {
		goto cd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(bT)
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nh
	Fn9424(m, b+2896, b+256, y)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
cd:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = nj
S:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nl
	Fn10112(m, x, 2, b+240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(x)
	db = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = db
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nq
	Fn9870(m, b+5232, b+224, b+208, b+192)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ns
ce:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	au = nv
t:
	W = au
	k = base.F64_add(k, float64(1))
	goto a4
ac:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iS
	ey = Fn10149(m, b+1440, b+1424)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != -1 {
		goto a7
	}
	goto ad
q:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cA
	goto r
bG:
	if af&-129 != 67 {
		goto cf
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i2
	Fn9060(m, b+5232, b+1376, b+1360)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = i4
	goto s
aq:
	if base.F64_gt(k, float64(0)) != 0 {
		goto cg
	}
	bj = 0
ch:
	r = bj
	goto bH
cg:
	bj = -1
	goto ch
ar:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iW
	Fn9878(m, b+5232, b+1344, b+1328)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iY
	goto s
bI:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto r
cf:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i8
	Fn9878(m, b+5232, b+1408, b+1392)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ja
	goto s
v:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cE
	goto w
u:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jy
	Fn9878(m, b+5232, b+1248, b+1232)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jA
	goto x
at:
	if base.F64_gt(O, float64(0)) != 0 {
		goto ci
	}
	bn = 0
cj:
	s = bn
	goto bM
as:
	if f&-129 != 67 {
		goto u
	}
	if bm&255 != 1 {
		goto u
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jm
	Fn9060(m, b+5232, b+1280, b+1264)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jo
	goto x
ck:
	if base.I32_wrap_i64(a3) != 1 {
		goto cl
	}
	if base.I32_trunc_sat_f64_u(dk) == 1 {
		au = W
		goto t
	}
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = l
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+464)))
	nX = *(*float64)(unsafe.Add(a, uint32(e)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(bl) & 255
	bm = bl
	goto as
bK:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jh
	Fn9872(m, b+5232, b+1296)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = a3
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ji
	dk = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if a3 != 1 {
		goto ck
	}
	dl = dk
	goto bL
ci:
	bn = -1
	goto cj
au:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = js
	Fn9878(m, b+5232, b+1216, b+1200)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ju
	goto x
bN:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto w
z:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cH
	goto A
y:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jY
	Fn9878(m, b+5232, b+1136, b+1120)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = j0
	goto B
bP:
	if f&-129 != 67 {
		goto y
	}
	if aA&255 != 1 {
		goto y
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jS
	Fn9060(m, b+5232, b+1168, b+1152)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jU
	goto B
av:
	if base.F64_gt(P, float64(0)) != 0 {
		goto cm
	}
	bp = 0
cn:
	t = bp
	goto bQ
cm:
	bp = -1
	goto cn
aw:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jM
	Fn9878(m, b+5232, b+1104, b+1088)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jO
	goto B
bR:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto A
D:
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cK
	goto E
C:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ko
	Fn9878(m, b+5232, b+1024, b+1008)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kq
	goto F
bT:
	if f&-129 != 67 {
		goto C
	}
	if aC&255 != 1 {
		goto C
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ki
	Fn9060(m, b+5232, b+1056, b+1040)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kk
	goto F
ax:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto co
	}
	br = 0
cp:
	u = br
	goto bU
co:
	br = -1
	goto cp
ay:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kc
	Fn9878(m, b+5232, b+992, b+976)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ke
	goto F
bV:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto E
H:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cN
	goto I
G:
	kN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kQ
	Fn9878(m, b+5232, b+912, b+896)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kS
	goto J
bX:
	if bt&-129 != 67 {
		goto G
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if kG != 1 {
		goto G
	}
	kH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kK
	Fn9060(m, b+5232, b+944, b+928)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kM
	goto J
az:
	if base.F64_gt(X, float64(0)) != 0 {
		goto cq
	}
	bu = 0
cr:
	v = bu
	goto bY
cq:
	bu = -1
	goto cr
aA:
	kA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kD
	Fn9878(m, b+5232, b+880, b+864)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kF
	goto J
bZ:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto I
L:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cR
	goto M
K:
	le = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lh
	Fn9878(m, b+5232, b+800, b+784)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lj
	goto N
b1:
	if bw&-129 != 67 {
		goto K
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if k7 != 1 {
		goto K
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lb
	Fn9060(m, b+5232, b+832, b+816)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ld
	goto N
aB:
	if base.F64_gt(Y, float64(0)) != 0 {
		goto cs
	}
	bx = 0
ct:
	w = bx
	goto b2
cs:
	bx = -1
	goto ct
aC:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k4
	Fn9878(m, b+5232, b+768, b+752)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = k6
	goto N
b3:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto M
Q:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c8
	goto R
c:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m8
	Fn10112(m, z, 2, b+48)
	a = m.M
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(z)
	ao = Fn10049(m, dJ, 72)
	a = m.M
	ap = d + ao
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 2
	b4 = 16
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ao + b4
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = na
	Fn10109(m, ao, b5, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b))) = nd
	Fn9301(m, b+5232, b+b4, b)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = nf
	goto ce
d:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c6
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = m3
	if base.I32_wrap_i64(c6) != 0 {
		goto cu
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(bZ)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m4
	Fn9424(m, b+2944, b+64, A)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
cu:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = m6
	goto c
T:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c5
	goto d
cv:
	Fn10017(m, 42, 96824)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lw
	bz = 0
	bA = Fn10106(m, bz, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bA))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(bA)
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3096)))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if fk != 1 {
		goto cw
	}
	aG = base.I32_wrap_i64(cU)
	if aG == 72 {
		goto cx
	}
	if aG == 81 {
		goto cy
	}
	if aG != 0 {
		goto cz
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	if a4 == 0 {
		goto O
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ls
	fj = Fn10003(m, b+720)
	a = m.M
	if fj != 0 {
		goto aD
	}
	goto O
e:
	cV = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cV
	goto aD
cw:
	if cU == 0 {
		goto cv
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l8
	Fn9292(m, b+5232, b+704, b+688, b+672)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ma
	V = b + 2912
	goto e
cz:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lY
	Fn9292(m, b+2928, b+560, b+544, b+528)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	V = b + 2928
	goto e
cy:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if fn != 1 {
		goto cA
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = lK
cB:
	R = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.F64_gt(aa, float64(-1)) == 0 {
		goto aG
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) == 0 {
		goto aG
	}
	ah = base.I32_trunc_sat_f64_u(aa)
cC:
	if base.F64_ne(aa, base.F64_convert_i32_u(ah)) != 0 {
		goto aH
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bD = d + base.I32_trunc_sat_f64_u(n4)
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != -1 {
		bL = bE
		goto cD
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lO
	aH = b + 640
	fp = 0
	fq = m.G0
	U = fq - 16
	m.G0 = U
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	n5 = *(*float64)(unsafe.Add(a, uint32(aH)))
	bG = bF + base.I32_trunc_sat_f64_u(n5)
	fr = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(fr-fs+bF)))
	if ft&2147483647 == 2147483646 {
		bK = fp
		goto cE
	}
	lP = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(U))) = lQ
	bH = Fn9061(m, U)
	a = m.M
	bI = 0
	if bI < bH {
		goto cF
	}
	bJ = bI
cG:
	bK = bJ
cE:
	m.G0 = U + 16
	bL = bK
cD:
	if uint32(bL) <= uint32(ah) {
		goto aH
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto cH
	}
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
cI:
	*(*uint8)(unsafe.Add(a, uint32(d+fu+ah)+4)) = uint8(bN)
aH:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = lS
	V = b + 2928
	goto e
cx:
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.F64_gt(Z, float64(-1)) == 0 {
		goto aI
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) == 0 {
		goto aI
	}
	ag = base.I32_trunc_sat_f64_u(Z)
cJ:
	if 2147483646 < uint32(ag) {
		goto aJ
	}
	if base.F64_ne(Z, base.F64_convert_i32_u(ag)) != 0 {
		goto aJ
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ly
	Fn10112(m, base.I32_trunc_sat_f64_u(n3), ag, b+576)
	a = m.M
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = lA
cK:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = lI
	V = b + 2928
	goto e
aI:
	if base.F64_gt(Z, float64(0)) != 0 {
		goto cL
	}
	bB = 0
cM:
	ag = bB
	goto cJ
cL:
	bB = -1
	goto cM
aJ:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lG
	Fn9292(m, b+2912, b+624, b+608, b+592)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto cK
cA:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lM
	Fn9062(m, b+5232, b+656)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto cB
aG:
	if base.F64_gt(aa, float64(0)) != 0 {
		goto cN
	}
	bC = 0
cO:
	ah = bC
	goto cC
cN:
	bC = -1
	goto cO
cF:
	bJ = bH
	goto cG
cH:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		bM = 0
		goto cP
	}
	do = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), do)), R)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto cQ
	}
	dp = a9
cR:
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
cP:
	bN = bM
	goto cI
cQ:
	dp = base.F64_add(a9, do)
	goto cR
b6:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c1
	Fn10157(m, b+5232, b+512, 111680, 6216144)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mO
	fZ = 3
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<1)+uint32(_consts[97]))))
	aO = b0 * 12
	am = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[98])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	if uint32(f0) <= uint32(am) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[98]))) = am + b1
	f1 = *(*int32)(unsafe.Add(a, _consts[100]))
	f2 = 72
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(am)>>4)))) = uint8(f2)
	B = am
cT:
	b2 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[11]))
	an = f4 + B
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(an))) = b2
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mQ
	Fn10109(m, B, 0, b+496)
	a = m.M
	b3 = d + B
	*(*int32)(unsafe.Add(a, uint32(b3))) = 2
	*(*int64)(unsafe.Add(a, uint32(b3)+24)) = at
	n9 = *(*float64)(unsafe.Add(a, uint32(e)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = n9
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c3
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c3
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mT
	Fn9878(m, b+2624, b+480, b+464)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mV
	Fn10112(m, B, 2, b+448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(B)
	c4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c4
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = m0
	Fn9870(m, b+5232, b+432, b+416, b+400)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = m2
	au = W
	goto t
b7:
	fM = 3
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[97]))))
	aL = bU * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98])))
	fN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99])))
	if uint32(fN) <= uint32(ak) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98]))) = ak + bV
	fO = *(*int32)(unsafe.Add(a, _consts[100]))
	fP = 72
	*(*uint8)(unsafe.Add(a, uint32(fO+int32(uint32(ak)>>4)))) = uint8(fP)
	z = ak
cV:
	bW = 0
	fR = *(*int32)(unsafe.Add(a, _consts[11]))
	al = fR + z
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = bW
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mw
	Fn10109(m, z, 0, b+176)
	a = m.M
	bX = d + z
	*(*int64)(unsafe.Add(a, uint32(bX)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(bX))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+432)))
	T = *(*float64)(unsafe.Add(a, uint32(e)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(aM) & 255
	if f != 72 {
		goto cW
	}
	if aM&255 != 1 {
		goto U
	}
	if base.F64_gt(T, float64(-1)) == 0 {
		goto aK
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto aK
	}
	A = base.I32_trunc_sat_f64_u(T)
cX:
	if 2147483646 < uint32(A) {
		goto aL
	}
	if base.F64_ne(T, base.F64_convert_i32_u(A)) != 0 {
		goto aL
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bZ = base.I32_trunc_sat_f64_u(n8)
	aN = d + bZ
	fS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(fS) <= uint32(A) {
		goto T
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(fT) <= uint32(A) {
		goto T
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	N = *(*int64)(unsafe.Add(a, uint32(d+fU+A<<3)))
	if N == 0 {
		goto T
	}
	if 18444492273895866367 < uint64(N) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	goto d
b8:
	fE = Fn10019(m, bP, 72)
	a = m.M
	x = fE
	goto b9
P:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ms
	Fn9878(m, b+5232, b+320, b+304)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mu
	goto S
ca:
	if f&-129 != 67 {
		goto P
	}
	if aJ&255 != 1 {
		goto P
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mm
	Fn9060(m, b+5232, b+352, b+336)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mo
	goto S
aE:
	if base.F64_gt(S, float64(0)) != 0 {
		goto cZ
	}
	bS = 0
c0:
	y = bS
	goto cb
cZ:
	bS = -1
	goto c0
aF:
	md = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mg
	Fn9878(m, b+5232, b+288, b+272)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mi
	goto S
cc:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto R
cU:
	fQ = Fn10019(m, bV, 72)
	a = m.M
	z = fQ
	goto cV
U:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mK
	Fn9878(m, b+5232, b+128, b+112)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mM
	goto c
cW:
	if f&-129 != 67 {
		goto U
	}
	if aM&255 != 1 {
		goto U
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mE
	Fn9060(m, b+5232, b+160, b+144)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mG
	goto c
aK:
	if base.F64_gt(T, float64(0)) != 0 {
		goto c1
	}
	bY = 0
c2:
	A = bY
	goto cX
c1:
	bY = -1
	goto c2
aL:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mA
	Fn9878(m, b+2960, b+96, b+80)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto c
cY:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto d
cS:
	f3 = Fn10019(m, b1, 72)
	a = m.M
	B = f3
	goto cT
}
func Fn9467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678803506721718272
	return
}
func Fn9665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eV, b, eW, eX, eY, bA, bB, d, eZ, bC, e0, e1, e2, e3, Q, ad int32
	var e4, e5, e6, e7, e8, bD, n, bE, aV, e9, fa, fb, fc, fd, fe, ff int32
	var fg, bF, fh, fi, fj, ae, af, ag, bG, fk, fl, R, fm, fn, bH, ah int32
	var bI, bJ, o, fo, fp, fq, fr, fs, h, ft, fu, bK, bL, aW, bM, K int32
	var ai, aX, bN, bO, bP, bQ, aY, bR, S, aZ, bS, bT, bU, bV, aj, a0 int32
	var T, bW, bX, bY, a1, a2, bZ, b0, b1, b2, b3, a3, ak, b4, b5, fv int32
	var b6, al, a4, fw, b7, a5, b8, b9, ca, U, cb, cc, cd, a6, fx, ce int32
	var a7, fy, fz, fA, fB, fC, fD, cf, fE, am, an, cg, fF, a8, fG, fH int32
	var fI, fJ, fK, fL, fM, ch, ao, fN, fO, fP, ci, ap, cj, ck, a9, fQ int32
	var fR, V, cl, cm, fS, fT, fU, cn, co, cp, cq, cr, fV, cs, ct, fW int32
	var L, fX, i, fY, cu, ba, fZ, f0, f1, f2, f3, f4, f5, cv, bb, f6 int32
	var f7, W, f8, f9, ga, gb, aq, ar, cw, gc, cx, cy, p, cz, bc, gd int32
	var ge, gf, gg, gh, gi, gj, as, gk, cA, cB, bd, at, gl, gm, gn, gp int32
	var j, cC, gq, au, av, gr, aw, gs, gt, gu, gv, gw, gx, gy, gz, ax int32
	var ay, cD, gA, gB, gC, gD, gE, gF, gG, cE, cF, be, az, gH, gI, gJ int32
	var gK, q, cG, gL, aA, cH, gM, gN, gO, gP, cI, cJ, r, cK, bf, gQ int32
	var gR, gS, gT, gU, gV, gW, bg, gX, gY, cL, cM, bh, aB, gZ, g0, g1 int32
	var g2, s, cN, g3, aC, cO, cP, g4, g5, cQ, cR, bi, aD, g6, g7, g8 int32
	var g9, N, cS, ha, aE, bj, cT, hb, hc, hd, he, hf, hg, hh, g, hi int32
	var hj, hk, hl, hm, hn, cU, t, cV, bk, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, cW, u, cX, bl, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, cY, bm, hJ, hK, cZ, v, hL, hM, hN, hO, hP, hQ, hR, aF int32
	var aG, c0, hS, hT, aH, hU, hV, hW, hX, hY, hZ, aI, h0, c1, c2, bn int32
	var h1, h2, h3, h4, h5, h6, h7, aJ, h8, c3, h9, ia, c4, c5, bo, aK int32
	var ib, ic, id, ie, O, c6, ig, aL, aM, aN, ih, c7, ii, ij, ik, c8 int32
	var il, c9, da, bp, aO, im, in, io, ip, w, db, iq, aP, dc, dd, ir int32
	var c, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, bq, iJ, iK, iL, iM, iN, x, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, de, df, i4, dg, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, br, je, jf, jg, jh, ji, dh, jj, jk, jl int64
	var jm, di, jn, dj, dk, aQ, jo, jp, jq, jr, js, dl, jt, ju, y, jv int64
	var jw, jx, jy, jz, jA, dm, dn, jB, do, jC, jD, jE, jF, jG, bs, dp int64
	var jH, jI, dq, jJ, jK, jL, jM, jN, jO, jP, z, jQ, jR, jS, jT, jU int64
	var jV, jW, jX, jY, jZ, dr, ds, j0, dt, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, du, ka, kb, kc, bt, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, dv, le, lf, lg, lh, li, lj, lk, ll, lm int64
	var dw, ln, lo, lp, lq, lr, dx, ls, lt, lu, lv, lw, dy, lx, ly, lz int64
	var lA, lB, dz, lC, lD, dA, dB, lE, lF, lG, lH, lI, lJ, lK, lL, dC int64
	var lM, lN, lO, lP, lQ, dD, lR, lS, lT, lU, lV, lW, lX, dE, lY, lZ int64
	var l3, l4, A, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh int64
	var mi, mj, mk, ml, mm, mn, dF, dG, mo, dH, mp, mq, mr, ms, mt, mu int64
	var mv, dI, mw, dJ, dK, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int64
	var mI, mJ, mK, dL, dM, mL, mM, mN, mO, mP, mQ, mR, mS, dN, mT, mU int64
	var mV, mW, mX, dO, mY, mZ, m0, m1, m2, m3, m4, dP, m5, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, dQ, dR, nk, nl, dS int64
	var nm, nn, no, B, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int64
	var nB, nC, nD, nE, nF, nG, dT, dU, nH, dV, nI, nJ, nK, nL, nM, dW int64
	var X, nN, nO, nP, nQ, nR, nS, dX, nT, nU, nV, nW, nX, nY, nZ, dY int64
	var n0, n1, n2, n3, n4, bu, n5, n6, n7, dZ, n8, n9, oa, ob, oc, d0 int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os int64
	var ot, bv, C, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, oJ, oK, oL, d1, d2, oM, d3, oN, oO, oP, oQ, oR, D, d4 int64
	var oS, oT, oU, oV, oW, E, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int64
	var o7, o8, o9, pa, pb, pc, pd, pe, d5, d6, pf, d7, pg, ph, pi, pj int64
	var pk, d8, pl, pm, pn, po, pp, pq, pr, d9, ps, ea, eb, ec, pt, pu int64
	var pv, pw, px, py, pz, pA, pB, ed, pC, pD, pE, pF, F, pG, pH, pI int64
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, ee int64
	var ef, pY, eg, pZ, p0, p1, p2, p3, p4, p5, eh, p6, bw, p7, ei, p8 int64
	var p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, k int64
	var qo, qp, qq, qr, ej, qs, qt, qu, qv, qw, aR, G, ek, el, qx, qy int64
	var qz, qA, em, en, qB, qC, qD, qE, eo, ep, qF, eq, qG, qH, qI, qJ int64
	var qK, qL, qM, er, es, qN, et, qO, qP, qQ, eu, qR, qS, qT, ev, ew int64
	var ex, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, ey, q6, q7 int64
	var q8 int64
	var aS, ez, eA, aT, e, q9, ra, bx, rb, rc, eB, eC, eD, eE, rd, eF float64
	var eG, re, eH, P, rf, rg, rh, ri, rj, rk, rl, Y, rm, rn, H, Z float64
	var ro, rp, eI, by, eJ, rq, rr, rs, eK, eL, eM, rt, ru, aa, rv, rw float64
	var rx, eN, I, ry, eO, aU, eP, eQ, rz, rA, rB, rC, rD, ab, rE, rF float64
	var ac, rG, rH, rI, rJ, rK, l, rL, rM, rN, rO, eR, rP, eS, eT, J float64
	var bz, rQ, rR, eU, f float64
	_, _, _, _, _, _, _, _ = e4, ft, gr, gX, hi, hj, hU, hZ
	eV = m.G0
	b = eV - 5936
	m.G0 = b
	if 33030144 <= uint32(b+3872) {
		goto P
	}
	eW = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(eW-(b+3872)) < 131073 {
		goto P
	}
	Fn8678(m, b+3872)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
P:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = it
	Fn9663(m, b+3856, b+3104)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bA = 0
	bB = Fn10106(m, bA, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bB)
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(bB+d))) = bA
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iv
	Fn10157(m, b+3840, b+3088, 1196736, 6347256)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ix
	bC = Fn10129(m, b+3072, 1196848, 2)
	a = m.M
	if bC != 0 {
		goto aK
	}
	aT = base.F64_convert_i32_u(bC)
Q:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	e = float64(0)
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	e4 = base.B2i32(ad != 72)
	if ad != 72 {
		goto aM
	}
	q9 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	e5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(q9))))
	bx = base.F64_convert_i32_u(e5)
	bq = 1
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bx
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if iJ != 1 {
		goto R
	}
	if bq != 1 {
		goto R
	}
	rb = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	if base.F64_lt(rb, bx) != 0 {
		goto S
	}
aO:
	m.G0 = b + 5936
	return
a:
	return
aK:
	iy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iz
	Fn10157(m, b+3824, b+3056, 1141560, 6347336)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iB
	e1 = Fn10129(m, b+3040, 1113960, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 2
	aS = base.F64_convert_i32_s(e1)
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = aS
	ez = float64(0)
	if base.F64_gt(aS, ez)|base.F64_lt(aS, ez) != 0 {
		aT = aS
		goto Q
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iD
	Fn10157(m, b+3792, b+3024, 1196752, 6347408)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iF
	e3 = Fn10129(m, b+3008, 1196856, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 2
	eA = base.F64_convert_i32_s(e3)
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = eA
	aT = eA
	goto Q
aM:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iH
	Fn9872(m, b+5920, b+2992)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	ra = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	bx = ra
	bq = iI
	goto aN
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = e
	if ad != 72 {
		goto aP
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto T
	}
	n = base.I32_trunc_sat_f64_u(e)
aQ:
	if 2147483646 < uint32(n) {
		goto U
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto U
	}
	rc = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	bE = base.I32_trunc_sat_f64_u(rc)
	aV = d + bE
	e9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(e9) <= uint32(n) {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(fa) <= uint32(n) {
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+fb+n<<3)))
	if x == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(x) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = x
k:
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = df
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = i4
	if base.I32_wrap_i64(df) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(bE)
	dg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dg
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = i5
	Fn9424(m, b+5920, b+2848, n)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = i7
aS:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = i9
l:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jd
	Fn10157(m, b+5920, b+2832, 1196768, 6347480)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = br
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = je
	if 1 < uint64(br+-1) {
		goto aT
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) == 1 {
		goto V
	}
W:
	R = 0
g:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = js
	Fn9748(m, b+3456, b+2688)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if 1 < uint64(dl+-1) {
		goto aU
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4629700416936869888
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dw
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if ln != dw {
		goto aV
	}
	rq = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.F64_lt(rq, float64(32)) != 0 {
		goto Z
	}
m:
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if dz != 1 {
		goto aW
	}
	if base.F64_ne(eK, float64(127)) != 0 {
		goto n
	}
	f = e
b:
	e = base.F64_add(f, float64(1))
	goto aL
R:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iN
	e7 = Fn10149(m, b+2976, b+2960)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 != -1 {
		goto aO
	}
	goto S
j:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = de
	goto k
aP:
	if ad&-129 != 67 {
		goto aX
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iV
	Fn9060(m, b+5920, b+2912, b+2896)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = iX
	goto l
T:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aY
	}
	bD = 0
aZ:
	n = bD
	goto aQ
aY:
	bD = -1
	goto aZ
U:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iR
	Fn9878(m, b+3808, b+2880, b+2864)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto l
aR:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto k
aX:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i1
	Fn9878(m, b+5920, b+2944, b+2928)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = i3
	goto l
V:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ji
	Fn9777(m, b+3504, b+2800)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(dh+-1) {
		goto a0
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	eE = float64(0)
	ae = base.F64_gt(eD, eE) | base.F64_lt(eD, eE)
a1:
	if ae == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 4697891337817554944
	af = Fn10049(m, Q, 72)
	a = m.M
	ag = d + af
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af + 16
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jm
	Fn10109(m, af, bG, b+2768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(af)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = di
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jn
	Fn9495(m, b+5920, b+2752)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dk
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aQ
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dj
	Fn9200(m, b+3760, b+2736, b+2720, b+2704)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if jq != 1 {
		R = ae
		goto g
	}
	rd = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	if base.F64_eq(rd, float64(-1)) != 0 {
		f = e
		goto b
	}
	R = ae
	goto g
aT:
	bF = 0
	if br == 0 {
		R = bF
		goto g
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jg
	fh = Fn10003(m, b+2816)
	a = m.M
	if fh == 0 {
		R = bF
		goto g
	}
	goto V
a0:
	if dh == 0 {
		goto W
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jk
	fj = Fn10003(m, b+2784)
	a = m.M
	ae = fj
	goto a1
X:
	re = *(*float64)(unsafe.Add(a, uint32(l0)))
	bH = base.I32_trunc_sat_f64_u(re)
	ah = d + bH
	bI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bI == 0 {
		f = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	eH = float64(-1)
	P = base.F64_add(base.F64_convert_i32_u(bI), eH)
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = P
	if base.F64_gt(P, eH) == 0 {
		goto aa
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	o = base.I32_trunc_sat_f64_u(P)
a2:
	if 2147483646 < uint32(o) {
		goto ab
	}
	if base.F64_ne(P, base.F64_convert_i32_u(o)) != 0 {
		goto ab
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(fo) <= uint32(o) {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(fp) <= uint32(o) {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+fq+o<<3)))
	if y == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(y) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
p:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dn
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = jB
	if base.I32_wrap_i64(dn) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(bH)
	do = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = do
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jC
	Fn9424(m, b+5920, b+2624, o)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = jE
a4:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jG
a5:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bs
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 4607182418800017408
	h = base.I32_wrap_i64(bs)
	ft = base.B2i32(h != 7)
	if h != 7 {
		goto a6
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jI
	Fn9074(m, b+5920, b+2528)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dq
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jJ
	if base.I32_wrap_i64(dq) == 5 {
		a6 = 0
		goto a7
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jL
	bK = b + 2512
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if bL == 5 {
		ca = 0
		goto ac
	}
	rf = *(*float64)(unsafe.Add(a, uint32(bK)))
	aW = base.I32_trunc_sat_f64_u(rf)
	bM = 2147483647
	if uint32(aW) < uint32(bM) {
		goto a8
	}
	K = bM
a9:
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = *(*int32)(unsafe.Add(a, uint32(ai+aW)))
	if bL != 67 {
		goto ba
	}
	bN = 1
	bO = aX << (uint(bN) % 32)
	if bN <= bO {
		goto bb
	}
	U = 374761393
q:
	cb = (int32(uint32(U)>>15) ^ U) * -2048144777
	cc = (int32(uint32(cb)>>13) ^ cb) * -1028477379
	cd = int32(uint32(cc)>>16) ^ cc
bc:
	a6 = cd
a7:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jP
	Fn8916(m, b+3728, b+2496, b+2480, a6, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cf = a6
bd:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j7
	Fn9664(m, b+3696, b+2464)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	am = Fn10049(m, Q, 72)
	a = m.M
	an = d + am
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am + 16
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = cg
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = j9
	Fn10109(m, am, cg, b+2448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(am)
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = du
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ka
	Fn9495(m, b+5920, b+2432)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = kc
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	if h != 7 {
		goto be
	}
	a8 = base.I32_wrap_i64(bt)
	if a8 == 58 {
		goto ad
	}
	if a8 == 195 {
		goto ad
	}
	if a8 != 67 {
		goto bf
	}
ad:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kg
	Fn9281(m, b+3664, b+2240, b+2224)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
ae:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if fI != 58 {
		goto bg
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kt
	Fn9241(m, b+3648, b+2128, b+2112, cf, b+2096, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
h:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dv
	le = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = le
	if base.I32_wrap_i64(dv) != 58 {
		f = e
		goto b
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lg
	L = b + 2080
	fX = m.G0
	i = fX - 32
	m.G0 = i
	fY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fY != 58 {
		ba = L
		goto bh
	}
	lh = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lk
	cu = i + 16
	Fn10127(m, cu, i)
	a = m.M
	ba = cu
bh:
	ll = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = lm
	m.G0 = i + 32
	f = e
	goto b
aU:
	if dl == 0 {
		goto Y
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ju
	fn = Fn10003(m, b+2672)
	a = m.M
	if fn == 0 {
		goto Y
	}
	goto X
aa:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bi
	}
	bJ = 0
bj:
	o = bJ
	goto a2
bi:
	bJ = -1
	goto bj
o:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dm
	goto p
ab:
	jv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jy
	Fn9290(m, b+5920, b+2656, b+2640)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jA
	goto a5
a3:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto p
a6:
	if h != 72 {
		goto bk
	}
	rg = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ce = base.I32_trunc_sat_f64_u(rg)
	a7 = d + ce
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(fy) < 2 {
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(fz) <= 1 {
		goto r
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+fA)+8))
	if z == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(z) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = z
s:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ds
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = j0
	if base.I32_wrap_i64(ds) != 0 {
		goto bm
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(ce)
	dt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dt
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = j1
	Fn9424(m, b+3680, b+2544, 1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
bm:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = j3
af:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = j5
	cf = R
	goto bd
ac:
	cd = ca
	goto bc
a8:
	K = aW
	goto a9
ba:
	a3 = K + aX
	if aX < 4 {
		al = K
		a4 = 374761393
		goto bn
	}
	ak = K
	b4 = 374761393
bo:
	b5 = ak + 4
	fv = *(*int32)(unsafe.Add(a, uint32(ai+4+ak)))
	b6 = base.I32_rotl(fv*-1028477379+b4, int32(17)) * 668265263
	if ak+8 <= a3 {
		ak = b5
		b4 = b6
		goto bo
	}
	al = b5
	a4 = b6
bn:
	if a3 == al {
		a5 = a4
		goto bp
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ai+al)+4))
	b7 = -1
	a5 = base.I32_rotl(fw&int32(int64(b7<<(uint((a3-al)<<3)%32))^int64(b7))*-1028477379+a4, int32(17)) * 668265263
bp:
	b8 = (int32(uint32(a5)>>15) ^ a5) * -2048144777
	b9 = (int32(uint32(b8)>>13) ^ b8) * -1028477379
	ca = int32(uint32(b9)>>16) ^ b9
	goto ac
bb:
	bP = bO + K
	bQ = 0
	aY = bQ
	bR = bQ
	S = K + 2
	aZ = 374761393
bq:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ai+S+2))))
	bT = int32(int64(bS&255<<(uint(aY)%32)) | int64(bR))
	bU = aY + 8
	if bU != 32 {
		aj = bU
		a0 = bT
		T = aZ
		goto br
	}
	bV = 0
	aj = bV
	a0 = bV
	T = base.I32_rotl(bT*-1028477379+aZ, int32(17)) * 668265263
br:
	bW = int32(uint32(bS) >> 8)
	if bW == 0 {
		a1 = aj
		a2 = a0
		goto bs
	}
	bX = int32(int64(bW<<(uint(aj)%32)) | int64(a0))
	bY = aj + 8
	if bY == 32 {
		goto bt
	}
	a1 = bY
	a2 = bX
bs:
	if bP <= S {
		goto bu
	}
	b1 = a1
	b2 = a2
	b3 = T
bv:
	aY = b1
	bR = b2
	S = S + 2
	aZ = b3
	goto bq
bu:
	if a1 == 0 {
		U = T
		goto q
	}
	U = base.I32_rotl(a2*-1028477379+T, int32(17)) * 668265263
	goto q
bt:
	bZ = base.I32_rotl(bX*-1028477379+T, int32(17)) * 668265263
	b0 = 0
	if S < bP {
		b1 = b0
		b2 = b0
		b3 = bZ
		goto bv
	}
	U = bZ
	goto q
r:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dr
	goto s
bk:
	if h&-129 != 67 {
		goto bw
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jT
	Fn9060(m, b+3696, b+2576, b+2560)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto af
bl:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto s
bw:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = jX
	Fn9878(m, b+5920, b+2608, b+2592)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = jZ
	goto af
be:
	if bt != 1 {
		goto ag
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if kC != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	rj = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	rk = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_add(rj, rk)
bx:
	if h == 72 {
		goto by
	}
	if h == 81 {
		goto bz
	}
	if h != 0 {
		goto bA
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if bt != 1 {
		goto bB
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if kh == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
		rh = *(*float64)(unsafe.Add(a, uint32(b)+3728))
		ri = *(*float64)(unsafe.Add(a, uint32(b)+3680))
		*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_add(rh, ri)
		goto ae
	}
bB:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kl
	Fn9558(m, b+5920, b+2208, b+2192)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = kn
	goto ae
bg:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kz
	Fn9292(m, b+5920, b+2176, b+2160, b+2144)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kB
	goto h
ag:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kG
	Fn9558(m, b+5920, b+2416, b+2400)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = kI
	goto bx
bA:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lb
	Fn9292(m, b+5920, b+2288, b+2272, b+2256)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ld
	goto h
bz:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if kV != 1 {
		goto bC
	}
	rm = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	H = rm
bD:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.F64_gt(Z, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	ap = base.I32_trunc_sat_f64_u(Z)
bE:
	if base.F64_ne(Z, base.F64_convert_i32_u(ap)) != 0 {
		goto ai
	}
	ro = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	cj = d + base.I32_trunc_sat_f64_u(ro)
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck != -1 {
		cr = ck
		goto bF
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = k1
	a9 = b + 2368
	fQ = 0
	fR = m.G0
	V = fR - 16
	m.G0 = V
	cl = *(*int32)(unsafe.Add(a, _consts[11]))
	rp = *(*float64)(unsafe.Add(a, uint32(a9)))
	cm = cl + base.I32_trunc_sat_f64_u(rp)
	fS = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(fS-fT+cl)))
	if fU&2147483647 == 2147483646 {
		cq = fQ
		goto bG
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(V))) = k3
	cn = Fn9061(m, V)
	a = m.M
	co = 0
	if co < cn {
		goto bH
	}
	cp = co
bI:
	cq = cp
bG:
	m.G0 = V + 16
	cr = cq
bF:
	if uint32(cr) <= uint32(ap) {
		goto ai
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto bJ
	}
	ct = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
bK:
	*(*uint8)(unsafe.Add(a, uint32(d+fV+ap)+4)) = uint8(ct)
ai:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = k5
	goto h
by:
	rl = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.F64_gt(Y, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	ao = base.I32_trunc_sat_f64_u(Y)
bL:
	if 2147483646 < uint32(ao) {
		goto ak
	}
	if base.F64_ne(Y, base.F64_convert_i32_u(ao)) != 0 {
		goto ak
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kK
	Fn10112(m, base.I32_trunc_sat_f64_u(rl), ao, b+2304)
	a = m.M
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kM
bM:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kU
	goto h
aj:
	if base.F64_gt(Y, float64(0)) != 0 {
		goto bN
	}
	ch = 0
bO:
	ao = ch
	goto bL
bN:
	ch = -1
	goto bO
ak:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kS
	Fn9292(m, b+3632, b+2352, b+2336, b+2320)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto bM
bC:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if fO != 1 {
		goto bP
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = kX
bQ:
	rn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	H = rn
	goto bD
bP:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kZ
	Fn9062(m, b+5920, b+2384)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto bQ
ah:
	if base.F64_gt(Z, float64(0)) != 0 {
		goto bR
	}
	ci = 0
bS:
	ap = ci
	goto bE
bR:
	ci = -1
	goto bS
bH:
	cp = cn
	goto bI
bJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		cs = 0
		goto bT
	}
	eI = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), eI)), H)
	if base.F64_lt(by, float64(0)) != 0 {
		goto bU
	}
	eJ = by
bV:
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eJ))
bT:
	ct = cs
	goto bK
bU:
	eJ = base.F64_add(by, eI)
	goto bV
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4621256167635550208
	dx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dx
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if ls != dx {
		goto bW
	}
	rr = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.F64_lt(rr, float64(9)) == 0 {
		goto al
	}
	f = e
	goto b
aV:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lr
	fZ = Fn10149(m, b+2064, b+2048)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ != -1 {
		goto m
	}
	goto Z
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4623507967449235456
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dy
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if lx != dy {
		goto bX
	}
	rs = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.F64_gt(rs, float64(13)) == 0 {
		goto m
	}
	f = e
	goto b
bW:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lw
	f1 = Fn10149(m, b+2032, b+2016)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 == -1 {
		f = e
		goto b
	}
	goto al
bX:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lB
	f3 = Fn10149(m, b+2000, b+1984)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 == 1 {
		f = e
		goto b
	}
	goto m
n:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lD
	Fn9810(m, b+3616, b+1968)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if dB != 1 {
		goto bY
	}
	W = base.B2i32(dA != 1) | base.F64_ne(eL, eM)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4642050131540049920
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dC
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if lM != dC {
		goto bZ
	}
	rt = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_ge(rt, float64(223)) != 0 {
		goto am
	}
t:
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dI
b0:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = mw
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dJ
	rw = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	as = base.I32_trunc_sat_f64_u(rw)
	dK = dJ & 4294967295
	if dK != 0 {
		goto b1
	}
	if as == 0 {
		goto b2
	}
b1:
	mx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = my
	gk = 3
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[97]))))
	bd = cA * 12
	at = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[98])))
	gl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[99])))
	if uint32(gl) <= uint32(at) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[98]))) = at + cB
	gm = *(*int32)(unsafe.Add(a, _consts[100]))
	gn = 72
	*(*uint8)(unsafe.Add(a, uint32(gm+int32(uint32(at)>>4)))) = uint8(gn)
	j = at
b4:
	cC = 0
	gq = *(*int32)(unsafe.Add(a, _consts[11]))
	au = gq + j
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 0
	av = base.I32_wrap_i64(dK)
	gr = base.B2i32(av != 195)
	if av != 195 {
		goto b5
	}
	aw = d + as
	gs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gs < 1 {
		goto b6
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(gt)
b7:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mG
	Fn10112(m, j, 0, b+1600)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = 4607182418800017408
	gv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gv < 2 {
		goto an
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(gw)
b8:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mQ
	Fn9664(m, b+3728, b+1552)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	ax = Fn10049(m, Q, 72)
	a = m.M
	ay = d + ax
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax + 16
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cD
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mS
	Fn10109(m, ax, cD, b+1536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(ax)
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dN
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mT
	Fn9495(m, b+3360, b+1520)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mV
	Fn10112(m, j, 1, b+1504)
	a = m.M
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mX
	Fn10112(m, j, 2, b+1488)
	a = m.M
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(j)
	mY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dO
	Fn9643(m, b+5920, b+1472, b+1456)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if av != 72 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	gC = *(*int32)(unsafe.Add(a, uint32(d+as)))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(gC)
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4611686018427387904
	dP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dP
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if m5 != dP {
		goto cb
	}
	rx = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.F64_gt(rx, float64(2)) != 0 {
		goto ao
	}
	f = e
	goto b
aW:
	if base.I32_wrap_i64(dz) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(eK) == 127 {
		f = e
		goto b
	}
	goto n
bY:
	cv = base.I32_wrap_i64(dA)
	bb = base.I32_wrap_i64(dB)
	if bb&-129 != 67 {
		goto cc
	}
	if cv&-129 == 67 {
		lE = *(*int64)(unsafe.Add(a, uint32(b)+3624))
		*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lE
		lF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
		*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lF
		lG = *(*int64)(unsafe.Add(a, uint32(b)+3776))
		*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lG
		lH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
		*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lH
		f6 = Fn10130(m, b+1920, b+1904)
		a = m.M
		W = base.B2i32(f6 == 0)
		goto i
	}
cc:
	if bb != cv {
		W = 1
		goto i
	}
	if bb == 4 {
		lI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
		*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lI
		lJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
		*(*int64)(unsafe.Add(a, uint32(b)+1952)) = lJ
		lK = *(*int64)(unsafe.Add(a, uint32(b)+3776))
		*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lK
		lL = *(*int64)(unsafe.Add(a, uint32(b)+3784))
		*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lL
		f7 = Fn10146(m, b+1952, b+1936)
		a = m.M
		W = base.B2i32(f7 != 0)
		goto i
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(eL) != base.I32_trunc_sat_f64_u(eM))
	goto i
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4645463015632666624
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dD
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if lR != dD {
		goto cd
	}
	ru = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_lt(ru, float64(384)) == 0 {
		goto t
	}
ce:
	aq = Fn10049(m, Q, 72)
	a = m.M
	ar = d + aq
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq + 16
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lX
	Fn10109(m, aq, cw, b+1824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(aq)
	dE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dE
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lY
	Fn9495(m, b+5920, b+1808)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = l3
	cx = *(*int32)(unsafe.Add(a, _consts[103]))
	if cx != 72 {
		goto cf
	}
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if l4 != 1 {
		goto u
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.F64_gt(aa, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	p = base.I32_trunc_sat_f64_u(aa)
cg:
	if 2147483646 < uint32(p) {
		goto aq
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(p)) != 0 {
		goto aq
	}
	rv = *(*float64)(unsafe.Add(a, _consts[104]))
	cz = base.I32_trunc_sat_f64_u(rv)
	bc = d + cz
	gd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(gd) <= uint32(p) {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(ge) <= uint32(p) {
		goto v
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+gf+p<<3)))
	if A == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(A) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = A
w:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = dG
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mo
	if base.I32_wrap_i64(dG) != 0 {
		goto ci
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(cz)
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dH
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mp
	Fn9424(m, b+5920, b+1696, p)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mr
ci:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mt
x:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mv
	goto b0
bZ:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lQ
	f8 = Fn10149(m, b+1888, b+1872)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if 1 < uint32(f8) {
		goto t
	}
	goto am
cd:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lV
	ga = Fn10149(m, b+1856, b+1840)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga != -1 {
		goto t
	}
	goto ce
v:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dF
	goto w
u:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mj
	mk = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mk
	ml = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ml
	Fn9878(m, b+5920, b+1760, b+1744)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mn
	goto x
cf:
	if cx&-129 != 67 {
		goto u
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if mb != 1 {
		goto u
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = md
	me = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = me
	mf = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mf
	Fn9060(m, b+5920, b+1792, b+1776)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mh
	goto x
ap:
	if base.F64_gt(aa, float64(0)) != 0 {
		goto cj
	}
	cy = 0
ck:
	p = cy
	goto cg
cj:
	cy = -1
	goto ck
aq:
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = l6
	l7 = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = l7
	l8 = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = l8
	Fn9878(m, b+5920, b+1728, b+1712)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ma
	goto x
ch:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto w
b2:
	eN = float64(0)
	if base.F64_gt(aT, eN)|base.F64_lt(aT, eN) != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	I = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = I
	cI = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	if cI != 72 {
		goto cl
	}
	if base.F64_gt(I, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	r = base.I32_trunc_sat_f64_u(I)
cm:
	if 2147483646 < uint32(r) {
		goto as
	}
	if base.F64_ne(I, base.F64_convert_i32_u(r)) != 0 {
		goto as
	}
	ry = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	cK = base.I32_trunc_sat_f64_u(ry)
	bf = d + cK
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(gQ) <= uint32(r) {
		goto y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(gR) <= uint32(r) {
		goto y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+gS+r<<3)))
	if B == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(B) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = B
z:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dU
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = nH
	if base.I32_wrap_i64(dU) != 0 {
		goto co
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(cK)
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dV
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = nI
	Fn9424(m, b+5920, b+1184, r)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = nK
co:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nM
A:
	eO = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if dW != 1 {
		goto cp
	}
	if base.F64_eq(eO, float64(776)) != 0 {
		goto at
	}
c:
	n3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n4
	Fn10157(m, b+5920, b+1056, 1141944, 6347552)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bu
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = n5
	if 1 < uint64(bu+-1) {
		goto cq
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	eQ = float64(0)
	if base.F64_gt(eP, eQ)|base.F64_lt(eP, eQ) == 1 {
		goto au
	}
d:
	q0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = q1
	il = 3
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c9<<1)+uint32(_consts[97]))))
	bp = c9 * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	im = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	if uint32(im) <= uint32(aO) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98]))) = aO + da
	in = *(*int32)(unsafe.Add(a, _consts[100]))
	io = 72
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(aO)>>4)))) = uint8(io)
	w = aO
cs:
	db = 0
	iq = *(*int32)(unsafe.Add(a, _consts[11]))
	aP = iq + w
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(aP))) = db
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q3
	Fn10109(m, w, 0, b+48)
	a = m.M
	dc = d + w
	dd = 2
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	*(*int64)(unsafe.Add(a, uint32(dc)+24)) = -536561674354688
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q5
	Fn10109(m, w, dd, b+32)
	a = m.M
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(w)
	q6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b))) = q8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	Fn9643(m, b+5920, b+16, b)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	f = e
	goto b
b3:
	gp = Fn10019(m, cB, 72)
	a = m.M
	j = gp
	goto b4
an:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mO
	Fn9869(m, b+3744, b+1584, b+1568)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b8
b5:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mK
	Fn9869(m, b+5920, b+1680, b+1664)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dL
	Fn10112(m, j, 0, b+1648)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = 4607182418800017408
	goto an
b6:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mC
	Fn9869(m, b+5920, b+1632, b+1616)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mE
	goto b7
b9:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = m2
	Fn9872(m, b+5920, b+1440)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = m4
	goto ca
ao:
	na = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nb
	gG = 3
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[97]))))
	be = cE * 12
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[98])))
	gH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	if uint32(gH) <= uint32(az) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[98]))) = az + cF
	gI = *(*int32)(unsafe.Add(a, _consts[100]))
	gJ = 72
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(az)>>4)))) = uint8(gJ)
	q = az
cu:
	cG = 0
	gL = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = gL + q
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(aA))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = 4611686018427387904
	if av != 195 {
		goto av
	}
	cH = d + as
	gM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if gM < 3 {
		goto av
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(gN)
cv:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = nj
	Fn10112(m, q, 0, b+1360)
	a = m.M
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dQ
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dQ
	Fn10112(m, q, 1, b+1344)
	a = m.M
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nl
	Fn10112(m, q, 2, b+1328)
	a = m.M
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dS
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(q)
	nm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dS
	Fn9643(m, b+5920, b+1312, b+1296)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	f = e
	goto b
cb:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = m9
	gE = Fn10149(m, b+1424, b+1408)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 1 {
		f = e
		goto b
	}
	goto ao
ct:
	gK = Fn10019(m, cF, 72)
	a = m.M
	q = gK
	goto cu
av:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nf
	Fn9869(m, b+5920, b+1392, b+1376)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nh
	goto cv
y:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dT
	goto z
cl:
	if cI&-129 != 67 {
		goto cw
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ny
	Fn9060(m, b+5920, b+1248, b+1232)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nA
	goto A
ar:
	if base.F64_gt(I, float64(0)) != 0 {
		goto cx
	}
	cJ = 0
cy:
	r = cJ
	goto cm
cx:
	cJ = -1
	goto cy
as:
	np = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ns
	Fn9878(m, b+5920, b+1216, b+1200)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nu
	goto A
cn:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto z
cw:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nE
	Fn9878(m, b+5920, b+1280, b+1264)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nG
	goto A
at:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	X = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if X != 1 {
		goto cz
	}
	if base.F64_eq(aU, float64(97)) != 0 {
		goto e
	}
	if base.F64_eq(aU, float64(111)) != 0 {
		goto e
	}
	if base.F64_ne(aU, float64(117)) != 0 {
		goto c
	}
e:
	nN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = nO
	gY = 3
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[97]))))
	bh = cL * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[98])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	if uint32(gZ) <= uint32(aB) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[98]))) = aB + cM
	g0 = *(*int32)(unsafe.Add(a, _consts[100]))
	g1 = 72
	*(*uint8)(unsafe.Add(a, uint32(g0+int32(uint32(aB)>>4)))) = uint8(g1)
	s = aB
cB:
	cN = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = g3 + s
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nQ
	Fn10109(m, s, 0, b+1168)
	a = m.M
	cO = d + s
	cP = 2
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	*(*int64)(unsafe.Add(a, uint32(cO)+24)) = -536561674354688
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nS
	Fn10109(m, s, cP, b+1152)
	a = m.M
	dX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dX
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(s)
	nT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dX
	Fn9643(m, b+5920, b+1136, b+1120)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	nW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = nX
	g5 = 3
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[97]))))
	bi = cQ * 12
	aD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[98])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[99])))
	if uint32(g6) <= uint32(aD) {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[98]))) = aD + cR
	g7 = *(*int32)(unsafe.Add(a, _consts[100]))
	g8 = 72
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(aD)>>4)))) = uint8(g8)
	N = aD
cD:
	cS = 0
	ha = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = ha + N
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	bj = d + N
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = -1662461580000424
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = 4636807660098813952
	cT = 2
	*(*int32)(unsafe.Add(a, uint32(bj))) = cT
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nZ
	Fn10109(m, N, cT, b+1104)
	a = m.M
	dY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dY
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(N)
	n0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dY
	Fn9643(m, b+5920, b+1088, b+1072)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	f = I
	goto b
cp:
	if base.I32_wrap_i64(dW) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(eO) != 776 {
		goto c
	}
	goto at
cz:
	bg = base.I32_trunc_sat_f64_u(aU)
	gX = base.B2i32(base.I32_wrap_i64(X) != 1)
	if base.I32_wrap_i64(X) != 1 {
		goto cE
	}
	if bg == 97 {
		goto e
	}
cE:
	if base.I32_wrap_i64(X) != 1 {
		goto cF
	}
	if bg == 111 {
		goto e
	}
cF:
	if base.I32_wrap_i64(X) != 1 {
		goto c
	}
	if bg != 117 {
		goto c
	}
	goto e
cA:
	g2 = Fn10019(m, cM, 72)
	a = m.M
	s = g2
	goto cB
cC:
	g9 = Fn10019(m, cR, 72)
	a = m.M
	N = g9
	goto cD
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4631952216750555136
	dZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dZ
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if n8 != dZ {
		goto cG
	}
	rz = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.F64_ge(rz, float64(48)) == 0 {
		goto d
	}
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4633218854145753088
	d0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d0
	od = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if od != d0 {
		goto cI
	}
	rA = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.F64_le(rA, float64(57)) == 0 {
		goto d
	}
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	hi = base.B2i32(g&-129 != 67)
cK:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oj
	hj = base.B2i32(g != 72)
	if g != 72 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	rB = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	hk = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(rB))))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(hk)
cM:
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if oo != 1 {
		goto aw
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if op != 1 {
		goto aw
	}
	rC = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	rD = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	if base.F64_lt(rC, rD) != 0 {
		goto ax
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = 0
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	cY = base.I32_trunc_sat_f64_u(rJ)
	bm = d + cY
	rK = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	l = e
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = l
	ed = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ed
	if pB != ed {
		goto cO
	}
	if base.F64_lt(l, rK) != 0 {
		goto ay
	}
az:
	k = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	aH = base.I32_wrap_i64(k)
	hU = base.B2i32(aH != 72)
	if aH != 72 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	rO = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	hV = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(rO))))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(hV)
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4607182418800017408
	ej = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ej
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if qs != ej {
		goto cR
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	rP = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.F64_gt(rP, float64(1)) == 0 {
		eT = eR
		goto aA
	}
	J = eR
cS:
	aR = k & -129
	hZ = base.B2i32(aR != 67)
	if aR != 67 {
		goto cT
	}
	aI = -32
cU:
	h0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	if h0 != base.I32_trunc_sat_f64_u(J) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106]))) = 0
cV:
	c1 = aI + 4
	if c1 != 0 {
		aI = c1
		goto cU
	}
cT:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = J
	if aH != 72 {
		goto cW
	}
	c2 = base.I32_trunc_sat_f64_u(J)
	bn = d + c2
	h1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h1 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if h2 == 0 {
		goto B
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	G = *(*int64)(unsafe.Add(a, uint32(d+h3)))
	if G == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(G) {
		goto cX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = G
C:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ep
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = qF
	if base.I32_wrap_i64(ep) != 0 {
		goto cY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(c2)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qG
	Fn9424(m, b+5920, b+416, 0)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = qI
cY:
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qK
aB:
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qM
	h7 = Fn10129(m, b+400, 3016, 1)
	a = m.M
	if h7 == 0 {
		bz = J
		et = aR
		goto aC
	}
	if aR != 67 {
		goto cZ
	}
	aJ = -32
c0:
	h8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	if h8 != base.I32_trunc_sat_f64_u(J) {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106]))) = 0
c1:
	c3 = aJ + 4
	if c3 != 0 {
		aJ = c3
		goto c0
	}
cZ:
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = k
	er = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = er
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = es
	qN = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qN
	Fn9877(m, b+3552, b+384, b+368)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto az
cq:
	if bu == 0 {
		goto d
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = n7
	hd = Fn10003(m, b+1040)
	a = m.M
	if hd == 0 {
		goto d
	}
	goto au
cG:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = oc
	he = Fn10149(m, b+1024, b+1008)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if 1 < uint32(he) {
		goto d
	}
	goto cH
cI:
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oh
	hg = Fn10149(m, b+992, b+976)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if 0 < hg {
		goto d
	}
	goto cJ
cL:
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ol
	Fn9872(m, b+5920, b+960)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = on
	goto cM
ax:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if g != 72 {
		goto c2
	}
	if bv != 1 {
		goto D
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto aD
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto aD
	}
	t = base.I32_trunc_sat_f64_u(ab)
c3:
	if 2147483646 < uint32(t) {
		goto aE
	}
	if base.F64_ne(ab, base.F64_convert_i32_u(t)) != 0 {
		goto aE
	}
	rE = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	cV = base.I32_trunc_sat_f64_u(rE)
	bk = d + cV
	ho = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(ho) <= uint32(t) {
		goto E
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(hp) <= uint32(t) {
		goto E
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	C = *(*int64)(unsafe.Add(a, uint32(d+hq+t<<3)))
	if C == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(C) {
		goto c4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = C
F:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d2
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = oM
	if base.I32_wrap_i64(d2) != 0 {
		goto c5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(cV)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d3
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oN
	Fn9424(m, b+5920, b+816, t)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = oP
c5:
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oR
	D = 1
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4631952216750555136
	d4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d4
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if oS != d4 {
		goto c6
	}
	rF = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	if base.F64_ge(rF, float64(48)) == 0 {
		goto f
	}
c7:
	if g != 72 {
		goto c8
	}
	if D != 1 {
		goto H
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.F64_gt(ac, float64(-1)) == 0 {
		goto aF
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) == 0 {
		goto aF
	}
	u = base.I32_trunc_sat_f64_u(ac)
c9:
	if 2147483646 < uint32(u) {
		goto aG
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(u)) != 0 {
		goto aG
	}
	rG = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	cX = base.I32_trunc_sat_f64_u(rG)
	bl = d + cX
	hx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(hx) <= uint32(u) {
		goto I
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(hy) <= uint32(u) {
		goto I
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	E = *(*int64)(unsafe.Add(a, uint32(d+hz+u<<3)))
	if E == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(E) {
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = E
J:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d6
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = pf
	if base.I32_wrap_i64(d6) != 0 {
		goto db
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(cX)
	d7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d7
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pg
	Fn9424(m, b+5920, b+672, u)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = pi
db:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pk
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4633218854145753088
	d8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d8
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if pl != d8 {
		goto dc
	}
	rH = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	if base.F64_le(rH, float64(57)) == 0 {
		goto f
	}
dd:
	if base.I32_wrap_i64(D) == 1 {
		ea = D
		goto de
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pr
	Fn9067(m, b+5920, b+624)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d9
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ps
	ea = d9 & 4294967295
de:
	if base.I32_wrap_i64(ea) != 4 {
		goto df
	}
	eb = 4697520836758732800
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eb
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ec
	Fn9085(m, b+3264, b+608)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pw
	Fn9070(m, b+5920, 0, b+592, b+576)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = py
dg:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pA
	goto cK
aw:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ot
	hm = Fn10149(m, b+944, b+928)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if hm != -1 {
		goto f
	}
	goto ax
E:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d1
	goto F
D:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = oJ
	Fn9878(m, b+5920, b+880, b+864)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oL
	D = bv
	goto G
c2:
	if g&-129 != 67 {
		goto D
	}
	if bv != 1 {
		goto D
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oD
	Fn9060(m, b+5920, b+912, b+896)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oF
	D = 1
	goto G
aD:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto dh
	}
	cU = 0
di:
	t = cU
	goto c3
dh:
	cU = -1
	goto di
aE:
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ox
	Fn9878(m, b+5920, b+848, b+832)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oz
	D = 1
	goto G
c4:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto F
c6:
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oW
	hv = Fn10149(m, b+800, b+784)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if 1 < uint32(hv) {
		goto f
	}
	goto c7
I:
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d5
	goto J
H:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pc
	Fn9878(m, b+5920, b+736, b+720)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pe
	goto K
c8:
	if g&-129 != 67 {
		goto H
	}
	if D != 1 {
		goto H
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o6
	Fn9060(m, b+5920, b+768, b+752)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = o8
	goto K
aF:
	if base.F64_gt(ac, float64(0)) != 0 {
		goto dj
	}
	cW = 0
dk:
	u = cW
	goto c9
dj:
	cW = -1
	goto dk
aG:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o0
	Fn9878(m, b+5920, b+704, b+688)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = o2
	goto K
da:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto J
dc:
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pp
	hE = Fn10149(m, b+656, b+640)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	if 0 < hE {
		goto f
	}
	goto dd
df:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	rI = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_add(rI, float64(1))
	goto dg
ay:
	if g != 72 {
		goto dl
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	v = base.I32_trunc_sat_f64_u(l)
dm:
	if 2147483646 < uint32(v) {
		goto aI
	}
	if base.F64_ne(l, base.F64_convert_i32_u(v)) != 0 {
		goto aI
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(hL) <= uint32(v) {
		goto L
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if uint32(hM) <= uint32(v) {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	F = *(*int64)(unsafe.Add(a, uint32(d+hN+v<<3)))
	if F == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(F) {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = F
M:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ef
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = pY
	if base.I32_wrap_i64(ef) != 0 {
		goto do
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(cY)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eg
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pZ
	Fn9424(m, b+5920, b+160, v)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = p1
do:
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = p3
N:
	aF = Fn10049(m, Q, 72)
	a = m.M
	aG = d + aF
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF + 16
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = c0
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p5
	Fn10109(m, aF, c0, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(aF)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eh
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p6
	Fn9495(m, b+5920, b+128)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bw
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = p7
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if ei&4294967167 != 67 {
		goto dp
	}
	if bw&4294967167 != 67 {
		goto O
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qb
	Fn10122(m, b+5920, b+80, b+64)
	a = m.M
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qd
aJ:
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qn
	rN = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	l = base.F64_add(rN, float64(1))
	goto cN
cO:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pF
	hJ = Fn10149(m, b+560, b+544)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ != -1 {
		goto az
	}
	goto ay
L:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ee
	goto M
dl:
	if g&-129 != 67 {
		goto dq
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pP
	Fn9060(m, b+5920, b+224, b+208)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = pR
	goto N
aH:
	if base.F64_gt(l, float64(0)) != 0 {
		goto dr
	}
	cZ = 0
ds:
	v = cZ
	goto dm
dr:
	cZ = -1
	goto ds
aI:
	pG = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = pJ
	Fn9878(m, b+5920, b+192, b+176)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = pL
	goto N
dn:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto M
dq:
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pV
	Fn9878(m, b+5920, b+256, b+240)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = pX
	goto N
O:
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qh
	Fn9559(m, b+5920, b+112, b+96)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qj
	goto aJ
dp:
	if ei != 1 {
		goto O
	}
	if bw != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	rL = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	rM = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_add(rL, rM)
	goto aJ
dt:
	qO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qP
	ia = 4
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<1)+uint32(_consts[97]))))
	bo = c4 * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[98])))
	ib = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	if uint32(ib) <= uint32(aK) {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[98]))) = aK + c5
	ic = *(*int32)(unsafe.Add(a, _consts[100]))
	id = 72
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(aK)>>4)))) = uint8(id)
	O = aK
dv:
	c6 = 0
	ig = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = ig + O
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(aL))) = c6
	aM = d + O
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = -536561674354688
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = 4631952216750555136
	*(*int32)(unsafe.Add(a, uint32(aM))) = 3
	if et != 67 {
		goto dw
	}
	aN = -32
dx:
	ih = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[105])))
	if ih != base.I32_trunc_sat_f64_u(bz) {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106]))) = 0
dy:
	c7 = aN + 4
	if c7 != 0 {
		aN = c7
		goto dx
	}
dw:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qQ
	Fn10112(m, O, 3, b+352)
	a = m.M
	eu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(O)
	qR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eu
	Fn9643(m, b+5920, b+336, b+320)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if base.I32_wrap_i64(ev) != 4 {
		goto dz
	}
	ew = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ew
	ex = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ex
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	Fn9070(m, b+5920, 1, b+288, b+272)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qX
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	f = rQ
	goto b
cP:
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qp
	Fn9872(m, b+5920, b+528)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qr
	goto cQ
aC:
	goto dt
aA:
	bz = eT
	et = k & -129
	goto aC
cR:
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qw
	hX = Fn10149(m, b+512, b+496)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	if hX == 1 {
		J = eS
		goto cS
	}
	eT = eS
	goto aA
B:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = eo
	goto C
cW:
	if aH&-129 != 67 {
		goto dA
	}
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ek
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = el
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = el
	Fn9060(m, b+5920, b+448, b+432)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qA
	goto aB
cX:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto C
dA:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = em
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = en
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = en
	Fn9878(m, b+5920, b+480, b+464)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qE
	goto aB
du:
	ie = Fn10019(m, c5, 72)
	a = m.M
	O = ie
	goto dv
dz:
	if ev == 1 {
		c8 = b + 3568
		goto dB
	}
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qZ
	Fn9067(m, b+5920, b+304)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	c8 = b + 5920
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	rR = *(*float64)(unsafe.Add(a, uint32(c8)))
	eU = base.F64_add(rR, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = eU
	f = eU
	goto b
cr:
	ip = Fn10019(m, da, 72)
	a = m.M
	w = ip
	goto cs
}
