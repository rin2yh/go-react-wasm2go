package p60

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p59"
	"unsafe"
)

func Fn1105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, I, gv, gw, gx, gy, gz, gA, gB, gC, bQ, bR, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, aw, gN, gO, J, ax, gP, gQ, bS, gR, D int64
	var gS, gT, gU, gV, bT, bU, bV, bW, gW, gX, gY, bX, bY, gZ, g0, g1 int64
	var g2, bZ, o, b0, b1, g3, g4, g5, g6, b2, g7, b3, g8, g9, ha, hb int64
	var K, X, b4, b5, p, hc, hd, he, hf, q, b6, b7, hg, hh, b8, b9 int64
	var hi, ca, hj, cb, cc, ay, az, hk, cd, hl, Y, hm, hn, ho, hp, ce int64
	var hq, hr, hs, cf, cg, ht, hu, hv, hw, r, hx, hy, hz, hA, s, ch int64
	var ci, hB, hC, hD, hE, hF, hG, hH, cj, ck, hI, cl, hJ, aA, aB, cm int64
	var hK, hL, hM, hN, hO, cn, hP, hQ, co, hR, hS, cp, hT, hU, hV, hW int64
	var cq, hX, hY, hZ, h0, h1, h2, h3, h4, cr, cs, ct, h5, aC, cu, cv int64
	var cw, h6, aD, cx, cy, cz, h7, aE, cA, h8, aF, cB, cC, h9, ia, cD int64
	var cE, cF, cG, ib, ic, id, ie, ig, ih, cH, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, is, aG, it, iu, iv, iw, ix, iy, iz, cI, cJ, cK int64
	var cL, cM, cN, iA, iB, iC, iD, iE, iF, iG, iH, cO, iI, iJ, iK, iL int64
	var iM, cP, cQ, cR, cS, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, cT, i3, i4, i5, i6, i7, t, cU, Z, i8, cV int64
	var cW, cX, cY, aH, aI, cZ, c0, i9, ja, jb, jc, jd, je, c1, c2, c3 int64
	var c4, jf, jg, jh, ji, jj, jk, jl, jm, c5, aa, jn, c6, c7, c8, c9 int64
	var jo, jp, da, db, jq, jr, js, jt, dc, dd, ab, ju, jv, jw, jx, jy int64
	var jz, jA, jB, de, df, jC, dg, jD, jE, aJ, dh, di, jF, jG, dj, dk int64
	var aK, dl, ac, u, aL, dm, dn, jH, jI, jJ, jK, do, dp, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, dq, dr, jX, ds, jY, jZ, j0 int64
	var j1, j2, aM, dt, du, v, dv, dw, j3, j4, j5, j6, dx, dy, j7, j8 int64
	var j9, ka, dz, dA, kb, dB, kc, kd, ke, kf, kg, dC, kh, ki, kj, kk int64
	var aN, kl, km, kn, dD, ko, dE, dF, kp, kq, aO, aP, ad, dG, dH, kr int64
	var ks, kt, ku, dI, kv, kw, dJ, dK, aQ, aR, kx, ky, kz, kA, kB, kC int64
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, dL, dM, kP, kQ int64
	var kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, dN, k1, k2, k3, k4, k5 int64
	var k6, k7, k8, k9, w, dO, dP, la, lb, lc, ld, x, dQ, dR, le, dS int64
	var lf, lg, lh, li, aS, dT, dU, lj, lk, dV, dW, aT, dX, ae, y, aU int64
	var dY, dZ, ll, lm, ln, lo, d0, d1, lp, lq, lr, ls, lt, lu, d2, d3 int64
	var lv, lw, lx, ly, d4, d5, lz, d6, lA, lB, lC, lD, lE, aV, d7, d8 int64
	var z, d9, ea, lF, lG, lH, lI, eb, ec, lJ, lK, lL, lM, ed, ee, lN int64
	var ef, lO, lP, lQ, lR, lS, lT, lU, eg, lV, lW, lX, lY, aW, lZ, l2 int64
	var l3, eh, l4, ei, ej, l5, l6, aX, aY, af, ek, el, l7, l8, l9, ma int64
	var em, mb, mc, en, eo, aZ, a0, md, me, mf, mg, mh, mi, mj, mk, ml int64
	var mm, ep, eq, mn, mo, mp, mq, mr, ms, mt, mu, er, es, mv, mw, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, et, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, mP, A, eu, ev, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ int64
	var m0, m1, m2, ew, m3, m4, a1, a2, m5, m6, m7, m8, m9, na, nb, nc int64
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, ex int64
	var np, b, a3, ag, a4, nq, ey, nr, ez, eA, eB, eC, eD, eE, ns, ah int32
	var nt, nu, a5, nv, eF, eG, nw, eH, nx, ny, nz, l, nA, eI, eJ, eK int32
	var eL, eM, eN, a6, eO, nB, eP, eQ, eR, nC, a7, nD, nE, a8, a9, ba int32
	var eS, eT, eU, bb, nF, eV, bc, nG, nH, nI, eW, nJ, nK, eX, L, eY int32
	var eZ, N, ai, e0, e1, k, d, e, bd, nL, be, e2, bf, f, bg, e3 int32
	var nM, nN, e4, nO, bh, nP, nQ, nR, e5, nS, nT, aj, E, bi, e6, e7 int32
	var e8, e9, fa, fb, bj, nU, nV, nW, nX, fc, bk, h, fd, nY, nZ, fe int32
	var n0, bl, n1, n2, n3, ff, n4, n5, n6, O, n7, n8, n9, P, ak, oa int32
	var i, fg, ob, oc, od, oe, of, og, oh, oi, oj, ok, fh, fi, bm, al int32
	var ol, om, on, oo, F, fj, op, am, oq, or, fk, fl, bn, an, os, ot int32
	var ou, ov, G, fm, ow, ao, bo, fn, ap, aq, ox, oy, oz, oA, ar, as int32
	var fo, oB, oC, oD, oE, oF, oG, at, au, fp, fq, oH, oI, oJ, fr, bp int32
	var av, bq, j, oK, fs, oL, oM, ft, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, B, o0, fu, fv, br, o1, o2, o3, fw, o4, o5 int32
	var o6, o7, o8, fx, bs, o9, pa, pb, fy, pc, pd, pe, fz, pf, Q, pg int32
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, fA, fB, pu int32
	var fC, fD, fE, pv, bt, pw, px, bu, bv, py, bw, pz, pA, pB, fF, pC int32
	var fG, bx, R, by, g, fH, fI, pD, pE, fJ, pF, C, pG, fK, fL, bz int32
	var pH, pI, pJ, fM, pK, pL, pM, pN, pO, fN, bA, pP, pQ, pR, fO, pS int32
	var pT, pU, fP, pV, S, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6 int32
	var p7, p8, p9, fQ, fR, qa, fS, fT, fU, qb, bB, qc, qd, bC, bD, qe int32
	var bE, qf, qg, qh, fV, qi, bF, qj, bG, bH, bI, bJ, bK, bL, bM, T int32
	var qk, fW, ql, fX, fY, qm, qn int32
	var fZ, f0, qo, f1, f2, f3, f4, qp, f5, f6, qq, f7, f8, f9, qr, n float64
	var bN, H, qs, ga, gb, qt, qu, qv, qw, gc, gd, qx, qy, qz, U, V float64
	var W, qA, ge, gf, qB, qC, qD, gg, qE, gh, gi, qF, gj, gk, qG, qH float64
	var gl, gm, gn, qI, gp, gq, qJ, gr, gs, qK, qL, gt, gu, qM, bO, bP float64
	_ = nu
	c = 0
	np = m.G0
	b = np - 4000
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if a3 != 0 {
		goto az
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= a4 {
		goto aA
	}
	aw = -2251799813685248
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(aw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(aw))
	a5 = a4
P:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = gO
	if a5 < 2 {
		ax = -2251799813685248
		goto Q
	}
	nv = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	J = *(*int64)(unsafe.Add(a, uint32(l1+nv)+176))
	if 18444492273895866367 < uint64(J) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = J
R:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = gQ
	eG = 0
	nw = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = nw + ag
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(eH)+96)))
	qo = *(*float64)(unsafe.Add(a, uint32(eH)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bS
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gR
	Fn10157(m, b+3936, b+2768, 484224, 4466688)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = D
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gT
	Fn9881(m, b+3456, b+2752, b+2736)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gV
	Fn9115(m, b+3920, b+2720)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bT
	f1 = base.F64_convert_i32_u(ag)
	f2 = float64(0)
	bU = 37
	l = 0
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nA != 1 {
		a8 = l
		a9 = ag
		f5 = f2
		bX = D
		f6 = f1
		bY = bU
		ba = eG
		eS = l
		eT = l
		eU = l
		bb = l
		goto aD
	}
	eI = ag
	f3 = f2
	bV = D
	f4 = f1
	bW = bU
	eJ = eG
	eK = l
	eL = l
	eM = l
	eN = l
aE:
	a6 = l1 + 64
aF:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = eO
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if nB == eO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	gW = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if gW == 38 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
aI:
	a7 = a6
aJ:
	gX = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = gY
	nD = *(*int32)(unsafe.Add(a, _consts[1]))
	nE = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nE == 1 {
		goto aF
	}
	a8 = nD
	a9 = eI
	f5 = f3
	bX = bV
	f6 = f4
	bY = bW
	ba = eJ
	eS = eN
	eT = eM
	eU = eL
	bb = eK
aD:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g2
	Fn9150(m, b+3888, b+2704, b+2688, a8)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, _consts[0]))
	qq = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	bc = eV + base.I32_trunc_sat_f64_u(qq)
	nG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(nG) < 3 {
		goto aK
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 2 < uint32(nH) {
		goto aL
	}
aK:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bZ
b:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 1 < uint64(b1+-1) {
		goto aM
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	f8 = float64(0)
	if base.F64_gt(f7, f8)|base.F64_lt(f7, f8) == 1 {
		goto S
	}
T:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = m4
	bG = 1
	bH = a9
	bO = f5
	a1 = bX
	bP = f6
	a2 = bY
	bI = ba
	bJ = eS
	bK = eT
	bL = eU
	bM = bb
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bG
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = m8
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = a2
	*(*float64)(unsafe.Add(a, uint32(l1)+216)) = bP
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = a1
	*(*float64)(unsafe.Add(a, uint32(l1)+200)) = bO
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(l1)+296)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(l1)+304)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(l1)+312)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(l1)+320)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(l1)+336)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(l1)+328)) = nm
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = bI
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = bM
	*(*int32)(unsafe.Add(a, uint32(l1)+356)) = bL
	*(*int32)(unsafe.Add(a, uint32(l1)+352)) = bK
	*(*int32)(unsafe.Add(a, uint32(l1)+348)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l1)+344)) = bH
	T = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if T == 0 {
		goto e
	}
	qk = 0
	fW = *(*int32)(unsafe.Add(a, _consts[2]))
	if fW == qk {
		goto e
	}
	if uint32(T) < uint32(fW) {
		goto aN
	}
	ql = *(*int32)(unsafe.Add(a, _consts[3]))
	fX = int32(uint32(T) >> 5)
	fY = ql + fX&134217472 + fX&224
	nn = *(*int64)(unsafe.Add(a, uint32(fY)))
	no = *(*int64)(unsafe.Add(a, uint32(fY)+16))
	if nn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(T)>>4)))%64))&(no^-1) == 0 {
		goto e
	}
aN:
	qm = *(*int32)(unsafe.Add(a, _consts[4]))
	qn = 1
	*(*uint8)(unsafe.Add(a, uint32(qm+int32(uint32(T)>>9)))) = uint8(qn)
e:
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	*(*int64)(unsafe.Add(a, uint32(l0))) = ex
f:
	m.G0 = b + 4000
	return
V:
	b4 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(b4) {
		goto aO
	}
	b5 = b4
aP:
	e1 = l1 + 48
	k = l1 + 64
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + L
	bd = d + N
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	H = base.F64_convert_i32_u(L)
	e2 = nL
	bf = eY
	f = eZ
	bg = e0
aQ:
	switch e2 + -2 {
	case 0:
		fr = bf
		bp = f
		av = bg
		goto W
	case 1:
		fG = bf
		bx = f
		R = bg
		goto X
	default:
	}
	if X&4294967295 != 72 {
		goto aR
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if e3 <= f {
		goto g
	}
	if uint32(e3) <= uint32(f) {
		goto h
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(nM) <= uint32(f) {
		goto h
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+nN+f<<3)))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = p
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = b9
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = hi
	if base.I32_wrap_i64(b9) != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(N)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ca
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hj
	Fn9424(m, b+3904, b+2592, f)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
aT:
	aj = f + 1
j:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cb
	E = 0
	bi = 2
	e6 = Fn10106(m, E, bi)
	a = m.M
	e7 = d + e6
	*(*int32)(unsafe.Add(a, uint32(e7))) = E
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(e6)
	e8 = Fn10106(m, E, bi)
	a = m.M
	e9 = d + e8
	*(*int32)(unsafe.Add(a, uint32(e9))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(e8)
	fa = Fn10106(m, E, bi)
	a = m.M
	fb = d + fa
	*(*int32)(unsafe.Add(a, uint32(fb))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(fa)
	az = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = az
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = hk
	if az == 0 {
		goto Y
	}
	if az != 7 {
		goto aU
	}
	qt = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.I32_trunc_sat_f64_u(qt) == 0 {
		goto Y
	}
aU:
	bj = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = H
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	qu = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cd
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hl
	Fn10157(m, b+3792, b+2576, 6328, 4466760)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Y
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hn
	Fn9881(m, b+3376, b+2560, b+2544)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hp
	Fn10112(m, bj, 0, b+2528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bj))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(bj)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ce
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hs
	Fn9891(m, b+3760, b+2512, b+2496)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cf
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3768)))
	if cg == 72 {
		goto aV
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hu
	Fn9115(m, b+3744, b+2480)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hw
	Fn10116(m, b+2464)
	a = m.M
aV:
	qv = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	fc = base.I32_trunc_sat_f64_u(qv)
	bk = d + fc
	h = 0
Z:
	if cg != 72 {
		goto aW
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fd <= h {
		goto k
	}
	if uint32(fd) <= uint32(h) {
		goto l
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(nY) <= uint32(h) {
		goto l
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+nZ+h<<3)))
	if r == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(r) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = r
m:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ck
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hI
	if base.I32_wrap_i64(ck) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(fc)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hJ
	Fn9424(m, b+3696, b+656, h)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
aY:
	O = h + 1
n:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = H
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	qz = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cm
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hK
	Fn10157(m, b+3632, b+640, 6328, 4466832)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hO
	U = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	Fn10157(m, b+3472, b+624, 130592, 4466904)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hQ
	co = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	V = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	Fn10157(m, b+3472, b+608, 149184, 4466976)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hS
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	W = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	P = b + 3312
	ak = b + 592
	oa = m.G0
	i = oa - 48
	m.G0 = i
	fg = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if fg == 6 {
		goto aZ
	}
	if fg != 33 {
		goto a0
	}
	hT = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hU
	Fn8721(m, i+32, i+16)
	a = m.M
	hV = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = hW
	Fn8779(m, P, i)
	a = m.M
aa:
	m.G0 = i + 48
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cq+-1) {
		goto a1
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	gf = float64(0)
	if base.F64_gt(ge, gf)|base.F64_lt(ge, gf) == 1 {
		goto ab
	}
ac:
	Fn10017(m, 42, 243456)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = gC
	fZ = *(*float64)(unsafe.Add(a, uint32(l1)+200))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	f0 = *(*float64)(unsafe.Add(a, uint32(l1)+216))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gM
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+352))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	if 2 <= uint32(a3+-2) {
		goto a2
	}
	L = eE
	n = fZ
	K = bQ
	bN = f0
	X = bR
	eY = ez
	eZ = eD
	N = eC
	ai = eB
	e0 = eA
	goto V
aA:
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	I = *(*int64)(unsafe.Add(a, uint32(l1+nq)+168))
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3472)) = I
		a5 = a4
		goto P
	}
	if I&4398046511104 == 0 {
		aw = I
		goto aB
	}
	ey = b + 3472
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ey))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	a5 = nr
	goto P
a2:
	if a3 == 1 {
		eI = eE
		f3 = fZ
		bV = bQ
		f4 = f0
		bW = bR
		eJ = ez
		eK = eA
		eL = eB
		eM = eC
		eN = eD
		goto aE
	}
	ns = m.G0
	ah = ns - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(ah))) = 33554836
	nt = *(*int32)(unsafe.Add(a, _consts[6]))
	nu = Fn9991(m, nt, 33554854, ah)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(ax)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(ax))
	goto R
aC:
	if J&4398046511104 == 0 {
		ax = J
		goto Q
	}
	eF = b + 3472
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(eF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	goto R
a:
	return
aG:
	nC = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = nC
	goto aI
aH:
	qp = *(*float64)(unsafe.Add(a, uint32(a6)))
	eP = base.I32_trunc_sat_f64_u(qp)
	if eP != 0 {
		goto a3
	}
	eQ = 2
a4:
	*(*int32)(unsafe.Add(a, _consts[1])) = eQ
	if eP != 0 {
		goto a5
	}
	eR = l1 + 48
a6:
	a7 = eR
	goto aJ
a3:
	eQ = 1
	goto a4
a5:
	eR = a6
	goto a6
aL:
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	o = *(*int64)(unsafe.Add(a, uint32(eV+nI)+16))
	if o == 0 {
		b0 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b0
		*(*int64)(unsafe.Add(a, uint32(b)+3424)) = b0
		goto b
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3424)) = o
		goto b
	}
	if o&4398046511104 != 0 {
		eW = b + 3424
		*(*int64)(unsafe.Add(a, uint32(eW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
S:
	if a8 != 2 {
		goto a7
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	goto f
aM:
	if b1 == 0 {
		goto T
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g4
	nJ = Fn10003(m, b+2672)
	a = m.M
	if nJ == 0 {
		goto T
	}
	goto S
a7:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = b2
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	qr = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if base.I32_wrap_i64(b3) == 72 {
		goto a8
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g9
	Fn9115(m, b+3952, b+2656)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hb
	Fn10116(m, b+2640)
	a = m.M
a8:
	eX = 0
	L = a9
	n = qr
	K = g7
	bN = f9
	X = b3
	eY = ba
	eZ = eX
	N = base.I32_trunc_sat_f64_u(f9)
	ai = eX
	e0 = bb
	goto V
aO:
	b5 = 9221120237041090560
	goto aP
o:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if mY != 0 {
		goto a9
	}
	qM = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	if base.I32_trunc_sat_f64_u(qM) == 0 {
		goto ba
	}
a9:
	Fn10117(m)
	a = m.M
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = m0
	Fn9116(m, b+3472, b+672)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
ba:
	if bF == 0 {
		goto bb
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m2
	goto f
p:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(k))) = mX
	bG = 2
	bH = L
	bO = n
	a1 = K
	bP = bN
	a2 = X
	bI = bv
	bJ = bp
	bK = N
	bL = ai
	bM = av
	goto U
q:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(k))) = mV
	bG = 3
	bH = L
	bO = n
	a1 = K
	bP = bN
	a2 = X
	bI = bD
	bJ = bx
	bK = N
	bL = ai
	bM = R
	goto U
bc:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = mT
	bF = 1
	goto o
X:
	by = d + R
	g = fG
c:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fH == 3 {
		fQ = g
		goto ad
	}
	fI = *(*int32)(unsafe.Add(a, uint32(by)))
	if fI <= g {
		e2 = fH
		bf = g
		f = bx
		bg = R
		goto aQ
	}
	if uint32(fI) <= uint32(g) {
		goto r
	}
	pD = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if uint32(pD) <= uint32(g) {
		goto r
	}
	pE = *(*int32)(unsafe.Add(a, uint32(by)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+pE+g<<3)))
	if x == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(x) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = x
s:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dR
	le = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = le
	if base.I32_wrap_i64(dR) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(R)
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dS
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lf
	Fn9424(m, b+3472, b+2048, g)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lh
be:
	li = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = li
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dT
	gn = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	C = base.I32_wrap_i64(dT)
	if uint32(C+-80) < 12 {
		aU = aS
		goto ae
	}
	dU = 0
	if C == 72 {
		ae = dU
		goto af
	}
	if C == 195 {
		ae = dU
		goto af
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lk
	Fn9115(m, b+3472, b+2032)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dV
	Fn10116(m, b+2016)
	a = m.M
	qI = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	fK = base.I32_trunc_sat_f64_u(qI)
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	dX = aT & 4294967295
	if dX != 0 {
		goto ag
	}
	if fK != 0 {
		goto ag
	}
	ae = aT
af:
	if C != 72 {
		aU = ae
		goto ae
	}
	fL = base.I32_trunc_sat_f64_u(gn)
	bz = d + fL
	pH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if pH == 0 {
		goto t
	}
	pI = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if pI == 0 {
		goto t
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+pJ)))
	if y == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(y) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = y
u:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d5
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lz
	if base.I32_wrap_i64(d5) != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(fL)
	d6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d6
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lA
	Fn9424(m, b+3472, b+2000, 0)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lC
bg:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lE
	aV = ae
ah:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d7
	if C != 72 {
		goto bh
	}
	fN = base.I32_trunc_sat_f64_u(gn)
	bA = d + fN
	pP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(pP) < 2 {
		goto v
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(pQ) <= 1 {
		goto v
	}
	pR = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+pR)+8))
	if z == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(z) {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = z
w:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ee
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = lN
	if base.I32_wrap_i64(ee) != 0 {
		goto bj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(fN)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ef
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lO
	Fn9424(m, b+3472, b+1824, 1)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = lQ
bj:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lS
ai:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lU
	fP = 0
	eg = aV
bk:
	if eg != 0 {
		goto bl
	}
	if fP == 0 {
		goto bm
	}
bl:
	Fn10117(m)
	a = m.M
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lW
	Fn9116(m, b+3472, b+1808)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
bm:
	S = g + 1
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lY
	Fn10157(m, b+3472, b+1792, 484944, 4468128)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aW
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lZ
	if 1 < uint64(aW+-1) {
		goto bn
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	gq = float64(0)
	if base.F64_gt(gp, gq)|base.F64_lt(gp, gq) != 1 {
		g = S
		goto c
	}
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = H
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	qJ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eh
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = l4
	Fn10157(m, b+3472, b+1760, 484256, 4468200)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ei
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = l6
	Fn10157(m, b+3472, b+1744, 484944, 4468272)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aY
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = af
	ek = 4692652130551463936
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aX
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ek
	Fn9876(m, b+3504, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if p1 != 6 {
		goto bp
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ma
	Fn8778(m, b+2800, b+1584)
	a = m.M
	em = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(em+-1) {
		goto bq
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	gs = float64(0)
	if base.F64_gt(gr, gs)|base.F64_lt(gr, gs) == 1 {
		goto aj
	}
ak:
	er = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = er
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = my
	Fn9870(m, b+3472, b+1472, b+1456, b+1440)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mA
br:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = mC
bs:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = mE
	Fn9115(m, b+3472, b+1424)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mG
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = et
	p9 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if p9 != 3 {
		bC = 0
		bD = S
		goto bt
	}
	fQ = S
ad:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = fR
	qa = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if qa == fR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	mH = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if mH == 38 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
bw:
	bB = k
bx:
	mI = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = mJ
	qc = *(*int32)(unsafe.Add(a, _consts[1]))
	qd = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if qd == 3 {
		goto ad
	}
	bC = qc
	bD = fQ
bt:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mN
	Fn9150(m, b+3472, b+1408, b+1392, bC)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mP
	qL = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	bE = d + base.I32_trunc_sat_f64_u(qL)
	qf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(qf) < 3 {
		goto x
	}
	qg = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if uint32(qg) <= 2 {
		goto x
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+qh)+16))
	if A == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(A) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = A
y:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(ev+-1) {
		goto bz
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	gu = float64(0)
	if base.F64_gt(gt, gu)|base.F64_lt(gt, gu) == 1 {
		goto al
	}
	goto q
W:
	bq = d + av
	j = fr
d:
	oK = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if oK == 2 {
		fA = j
		goto am
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fs <= j {
		goto bA
	}
	if uint32(fs) <= uint32(j) {
		goto z
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(oL) <= uint32(j) {
		goto z
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+oM+j<<3)))
	if t == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(t) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = t
A:
	df = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = df
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jC
	if base.I32_wrap_i64(df) != 0 {
		goto bC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(av)
	dg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dg
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jD
	Fn9424(m, b+3808, b+1360, j)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
bC:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = jE
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aJ
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dh
	gg = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	B = base.I32_wrap_i64(dh)
	if uint32(B+-80) < 12 {
		aL = aJ
		goto an
	}
	di = 0
	if B == 72 {
		ac = di
		goto ao
	}
	if B == 195 {
		ac = di
		goto ao
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jG
	Fn9115(m, b+3472, b+1344)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dj
	Fn10116(m, b+1328)
	a = m.M
	qE = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	fu = base.I32_trunc_sat_f64_u(qE)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	dl = aK & 4294967295
	if dl != 0 {
		goto ap
	}
	if fu != 0 {
		goto ap
	}
	ac = aK
ao:
	if B != 72 {
		aL = ac
		goto an
	}
	fv = base.I32_trunc_sat_f64_u(gg)
	br = d + fv
	o1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if o1 == 0 {
		goto B
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if o2 == 0 {
		goto B
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+o3)))
	if u == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(u) {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = u
C:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dr
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jX
	if base.I32_wrap_i64(dr) != 0 {
		goto bE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(fv)
	ds = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ds
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jY
	Fn9424(m, b+3472, b+1312, 0)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = j0
bE:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = j2
	aM = ac
aq:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dt
	if B != 72 {
		goto bF
	}
	fx = base.I32_trunc_sat_f64_u(gg)
	bs = d + fx
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(o9) < 2 {
		goto D
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uint32(pa) <= 1 {
		goto D
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+pb)+8))
	if v == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(v) {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = v
E:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dA
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = kb
	if base.I32_wrap_i64(dA) != 0 {
		goto bH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(fx)
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dB
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kc
	Fn9424(m, b+3728, b+1136, 1)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
bH:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ke
ar:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kg
	fz = 0
	dC = aM
bI:
	if dC != 0 {
		goto bJ
	}
	if fz == 0 {
		goto bK
	}
bJ:
	Fn10117(m)
	a = m.M
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ki
	Fn9116(m, b+3472, b+1120)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
bK:
	Q = j + 1
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kk
	Fn10157(m, b+3472, b+1104, 468256, 4467264)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aN
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kl
	if 1 < uint64(aN+-1) {
		goto bL
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	gi = float64(0)
	if base.F64_gt(gh, gi)|base.F64_lt(gh, gi) != 1 {
		j = Q
		goto d
	}
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = H
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	qF = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dD
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ko
	Fn10157(m, b+3472, b+1072, 484256, 4467336)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dE
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kq
	Fn10157(m, b+3472, b+1056, 468256, 4467408)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aP
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ad
	dG = 4692652130551463936
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dG
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aO
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dG
	Fn9876(m, b+3552, b+1040, b+1024, b+1008, b+992)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if pl != 6 {
		goto bN
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ku
	Fn8778(m, b+3024, b+896)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(dI+-1) {
		goto bO
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) == 1 {
		goto as
	}
at:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dL
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kS
	Fn9870(m, b+3472, b+784, b+768, b+752)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = kU
bP:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = kW
bQ:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kY
	Fn9115(m, b+3472, b+736)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = k0
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dN
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if pt != 2 {
		bu = 0
		bv = Q
		goto bR
	}
	fA = Q
am:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = fB
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if pu == fB {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	k1 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if k1 == 38 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
bU:
	bt = k
bV:
	k2 = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = k3
	pw = *(*int32)(unsafe.Add(a, _consts[1]))
	px = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if px == 2 {
		goto am
	}
	bu = pw
	bv = fA
bR:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k7
	Fn9150(m, b+3472, b+720, b+704, bu)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = k9
	qH = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	bw = d + base.I32_trunc_sat_f64_u(qH)
	pz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(pz) < 3 {
		goto F
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(pA) <= 2 {
		goto F
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+pB)+16))
	if w == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(w) {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = w
G:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(dP+-1) {
		goto bX
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) == 1 {
		goto au
	}
	goto p
h:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = b8
	goto i
g:
	bF = base.B2i32(ai == 2)
	goto o
aR:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hd
	Fn9207(m, b+3472, b+2624)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = hf
	qs = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	bh = d + base.I32_trunc_sat_f64_u(qs)
	nP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(nP) < 3 {
		goto H
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if uint32(nQ) <= 2 {
		goto H
	}
	nR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+nR)+16))
	if q == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(q) {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = q
I:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(b7+-1) {
		goto bZ
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	gb = float64(0)
	if base.F64_gt(ga, gb)|base.F64_lt(ga, gb) != 1 {
		aj = f
		goto j
	}
	goto g
aS:
	if p&4398046511104 != 0 {
		e4 = b + 3472
		*(*int64)(unsafe.Add(a, uint32(e4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
H:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = b6
	goto I
bY:
	if q&4398046511104 != 0 {
		e5 = b + 3392
		*(*int64)(unsafe.Add(a, uint32(e5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto I
bZ:
	if b7 == 0 {
		aj = f
		goto j
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hh
	nS = Fn10003(m, b+2608)
	a = m.M
	if nS == 0 {
		aj = f
		goto j
	}
	goto g
Y:
	Fn10017(m, 42, 97192)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cj
	goto m
k:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if hD != 0 {
		goto b0
	}
	qx = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.I32_trunc_sat_f64_u(qx) == 0 {
		goto b1
	}
b0:
	Fn10117(m)
	a = m.M
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hF
	Fn9116(m, b+3472, b+2416)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
b1:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = hH
	qy = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	fr = 0
	bp = aj
	av = base.I32_trunc_sat_f64_u(qy)
	goto W
aW:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hy
	Fn9207(m, b+3472, b+2448)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hA
	qw = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	bl = d + base.I32_trunc_sat_f64_u(qw)
	n1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(n1) < 3 {
		goto J
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(n2) <= 2 {
		goto J
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+n3)+16))
	if s == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(s) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = s
K:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(ci+-1) {
		goto b3
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	gd = float64(0)
	if base.F64_gt(gc, gd)|base.F64_lt(gc, gd) != 1 {
		O = h
		goto n
	}
	goto k
aX:
	if r&4398046511104 != 0 {
		fe = b + 3472
		*(*int64)(unsafe.Add(a, uint32(fe)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fe))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
J:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ch
	goto K
b2:
	if s&4398046511104 != 0 {
		ff = b + 3328
		*(*int64)(unsafe.Add(a, uint32(ff)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ff))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto K
b3:
	if ci == 0 {
		O = h
		goto n
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hC
	n4 = Fn10003(m, b+2432)
	a = m.M
	if n4 == 0 {
		O = h
		goto n
	}
	goto k
aZ:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	ob = *(*int32)(unsafe.Add(a, _consts[0]))
	qA = *(*float64)(unsafe.Add(a, uint32(ak)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob+base.I32_trunc_sat_f64_u(qA))))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(int32(uint32(od)>>4) & 1)
	goto aa
a0:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	goto aa
ab:
	Fn9120(m, b+3600, 4)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h0
	Fn10157(m, b+3584, b+560, 376, 4467048)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h4
	Fn9306(m, b+3472, b+544, b+528)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	cr = cn + -1
	if 3 < uint64(cr) {
		goto L
	}
	switch base.I32_wrap_i64(cr) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto b4
	}
	cs = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(cs) {
		goto b5
	}
	ct = cs
b6:
	aC = ct
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aC
	cu = co + -1
	if 3 < uint64(cu) {
		goto M
	}
	switch base.I32_wrap_i64(cu) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto b7
	}
	cv = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(cv) {
		goto b8
	}
	cw = cv
b9:
	aD = cw
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aD
	cx = cp + -1
	if 3 < uint64(cx) {
		goto N
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto ca
	}
	cy = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(cy) {
		goto cb
	}
	cz = cy
cc:
	aE = cz
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aE
	cA = K + -1
	if 3 < uint64(cA) {
		goto O
	}
	switch base.I32_wrap_i64(cA) {
	default:
		aF = b5
	case 1, 2:
		goto O
	case 3:
		goto cd
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aF
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cC
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	Fn9895(m, b+3664, b+512, b+496, b+480, 4, b+3280)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if oi == 0 {
		goto ce
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cE
	cF = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cG
	Fn9303(m, b+3472, b+464, b+448, -378767545)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ic
	ok = 2
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(fh<<1)+uint32(_consts[8]))))
	bm = fh * 12
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[9])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[10])))
	if uint32(ol) <= uint32(al) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[9]))) = al + fi
	om = *(*int32)(unsafe.Add(a, _consts[11]))
	on = 72
	*(*uint8)(unsafe.Add(a, uint32(om+int32(uint32(al)>>4)))) = uint8(on)
	F = al
cg:
	fj = 0
	op = *(*int32)(unsafe.Add(a, _consts[0]))
	am = op + F
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ok
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = fj
	id = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ie
	Fn10109(m, F, 0, b+432)
	a = m.M
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ih
	Fn10109(m, F, 1, b+416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(F)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = im
	Fn9870(m, b+3472, b+400, b+384, b+368)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = io
ch:
	oy = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	if oy == 0 {
		goto ci
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cJ
	cK = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	Fn9303(m, b+3472, b+272, b+256, -378767545)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iD
	Fn9870(m, b+3472, b+240, b+224, b+208)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = iF
cj:
	oC = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if oC == 0 {
		goto ck
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cQ
	cR = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	Fn9303(m, b+3472, b+144, b+128, -378767545)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iQ
	Fn10157(m, b+3616, b+112, 129664, 4467120)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iW
	Fn9870(m, b+3472, b+96, b+80, b+64)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = iY
	h = O
	goto Z
a1:
	if cq == 0 {
		goto ac
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hY
	oe = Fn10003(m, b+576)
	a = m.M
	if oe == 0 {
		goto ac
	}
	goto ab
L:
	aC = cn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto av
b4:
	if base.F64_ge(U, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto L
	}
cl:
	h5 = Fn9997(m, U)
	a = m.M
	aC = h5
	goto av
b5:
	ct = 9221120237041090560
	goto b6
M:
	aD = co<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto aw
b7:
	if base.F64_ge(V, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto M
	}
cm:
	h6 = Fn9997(m, V)
	a = m.M
	aD = h6
	goto aw
b8:
	cw = 9221120237041090560
	goto b9
N:
	aE = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto ax
ca:
	if base.F64_ge(W, float64(0)) == 0 {
		goto cn
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto N
	}
cn:
	h7 = Fn9997(m, W)
	a = m.M
	aE = h7
	goto ax
cb:
	cz = 9221120237041090560
	goto cc
O:
	aF = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ay
cd:
	if base.F64_ge(n, float64(0))&base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto O
	}
	h8 = Fn9997(m, n)
	a = m.M
	aF = h8
	goto ay
ce:
	or = 2
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(fk<<1)+uint32(_consts[8]))))
	bn = fk * 12
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
	os = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	if uint32(os) <= uint32(an) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9]))) = an + fl
	ot = *(*int32)(unsafe.Add(a, _consts[11]))
	ou = 72
	*(*uint8)(unsafe.Add(a, uint32(ot+int32(uint32(an)>>4)))) = uint8(ou)
	G = an
cp:
	fm = 0
	ow = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = ow + G
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = or
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = fm
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iq
	bo = 0
	Fn10109(m, G, bo, b+352)
	a = m.M
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = is
	fn = 1
	Fn10109(m, G, fn, b+336)
	a = m.M
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(G)
	ap = Fn10049(m, be, 72)
	a = m.M
	aq = d + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	it = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iu
	Fn10109(m, ap, bo, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ix
	Fn9301(m, b+3472, b+304, b+288)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = iz
	goto ch
cf:
	oo = Fn10019(m, fi, 72)
	a = m.M
	F = oo
	goto cg
co:
	ov = Fn10019(m, fl, 72)
	a = m.M
	G = ov
	goto cp
ci:
	ar = Fn10049(m, be, 72)
	a = m.M
	as = d + ar
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar + 16
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = fo
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iH
	Fn10109(m, ar, fo, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(ar)
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iK
	Fn9301(m, b+3472, b+176, b+160)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = iM
	goto cj
ck:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i0
	Fn10157(m, b+3648, b+48, 129664, 4467192)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	at = Fn10049(m, be, 72)
	a = m.M
	au = d + at
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	fp = 16
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at + fp
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = fq
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i2
	Fn10109(m, at, fq, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(at)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b))) = i5
	Fn9301(m, b+3472, b+fp, b)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = i7
	h = O
	goto Z
cq:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ld
	bF = 1
	goto o
z:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = de
	goto A
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = H
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	qB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cU
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Z
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i8
	Fn9881(m, b+3472, b+2400, b+2384)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cV
	Fn10157(m, b+3472, b+2368, 6328, 4467552)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cX
	Fn10157(m, b+3472, b+2352, 434672, 4467624)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aH
	Fn10157(m, b+3472, b+2336, 221328, 4467696)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cZ
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = je
	Fn10157(m, b+3472, b+2320, 455032, 4467768)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c1
	Fn10157(m, b+3472, b+2304, 511768, 4467840)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c4
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c4
	Fn9933(m, b+3536, b+2288, b+2272, b+2256, b+2240, b+2224)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = H
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	qC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c5
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aa
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jn
	Fn9881(m, b+3472, b+2208, b+2192)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c6
	Fn10157(m, b+3472, b+2176, 6328, 4467912)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c8
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jp
	Fn10157(m, b+3472, b+2160, 317152, 4467984)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = da
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jt
	Fn10157(m, b+3472, b+2144, 268120, 4468056)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dd
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ab
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dd
	Fn9933(m, b+3472, b+2128, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = jB
	qD = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	fG = 0
	bx = bp
	R = base.I32_trunc_sat_f64_u(qD)
	goto X
bB:
	if t&4398046511104 != 0 {
		ft = b + 3472
		*(*int64)(unsafe.Add(a, uint32(ft)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ft))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto A
B:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dq
	goto C
ap:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jQ
	Fn9207(m, b+3776, b+1296)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jU
	Fn9207(m, b+3472, b+1280)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jW
	fz = base.B2i32(dl == 0) | base.B2i32(fu != 0)
	dC = aK
	goto bI
an:
	if B&-129 != 67 {
		goto cr
	}
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dm
	dn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dn
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dn
	Fn9060(m, b+3472, b+1232, b+1216)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jK
	aM = aL
	goto aq
bD:
	if u&4398046511104 != 0 {
		fw = b + 3472
		*(*int64)(unsafe.Add(a, uint32(fw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto C
cr:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = do
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dp
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dp
	Fn9878(m, b+3472, b+1264, b+1248)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jO
	aM = aL
	goto aq
D:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dz
	goto E
bF:
	if B&-129 != 67 {
		goto cs
	}
	dv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dv
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dw
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dw
	Fn9060(m, b+3472, b+1168, b+1152)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = j6
	goto ar
bG:
	if v&4398046511104 != 0 {
		fy = b + 3472
		*(*int64)(unsafe.Add(a, uint32(fy)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto E
cs:
	dx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dx
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dy
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	Fn9878(m, b+3472, b+1200, b+1184)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ka
	goto ar
bL:
	if aN == 0 {
		j = Q
		goto d
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kn
	ph = Fn10003(m, b+1088)
	a = m.M
	if ph == 0 {
		j = Q
		goto d
	}
	goto bM
bN:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kE
	Fn10157(m, b+3488, b+976, 96720, 6253224)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kM
	Fn9876(m, b+3472, b+960, b+944, b+928, b+912)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = kO
	goto bQ
as:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dJ
	Fn10157(m, b+3472, b+864, 96720, 4467480)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kC
	Fn9876(m, b+3712, b+848, b+832, b+816, b+800)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto bP
bO:
	if dI == 0 {
		goto at
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kw
	pm = Fn10003(m, b+880)
	a = m.M
	if pm == 0 {
		goto at
	}
	goto as
bS:
	pv = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = pv
	goto bU
bT:
	qG = *(*float64)(unsafe.Add(a, uint32(k)))
	fC = base.I32_trunc_sat_f64_u(qG)
	if fC != 0 {
		goto ct
	}
	fD = 2
cu:
	*(*int32)(unsafe.Add(a, _consts[1])) = fD
	if fC != 0 {
		goto cv
	}
	fE = e1
cw:
	bt = fE
	goto bV
ct:
	fD = 1
	goto cu
cv:
	fE = k
	goto cw
F:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dO
	goto G
bW:
	if w&4398046511104 != 0 {
		fF = b + 3008
		*(*int64)(unsafe.Add(a, uint32(fF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto G
au:
	if bu != 2 {
		j = bv
		goto d
	}
	goto cq
bX:
	if dP == 0 {
		goto p
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lb
	pC = Fn10003(m, b+688)
	a = m.M
	if pC == 0 {
		goto p
	}
	goto au
r:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dQ
	goto s
bd:
	if x&4398046511104 != 0 {
		fJ = b + 3472
		*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto s
t:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d4
	goto u
ag:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lu
	Fn9207(m, b+3472, b+1984)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d2
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lw
	Fn9207(m, b+3472, b+1968)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ly
	fP = base.B2i32(dX == 0) | base.B2i32(fK != 0)
	eg = aT
	goto bk
ae:
	if C&-129 != 67 {
		goto cx
	}
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dY
	dZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dZ
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dZ
	Fn9060(m, b+3472, b+1920, b+1904)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lo
	aV = aU
	goto ah
bf:
	if y&4398046511104 != 0 {
		fM = b + 3472
		*(*int64)(unsafe.Add(a, uint32(fM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto u
cx:
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d0
	d1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d1
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d1
	Fn9878(m, b+3472, b+1952, b+1936)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ls
	aV = aU
	goto ah
v:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ed
	goto w
bh:
	if C&-129 != 67 {
		goto cy
	}
	d9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d9
	ea = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ea
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ea
	Fn9060(m, b+3472, b+1856, b+1840)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lI
	goto ai
bi:
	if z&4398046511104 != 0 {
		fO = b + 3472
		*(*int64)(unsafe.Add(a, uint32(fO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto w
cy:
	eb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eb
	ec = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ec
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ec
	Fn9878(m, b+3472, b+1888, b+1872)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lM
	goto ai
bn:
	if aW == 0 {
		g = S
		goto c
	}
	l2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = l2
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = l3
	pX = Fn10003(m, b+1776)
	a = m.M
	if pX == 0 {
		g = S
		goto c
	}
	goto bo
bp:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mm
	Fn10157(m, b+3472, b+1664, 96720, 6253296)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ep
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ms
	Fn9876(m, b+3472, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = mu
	goto bs
aj:
	en = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = en
	Fn10157(m, b+3472, b+1552, 96720, 4468344)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aZ
	md = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mi
	Fn9876(m, b+3472, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mk
	goto br
bq:
	if em == 0 {
		goto ak
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mc
	p2 = Fn10003(m, b+1568)
	a = m.M
	if p2 == 0 {
		goto ak
	}
	goto aj
bu:
	qb = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = qb
	goto bw
bv:
	qK = *(*float64)(unsafe.Add(a, uint32(k)))
	fS = base.I32_trunc_sat_f64_u(qK)
	if fS != 0 {
		goto cz
	}
	fT = 2
cA:
	*(*int32)(unsafe.Add(a, _consts[1])) = fT
	if fS != 0 {
		goto cB
	}
	fU = e1
cC:
	bB = fU
	goto bx
cz:
	fT = 1
	goto cA
cB:
	fU = k
	goto cC
x:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = eu
	goto y
by:
	if A&4398046511104 != 0 {
		fV = b + 2784
		*(*int64)(unsafe.Add(a, uint32(fV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto y
al:
	if bC != 2 {
		g = bD
		goto c
	}
	goto bc
bz:
	if ev == 0 {
		goto q
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mR
	qi = Fn10003(m, b+1376)
	a = m.M
	if qi == 0 {
		goto q
	}
	goto al
bb:
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto f
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var gL, a, gM, gN, d, f, e, bv, bw, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, z, g, bx, ax, Q, i, by, gW, gX, gY, ay, gZ, g0, g1, g2 int32
	var g3, g4, ae, R, g5, bz, g6, g7, bA, az, g8, g9, ha, hb, hc, hd int32
	var bB, he, hf, bC, bD, aA, hg, hh, hi, hj, hk, hl, hm, hn, ho, aB int32
	var aC, bE, hp, hq, bF, hr, hs, ht, hu, hv, hw, bG, aD, hx, hy, hz int32
	var hA, hB, hC, hD, bH, aE, aF, aG, hE, hF, hG, af, aH, bI, bJ, hH int32
	var aI, aJ, bK, hI, hJ, hK, hL, hM, S, ag, bL, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, bM, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bN, aK, h int32
	var bO, h4, h5, h6, aL, h7, h8, h9, bP, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, bQ, it, iu, iv, iw int32
	var ix, iy, bR, bS, aM, iz, iA, iB, iC, iD, iE, iF, aN, bT, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, bU, aO, iP, iQ, iR, iS, iT, iU, iV int32
	var bV, bW, aP, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, bX, aQ, aR int32
	var aS, i6, i7, i8, ah, aT, bY, bZ, i9, aU, aV, b0, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, T, ai, b1, jk, jl, jm, jn, jo, jp, jq int32
	var jr, U, aj, b2, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, b3, aW, aX, aY, jF, jG, jH, ak, aZ, b4, b5, jI, a0, a1, b6 int32
	var jJ, jK, jL, b7, A, b8, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var V, al, b9, jW, jX, jY, jZ, j0, j1, ca, B, cb, j2, j3, j4, j5 int32
	var cc, C, cd, j6, j7, ce, D, cf, j8, j9, am, an, cg, ka, ch, ci int32
	var kb, kc, kd, ke, kf, kg, kh, a2, a3, ki, cj, j, kj, kk, ck, kl int32
	var km, cl, l, kn, ko, cm, kp, kq, kr, ks, kt, ku, kv, a4, E, kw int32
	var kx, ky, kz, W, X, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, k2 int32
	var c, cn, co, F, cp, cq, G, cr, cs, H, ct, cu, cv, I, cw, cx int64
	var cy, cz, cA, J, cB, cC, k3, k4, k5, k6, cD, cE, k7, k8, k9, la int64
	var n, lb, lc, ld, le, o, cF, cG, lf, lg, lh, li, lj, cH, cI, cJ int64
	var lk, cK, ll, lm, a5, cL, cM, ln, lo, cN, cO, a6, cP, lp, lq, lr int64
	var ls, lt, ao, p, a7, cQ, lu, lv, cR, cS, cT, lw, lx, ly, lz, cU int64
	var cV, lA, cW, lB, lC, lD, a8, lE, cX, cY, lF, lG, lH, lI, cZ, lJ int64
	var q, c0, c1, lK, lL, lM, lN, c2, c3, lO, lP, lQ, lR, c4, c5, lS int64
	var c6, lT, lU, lV, c7, c8, lW, lX, lY, Y, lZ, l3, l4, l5, l6, c9 int64
	var da, db, l7, l8, l9, dc, dd, de, df, dg, dh, di, dj, ma, mb, mc int64
	var md, dk, dl, me, mf, mg, mh, a9, mi, dm, mj, mk, dn, do, ml, mm int64
	var mn, mo, ba, mp, dp, mq, mr, ms, mt, mu, mv, mw, mx, dq, dr, my int64
	var mz, ds, dt, mA, mB, mC, mD, du, mE, mF, mG, r, bb, bc, mH, mI int64
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, dv, mX int64
	var mY, mZ, m0, m1, m2, m3, dw, m4, m5, dx, dy, m6, m7, K, dz, m8 int64
	var m9, dA, na, nb, dB, dC, dD, dE, nc, nd, ne, nf, dF, dG, ng, nh int64
	var ni, nj, nk, nl, nm, nn, dH, dI, no, np, nq, nr, ap, k, ns, dJ int64
	var nt, dK, dL, nu, nv, dM, dN, s, nw, nx, t, dO, dP, ny, nz, nA int64
	var nB, nC, L, dQ, dR, dS, nD, bd, nE, nF, nG, nH, nI, nJ, dT, dU int64
	var dV, dW, aq, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW int64
	var nX, nY, nZ, dX, dY, n0, n1, n2, n3, ar, n4, n5, n6, n7, n8, n9 int64
	var oa, be, ob, oc, dZ, d0, od, oe, d1, d2, d3, d4, of, og, oh, oi int64
	var d5, oj, u, d6, d7, ok, ol, om, on, d8, d9, oo, op, oq, or, os int64
	var ot, ea, eb, ou, ov, ec, ed, bf, bg, ow, ox, oy, oz, oA, oB, as int64
	var oC, oD, oE, oF, oG, oH, bh, oI, oJ, oK, ee, ef, eg, eh, ei, ej int64
	var ek, el, oL, oM, oN, oO, em, en, oP, oQ, oR, oS, eo, ep, oT, oU int64
	var oV, oW, oX, oY, oZ, o0, o1, o2, eq, er, o3, o4, o5, o6, es, et int64
	var o7, o8, o9, pa, eu, pb, v, ev, ew, pc, pd, pe, pf, ex, ey, pg int64
	var ph, pi, pj, ez, eA, pk, eB, pl, pm, pn, po, pp, eC, eD, pq, pr int64
	var Z, eE, ps, pt, eF, eG, eH, eI, pu, pv, eJ, pw, px, py, w, bi int64
	var bj, eK, eL, eM, eN, pz, pA, eO, pB, pC, pD, pE, pF, pG, pH, pI int64
	var eP, eQ, pJ, pK, eR, eS, eT, eU, pL, pM, eV, eW, pN, pO, pP, pQ int64
	var pR, pS, eX, pT, eY, eZ, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int64
	var e0, e1, p4, p5, p6, p7, e2, e3, p8, p9, qa, qb, qc, qd, e4, qe int64
	var e5, e6, qf, qg, qh, qi, qj, qk, ql, qm, e7, e8, qn, e9, qo, qp int64
	var qq, qr, qs, fa, fb, qt, qu, aa, fc, qv, qw, fd, fe, ff, fg, qx int64
	var qy, fh, qz, qA, qB, x, fi, fj, fk, fl, qC, qD, qE, qF, qG, qH int64
	var fm, fn, qI, qJ, qK, qL, qM, qN, fo, qO, qP, qQ, bk, bl, fp, fq int64
	var fr, fs, qR, qS, ft, qT, qU, qV, qW, qX, qY, qZ, q0, fu, fv, q1 int64
	var q2, fw, fx, q3, q4, q5, q6, fy, q7, fz, fA, q8, q9, ra, rb, rc int64
	var rd, re, rf, rg, rh, ri, rj, rk, rl, fB, rm, rn, ro, rp, rq, rr int64
	var rs, rt, ru, rv, rw, rx, ry, fC, fD, rz, rA, rB, rC, rD, rE, fE int64
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, fF, rO, rP, rQ, rR, rS, fG int64
	var rT, rU, rV, fH, rW, fI, fJ, rX, rY, fK, rZ, r0, fL, fM, fN, fO int64
	var fP, fQ, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, fR, sd int64
	var se, sf, sg, fS, fT, sh, si, sj, fU, sk, sl, sm, sn, so, sp, sq int64
	var fV, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, fW, sE int64
	var sF, fX, fY, fZ, f0, f1, f2, sG, sH, sI, sJ, sK, sL, sM, sN, sO int64
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, f3, s0, s1, s2, f4 int64
	var f5, s3, f6, s4, s5, s6, ab, bm, N, f7, f8, f9, s7, bn, s8, s9 int64
	var ta, tb, tc, td, ga, gb, gc, gd, at, te, tf, tg, th, ti, tj, tk int64
	var tl, tm, tn, to, tp, tq, tr, ge, gf, ts, tt, tu, tv, au, tw, tx int64
	var ty, tz, tA, tB, tC, bo, tD, O, gg, gh, gi, tE, bp, tF, tG, tH int64
	var tI, tJ, tK, gj, gk, gl, gm, av, tL, tM, tN, tO, tP, tQ, tR, tS int64
	var tT, tU, tV, tW, tX, tY, tZ, t0, gn, gp, t1, t2, t3, t4, aw, t5 int64
	var t6, t7, t8, t9 int64
	var ua, P, ub, uc, ud, ue, uf, gq, gr, ug, uh, ui, uj, uk, gs, ul float64
	var um, bq, un, br, uo, up, gt, gu, uq, y, gv, gw, bs, bt, gx, ur float64
	var us, gy, gz, ut, uu, bu, uv, uw, ux, uy, gA, gB, uz, uA, gC, uB float64
	var uC, uD, gD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ float64
	var uR, uS, uT, gE, gF, gG, gH, uU, uV, gI, uW, gJ, gK, uX, uY, ac float64
	var uZ, ad, u0 float64
	gL = m.G0
	a = gL - 8368
	m.G0 = a
	if 33030144 <= uint32(a+6320) {
		goto E
	}
	gM = *(*int32)(unsafe.Add(b, _consts[12]))
	if uint32(gM-(a+6320)) < 131073 {
		goto E
	}
	Fn8678(m, a+6320)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	f = Fn10114(m, l1, 9)
	b = m.M
	e = d + f
	ua = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(e)+104)) = ua
	cn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(e)+112)) = uint8(cn)
	if uint32(base.I32_wrap_i64(cn)) < 3 {
		goto an
	}
	Fn10056(m, f)
	b = m.M
an:
	bv = 0
	bw = Fn10106(m, bv, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+bw))) = bv
	co = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = co
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(bw)
	cp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = cp
	cq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = F
	Fn8869(m, a+5744, a+4600, a+4584, a+4568)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(G)
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto ao
	}
	Fn10056(m, f)
	b = m.M
ao:
	cr = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cr
	cs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cs
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = H
	ct = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = H
	Fn8869(m, a+5744, a+4552, a+4536, a+4520)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	ub = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*uint8)(unsafe.Add(b, uint32(e)+48)) = uint8(cu)
	*(*float64)(unsafe.Add(b, uint32(e)+40)) = ub
	if uint32(base.I32_wrap_i64(cu)) < 3 {
		goto ap
	}
	Fn10056(m, f)
	b = m.M
ap:
	cv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = cv
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = I
	cw = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = I
	cx = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = I
	Fn9121(m, a+6288, a+4504, a+4488, a+4472)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	uc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(b, uint32(e)+88)) = uc
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(b, uint32(e)+96)) = uint8(cy)
	if uint32(base.I32_wrap_i64(cy)) < 3 {
		goto aq
	}
	Fn10056(m, f)
	b = m.M
aq:
	cz = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = cz
	cA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = cA
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = J
	cB = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = J
	Fn9121(m, a+5744, a+4456, a+4440, a+4424)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	ud = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(cC)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = ud
	if uint32(base.I32_wrap_i64(cC)) < 3 {
		goto ar
	}
	Fn10056(m, f)
	b = m.M
ar:
	k3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = k4
	Fn10157(m, a+6272, a+4408, 127048, 5138376)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = k6
	Fn10157(m, a+6256, a+4392, 622128, 5138448)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	cD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cD
	ue = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	cE = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))))
	if cE == 72 {
		goto as
	}
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = k8
	Fn9115(m, a+6240, a+4376)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = la
	Fn10116(m, a+4360)
	b = m.M
as:
	gV = 0
	z = *(*int32)(unsafe.Add(b, _consts[141]))
	g = d + base.I32_trunc_sat_f64_u(P)
	bx = base.I32_trunc_sat_f64_u(ue)
	ax = d + bx
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	i = gV
at:
	if cE != 72 {
		goto au
	}
	by = *(*int32)(unsafe.Add(b, uint32(ax)))
	if by <= i {
		goto g
	}
	if uint32(by) <= uint32(i) {
		goto h
	}
	gW = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if uint32(gW) <= uint32(i) {
		goto h
	}
	gX = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+gX+i<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = n
i:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cJ
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = lk
	if base.I32_wrap_i64(cJ) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(bx)
	cK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = cK
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = ll
	Fn9424(m, a+6208, a+4296, i)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
aw:
	ae = i + 1
j:
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = lm
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = a5
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cL
	R = base.I32_wrap_i64(cL)
	if uint32(R+-80) < 12 {
		a7 = a5
		goto F
	}
	uh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	cM = 0
	if R == 72 {
		ao = cM
		goto k
	}
	if R == 195 {
		ao = cM
		goto k
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = lo
	Fn9115(m, a+5744, a+4280)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = cN
	Fn10116(m, a+4264)
	b = m.M
	ui = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	bz = base.I32_trunc_sat_f64_u(ui)
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	cP = a6 & 4294967295
	if cP != 0 {
		goto ax
	}
	if bz == 0 {
		ao = a6
		goto k
	}
ax:
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = lq
	Fn8912(m, a+5744, a+4232)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = ls
	Fn9207(m, a+5744, a+4216)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	uj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	cX = lt
	bB = base.B2i32(cP == 0) | base.B2i32(bz != 0)
	gs = uj
	cY = a6
ay:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = cX
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = gs
	if cY != 0 {
		goto az
	}
	if bB == 0 {
		goto aA
	}
az:
	Fn10117(m)
	b = m.M
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = lG
	Fn9116(m, a+5744, a+4136)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
aA:
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = lI
	Fn10157(m, a+5744, a+4120, 622176, 5138520)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cZ
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lJ
	bC = base.I32_wrap_i64(cZ)
	if bC != 72 {
		goto aB
	}
	ul = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	bD = base.I32_trunc_sat_f64_u(ul)
	aA = d + bD
	hg = *(*int32)(unsafe.Add(b, uint32(aA)))
	if hg == 0 {
		goto l
	}
	hh = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if hh == 0 {
		goto l
	}
	hi = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+hi)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = q
m:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c5
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = lS
	if base.I32_wrap_i64(c5) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = base.F64_convert_i32_u(bD)
	c6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c6
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = lT
	Fn9424(m, a+6144, a+4040, 0)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
aD:
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = lV
G:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if c7 == 0 {
		goto aE
	}
	if c7 != 7 {
		goto H
	}
	um = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(um) != 0 {
		goto H
	}
aE:
	c8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c8
I:
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = lZ
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = l3
	Fn10157(m, a+6112, a+4008, 622144, 5138664)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = l5
	Fn10157(m, a+6096, a+3992, 111736, 5138736)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = l6
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c9
	un = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	da = c9
	br = un
aF:
	*(*float64)(unsafe.Add(b, uint32(e)+56)) = br
	aB = base.I32_wrap_i64(da)
	*(*uint8)(unsafe.Add(b, uint32(e)+64)) = uint8(aB)
	if uint32(aB) < 3 {
		goto aG
	}
	Fn10056(m, f)
	b = m.M
aG:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = G
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = P
	aC = Fn10114(m, f, 1)
	b = m.M
	bE = d + aC
	*(*uint8)(unsafe.Add(b, uint32(bE)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(b, uint32(bE)+8)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(aC)
	hp = Fn10113(m, z+8285, aC)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_convert_i32_u(hp)
	db = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = db
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = l9
	Fn5545(m, a+5744, a+3976, a+3960)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	uo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	bF = d + base.I32_trunc_sat_f64_u(uo)
	hr = *(*int32)(unsafe.Add(b, uint32(bF)+12))
	if hr == 0 {
		goto aH
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dd
	de = 4687831596697387008
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = de
	df = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = df
	Fn9303(m, a+5744, a+3944, a+3928, 2099370986)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = dh
	di = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = di
	dj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dg
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = mb
	Fn9870(m, a+5744, a+3912, a+3896, a+3880)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = md
aI:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = a9
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = mi
	if a9 == 0 {
		goto aJ
	}
	if a9 != 7 {
		goto J
	}
	up = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(up) != 0 {
		goto J
	}
aJ:
	dm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = dm
aK:
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = mo
	Fn10157(m, a+5744, a+3816, 111736, 5139024)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ba
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = mp
	gt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	gu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if dp != 1 {
		goto aL
	}
	if ba != 1 {
		goto c
	}
	if base.F64_eq(gt, gu) != 0 {
		goto e
	}
c:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if dw == 0 {
		goto K
	}
	if dw != 7 {
		goto aM
	}
	uq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	if base.I32_trunc_sat_f64_u(uq) == 0 {
		goto K
	}
aM:
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = m5
	Fn10157(m, a+5744, a+3448, 622176, 5139528)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = dx
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = m7
	Fn10157(m, a+5744, a+3432, 622144, 5139600)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = K
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = dz
	y = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(b, uint32(e)+72)) = y
	*(*uint8)(unsafe.Add(b, uint32(e)+80)) = uint8(K)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = K
	bM = base.I32_wrap_i64(K)
	if uint32(bM) < 3 {
		goto aN
	}
	Fn10056(m, f)
	b = m.M
aN:
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = m9
	Fn8778(m, a+5312, a+3416)
	b = m.M
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	if 1 < uint64(dA+-1) {
		goto aO
	}
	gv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	gw = float64(0)
	if base.F64_gt(gv, gw)|base.F64_lt(gv, gw) == 1 {
		goto L
	}
M:
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = nn
	Fn10157(m, a+5744, a+3288, 111736, 5139744)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dI
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = np
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = dH
	Fn8757(m, a+5744, a+3272, a+3256)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = nr
aP:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if ap == 0 {
		goto aQ
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if ap != 7 {
		bt = bs
		k = ap
		goto N
	}
	if base.I32_trunc_sat_f64_u(bs) != 0 {
		bt = bs
		k = ap
		goto N
	}
aQ:
	bt = float64(0)
	k = 7
N:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = k
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*uint8)(unsafe.Add(b, uint32(e)+128)) = uint8(k)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = ns
	gx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(b, uint32(e)+120)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = k
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto aR
	}
	Fn10056(m, f)
	b = m.M
aR:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dJ
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = nt
	dK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dK
	dL = dJ & 4294967295
	if dL == 72 {
		goto aS
	}
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = nv
	Fn9115(m, a+5744, a+3240)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = dM
	Fn10116(m, a+3224)
	b = m.M
aS:
	ur = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	bN = base.I32_trunc_sat_f64_u(ur)
	aK = d + bN
	h = 0
O:
	if dL != 72 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(b, uint32(aK)))
	if bO <= h {
		goto n
	}
	if uint32(bO) <= uint32(h) {
		goto o
	}
	h4 = *(*int32)(unsafe.Add(b, uint32(aK)+8))
	if uint32(h4) <= uint32(h) {
		goto o
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(aK)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+h5+h<<3)))
	if s == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(s) {
		goto aU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = s
p:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = f5
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = s3
	if base.I32_wrap_i64(f5) != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = base.F64_convert_i32_u(bN)
	f6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = f6
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = s4
	Fn9424(m, a+5744, a+568, h)
	b = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = s5
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = s6
aV:
	W = a + 6112
	X = h + 1
q:
	ab = *(*int64)(unsafe.Add(b, uint32(W)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ab
	bm = *(*int64)(unsafe.Add(b, uint32(W)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ab
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = N
	kA = *(*int32)(unsafe.Add(b, uint32(e)))
	ac = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	f7 = ab + -1
	if 3 < uint64(f7) {
		goto r
	}
	switch base.I32_wrap_i64(f7) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aW
	}
	f8 = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(f8) {
		goto aX
	}
	f9 = f8
aY:
	bn = f9
P:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = bn
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s8
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ta
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = td
	Fn9927(m, a+5744, 2, z+7349, a+552, kA, a+536, a+520, 1, a+5208)
	b = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ga
	Fn9115(m, a+5744, a+504)
	b = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gc
	Fn10116(m, a+488)
	b = m.M
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = at
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = te
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = tf
	kD = Fn9956(m, a+472, a+456, 0)
	b = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if kD != 0 {
		goto aZ
	}
a0:
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = tg
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = th
	Fn9957(m, a+6048, a+440)
	b = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = tj
	kG = Fn9958(m, a+424)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if kG == 0 {
		goto a1
	}
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = tk
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = tl
	Fn9477(m, a+5744, a+408)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = tm
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = tn
a1:
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = to
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = tq
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = tr
	Fn10157(m, a+5744, a+392, 111736, 5141688)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ge
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ts
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = tu
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = tv
	Fn986(m, a+5744, f, a+376, a+360, a+344)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = au
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = tx
	kL = Fn9956(m, a+328, a+312, 0)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == 0 {
		goto a0
	}
aZ:
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if ty != 0 {
		goto a2
	}
	uZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	if base.I32_trunc_sat_f64_u(uZ) == 0 {
		goto a3
	}
a2:
	Fn10117(m)
	b = m.M
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = tz
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = tA
	Fn9116(m, a+5744, a+296)
	b = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
a3:
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = tC
	Fn10157(m, a+5744, a+280, 3152, 5141760)
	b = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = bo
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = tD
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = O
	kP = *(*int32)(unsafe.Add(b, uint32(e)))
	ad = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	gg = bo + -1
	if 3 < uint64(gg) {
		goto s
	}
	switch base.I32_wrap_i64(gg) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto a4
	}
	gh = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(gh) {
		goto a5
	}
	gi = gh
a6:
	bp = gi
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = bp
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = tG
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = tH
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = tK
	Fn9927(m, a+5744, 2, z+7352, a+264, kP, a+248, a+232, 1, a+5136)
	b = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gj
	Fn9115(m, a+5744, a+216)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gl
	Fn10116(m, a+200)
	b = m.M
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = av
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = tL
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = tM
	kS = Fn9956(m, a+184, a+168, 0)
	b = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if kS != 0 {
		goto a7
	}
a8:
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = tN
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = tO
	Fn9957(m, a+5744, a+152)
	b = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = tS
	kV = Fn9958(m, a+136)
	b = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		goto a9
	}
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = tT
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = tU
	Fn9477(m, a+5744, a+120)
	b = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = tV
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = tW
a9:
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = tX
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = tY
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = tZ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t0
	Fn10157(m, a+5744, a+104, 111736, 5141832)
	b = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gn
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t1
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t2
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t3
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t4
	Fn986(m, a+5744, f, a+88, a+72, a+56)
	b = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aw
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t6
	k0 = Fn9956(m, a+40, a+24, 0)
	b = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if k0 == 0 {
		goto a8
	}
a7:
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if t7 != 0 {
		goto ba
	}
	u0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	if base.I32_trunc_sat_f64_u(u0) == 0 {
		h = X
		goto O
	}
ba:
	Fn10117(m)
	b = m.M
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t9
	Fn9116(m, a+5744, a+8)
	b = m.M
	k2 = m.ExcPending
	if k2 == 0 {
		h = X
		goto O
	}
a:
	return
h:
	cI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = cI
	goto i
g:
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	if lh != 0 {
		goto bb
	}
	ug = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if base.I32_trunc_sat_f64_u(ug) == 0 {
		goto bc
	}
bb:
	Fn10117(m)
	b = m.M
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = lj
	Fn9116(m, a+5744, a+4312)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
bc:
	cH = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cH
	*(*int64)(unsafe.Add(b, uint32(l0))) = cH
	m.G0 = a + 8368
	return
au:
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = lc
	Fn9207(m, a+5744, a+4344)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = le
	uf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	ay = d + base.I32_trunc_sat_f64_u(uf)
	gZ = *(*int32)(unsafe.Add(b, uint32(ay)))
	if uint32(gZ) < 3 {
		goto t
	}
	g0 = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if uint32(g0) <= 2 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+g1)+16))
	if o == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(o) {
		goto bd
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = o
u:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	if 1 < uint64(cG+-1) {
		goto be
	}
	gq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	gr = float64(0)
	if base.F64_gt(gq, gr)|base.F64_lt(gq, gr) != 1 {
		ae = i
		goto j
	}
	goto g
av:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
t:
	cF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = cF
	goto u
bd:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto u
be:
	if cG == 0 {
		ae = i
		goto j
	}
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = lg
	g2 = Fn10003(m, a+4328)
	b = m.M
	if g2 == 0 {
		ae = i
		goto j
	}
	goto g
v:
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	uk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	cX = lE
	bB = 0
	gs = uk
	cY = a8
	goto ay
f:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cV
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = lA
	if base.I32_wrap_i64(cV) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = base.F64_convert_i32_u(bA)
	cW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = cW
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = lB
	Fn9424(m, a+6160, a+4248, 1)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
bf:
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lD
	a8 = ao
	goto v
w:
	cU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = cU
	goto f
F:
	if R&-129 != 67 {
		goto bg
	}
	cQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = cQ
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = lv
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = cQ
	Fn9060(m, a+6176, a+4168, a+4152)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	a8 = a7
	goto v
k:
	if R != 72 {
		a7 = ao
		goto F
	}
	bA = base.I32_trunc_sat_f64_u(uh)
	az = d + bA
	g8 = *(*int32)(unsafe.Add(b, uint32(az)))
	if uint32(g8) < 2 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(b, uint32(az)+8))
	if uint32(g9) <= 1 {
		goto w
	}
	ha = *(*int32)(unsafe.Add(b, uint32(az)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+ha)+8))
	if p == 0 {
		goto w
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
bg:
	cS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = cS
	cT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = cT
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = lx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = cT
	Fn9878(m, a+5744, a+4200, a+4184)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lz
	a8 = a7
	goto v
l:
	c4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c4
	goto m
aB:
	if bC&-129 != 67 {
		goto bh
	}
	c0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = c0
	c1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = c1
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = lL
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c1
	Fn9060(m, a+5744, a+4072, a+4056)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = lN
	goto G
aC:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
bh:
	c2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = c2
	c3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = c3
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = lP
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = c3
	Fn9878(m, a+5744, a+4104, a+4088)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = lR
	goto G
H:
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = lX
	Fn10157(m, a+6128, a+4024, 111736, 5138592)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = lY
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Y
	if Y == 0 {
		goto I
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if Y != 7 {
		goto bi
	}
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto I
	}
bi:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = bq
	da = Y
	br = bq
	goto aF
aH:
	dk = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dk
	dl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = dl
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = mf
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = dl
	Fn8722(m, a+5744, a+3864, a+3848)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = mh
	goto aI
J:
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = mk
	Fn10157(m, a+5744, a+3832, 598376, 5138952)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dn
	goto aK
K:
	Fn10017(m, 42, 96968)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn10017(m, 42, 96824)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hz = *(*int32)(unsafe.Add(b, uint32(bF)+12))
	if hz == 0 {
		goto bk
	}
	dq = 4686542969069633536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = dq
	dr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = dr
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = mz
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = dr
	Fn9303(m, a+5744, a+3736, a+3720, 394662465)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ds
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = mB
	Fn9881(m, a+5744, a+3704, a+3688)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
bl:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = G
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = P
	hD = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(b, uint32(g)))
	aE = bH
	aF = hD
	aG = bH
bm:
	if aE != aG {
		goto bn
	}
	af = aF
	aH = aE
bo:
	bI = d + aH
	bJ = *(*int32)(unsafe.Add(b, uint32(bI)))
	if bJ <= af {
		goto c
	}
	hH = *(*int32)(unsafe.Add(b, uint32(bI)+4))
	aI = d + (hH + af<<3)
	aJ = af
bp:
	r = *(*int64)(unsafe.Add(b, uint32(aI)))
	if r != -1 {
		goto bq
	}
	bK = aJ + 1
	if bJ != bK {
		aI = aI + 8
		aJ = bK
		goto bp
	}
	goto c
aL:
	bG = base.I32_wrap_i64(ba)
	aD = base.I32_wrap_i64(dp)
	if aD&-129 != 67 {
		goto br
	}
	if bG&-129 == 67 {
		goto bs
	}
br:
	if aD != bG {
		goto c
	}
	if aD != 4 {
		goto bt
	}
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = mt
	hx = Fn10146(m, a+3800, a+3784)
	b = m.M
	if hx == 0 {
		goto e
	}
	goto c
bt:
	if base.I32_trunc_sat_f64_u(gt) != base.I32_trunc_sat_f64_u(gu) {
		goto c
	}
	goto e
bs:
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = mx
	hy = Fn10130(m, a+3768, a+3752)
	b = m.M
	if hy == 0 {
		goto c
	}
	goto e
bk:
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = mD
	Fn8734(m, a+5744, a+3672)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto bl
bn:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = base.F64_convert_i32_s(aG)
	du = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = du
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = mF
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = du
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = mG
	hE = Fn8894(m, a+3656, a+3640, aF)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(b, uint32(g)))
	af = hE
	aH = hG
	goto bo
bq:
	if 18444492273895866367 < uint64(r) {
		goto bu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = r
R:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bb
	Fn10157(m, a+6064, a+3624, 244576, 5139096)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = mK
	Fn10157(m, a+6032, a+3608, 244576, 5139168)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = mM
	Fn10157(m, a+6016, a+3592, 128016, 5139240)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = mQ
	Fn10157(m, a+5984, a+3576, 244576, 5139312)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = mS
	Fn10157(m, a+5968, a+3560, 128016, 5139384)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	S = Fn10049(m, Q, 72)
	b = m.M
	ag = d + S
	*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ag)+4)) = S + 16
	bL = 0
	*(*int32)(unsafe.Add(b, uint32(ag))) = bL
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = mU
	Fn10109(m, S, bL, a+3544)
	b = m.M
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = mW
	Fn10109(m, S, 1, a+3528)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ag))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = base.F64_convert_i32_u(S)
	dv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = dv
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = mX
	Fn8762(m, a+5952, a+3512)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(b, uint32(e)))
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = mZ
	Fn3492(m, a+5936, hO, a+3496)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	if hQ == 0 {
		goto bj
	}
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = m3
	Fn9166(m, a+5744, a+3480, 128016, a+3464, 5139456, 1)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(b, uint32(g)))
	aE = hS
	aF = aJ + 1
	aG = aH
	goto bm
bu:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto R
L:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dC
	dD = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = dD
	dE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = dE
	Fn9303(m, a+5744, a+3384, a+3368, -1892672149)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ne
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = nf
	Fn10157(m, a+5744, a+3352, 111736, 5139672)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dG
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ni
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = nj
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = dF
	Fn9870(m, a+5744, a+3336, a+3320, a+3304)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = nl
	goto aP
aO:
	if dA == 0 {
		goto M
	}
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = nb
	hV = Fn10003(m, a+3400)
	b = m.M
	if hV == 0 {
		goto M
	}
	goto L
o:
	f4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = f4
	goto p
n:
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if nA != 0 {
		goto bv
	}
	ut = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(ut) == 0 {
		goto bw
	}
bv:
	Fn10117(m)
	b = m.M
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = nC
	Fn9116(m, a+5744, a+3176)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
bw:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = L
	ic = *(*int32)(unsafe.Add(b, uint32(e)))
	dQ = K + -1
	if 3 < uint64(dQ) {
		goto x
	}
	switch base.I32_wrap_i64(dQ) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto bx
	}
	dR = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(dR) {
		goto by
	}
	dS = dR
bz:
	bd = dS
S:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = bd
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = nJ
	Fn9927(m, a+5744, 2, z+7374, a+3160, ic, a+3144, a+3128, 1, a+5064)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = dT
	Fn9115(m, a+5744, a+3112)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = dV
	Fn10116(m, a+3096)
	b = m.M
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aq
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = nL
	ig = Fn9956(m, a+3080, a+3064, 0)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig != 0 {
		goto bA
	}
bB:
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = nN
	Fn9957(m, a+5744, a+3048)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = nR
	ij = Fn9958(m, a+3032)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij == 0 {
		goto bC
	}
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = nS
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = nT
	Fn9477(m, a+5744, a+3016)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = nV
bC:
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = nZ
	Fn10157(m, a+5744, a+3000, 111736, 5141904)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = dX
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = n3
	Fn986(m, a+5744, f, a+2984, a+2968, a+2952)
	b = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ar
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = n5
	io = Fn9956(m, a+2936, a+2920, 0)
	b = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io == 0 {
		goto bB
	}
bA:
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if n6 != 0 {
		goto bD
	}
	uu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(uu) == 0 {
		goto bE
	}
bD:
	Fn10117(m)
	b = m.M
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = n8
	Fn9116(m, a+5744, a+2904)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
bE:
	ir = *(*int32)(unsafe.Add(b, uint32(e)))
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = oa
	Fn5547(m, a+5856, ir, a+2888)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(b, uint32(e)+136)) = bu
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*uint8)(unsafe.Add(b, uint32(e)+144)) = uint8(be)
	bQ = base.I32_wrap_i64(be)
	if uint32(bQ) < 3 {
		goto bF
	}
	Fn10056(m, f)
	b = m.M
bF:
	if be&4294967295 != 7 {
		goto bG
	}
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto T
	}
bG:
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = oc
	Fn10157(m, a+5744, a+2872, 139696, 5141976)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = dZ
	iu = Fn10129(m, a+2856, 598360, 6)
	b = m.M
	if iu != 0 {
		goto T
	}
	od = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = od
	oe = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = oe
	Fn10157(m, a+5744, a+2840, 127048, 5142048)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = d1
	Fn10157(m, a+5744, a+2824, 622128, 5142120)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = d3
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = og
	Fn9900(m, a+5840, a+2808, a+2792)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = oi
	Fn10157(m, a+5744, a+2776, 622176, 5142192)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d5
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = oj
	bR = base.I32_wrap_i64(d5)
	if bR != 72 {
		goto bH
	}
	uv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	bS = base.I32_trunc_sat_f64_u(uv)
	aM = d + bS
	iz = *(*int32)(unsafe.Add(b, uint32(aM)))
	if iz == 0 {
		goto y
	}
	iA = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	if iA == 0 {
		goto y
	}
	iB = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+iB)))
	if u == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(u) {
		goto bI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = u
z:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = e8
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = qn
	if base.I32_wrap_i64(e8) != 0 {
		goto bJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = base.F64_convert_i32_u(bS)
	e9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = e9
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = qo
	Fn9424(m, a+5744, a+2696, 0)
	b = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = qq
bJ:
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = qs
U:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if fa == 0 {
		goto bK
	}
	if fa != 7 {
		goto V
	}
	uD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(uD) != 0 {
		goto V
	}
bK:
	fb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = fb
W:
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = qw
	Fn10157(m, a+5744, a+2664, 622144, 5142336)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fd
	Fn10157(m, a+5744, a+2648, 111736, 5142408)
	b = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ff
bL:
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = qy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = G
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = P
	jE = *(*int32)(unsafe.Add(b, uint32(g)+20))
	b3 = *(*int32)(unsafe.Add(b, uint32(g)))
	aW = b3
	aX = jE
	aY = b3
bM:
	if aW != aY {
		goto bN
	}
	ak = aX
	aZ = aW
bO:
	b4 = d + aZ
	b5 = *(*int32)(unsafe.Add(b, uint32(b4)))
	if b5 <= ak {
		goto bP
	}
	jI = *(*int32)(unsafe.Add(b, uint32(b4)+4))
	a0 = d + (jI + ak<<3)
	a1 = ak
bQ:
	x = *(*int64)(unsafe.Add(b, uint32(a0)))
	if x != -1 {
		goto bR
	}
	b6 = a1 + 1
	if b5 != b6 {
		a0 = a0 + 8
		a1 = b6
		goto bQ
	}
bP:
	uE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	jJ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(uE))+12))
	if jJ == 0 {
		goto bS
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = fj
	fk = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = fk
	fl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fl
	Fn9303(m, a+5744, a+2376, a+2360, -378767545)
	b = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = qD
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = qE
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = qH
	Fn10157(m, a+5744, a+2344, 111736, 5142984)
	b = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fm
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = qJ
	b7 = 2
	Fn9120(m, a+5744, b7)
	b = m.M
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = qK
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = qL
	uF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	A = d + base.I32_trunc_sat_f64_u(uF)
	uG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(A)+24)) = uG
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*uint8)(unsafe.Add(b, uint32(A)+16)) = uint8(qM)
	uH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(A)+32)) = uH
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(A)+17)) = uint8(qN)
	*(*uint16)(unsafe.Add(b, uint32(A))) = uint16(b7)
	b8 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[240])))
	if b8 != 0 {
		goto bT
	}
	jM = Fn10115(m, 677040)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = base.F64_convert_i32_u(jM)
	fo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = fo
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = qQ
	Fn9394(m, a+5744, a+2328, 2433120, a+2312)
	b = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
bU:
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = rg
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = rh
	ca = 2
	Fn9120(m, a+5744, ca)
	b = m.M
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ri
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = rj
	uK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	B = d + base.I32_trunc_sat_f64_u(uK)
	uL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(B)+24)) = uL
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(B)+16)) = uint8(rk)
	uM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(B)+32)) = uM
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*uint8)(unsafe.Add(b, uint32(B)+17)) = uint8(rl)
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(ca)
	cb = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[243])))
	if cb != 0 {
		goto bV
	}
	j2 = Fn10115(m, 677072)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = base.F64_convert_i32_u(j2)
	fB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fB
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ro
	Fn9394(m, a+5744, a+2296, 2433192, a+2280)
	b = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
bW:
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = rr
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ru
	Fn9870(m, a+5744, a+2264, a+2248, a+2232)
	b = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
bX:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 37
	ch = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = base.F64_convert_i32_u(ch)
	ci = d + ch
	fH = int64(*(*uint8)(unsafe.Add(b, uint32(ci)+1120)))
	uT = *(*float64)(unsafe.Add(b, uint32(ci)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = uT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fH
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = rW
	Fn10157(m, a+5744, a+2088, 487464, 5143128)
	b = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = fI
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = rX
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = rY
	Fn8778(m, a+4856, a+2072)
	b = m.M
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	if 1 < uint64(fK+-1) {
		goto bY
	}
	gE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	gF = float64(0)
	if base.F64_gt(gE, gF)|base.F64_lt(gE, gF) == 1 {
		goto X
	}
Y:
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = r8
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = sa
	Fn8758(m, a+5744, a+1960, a+1944)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = sc
bZ:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if 1 < uint64(fR+-1) {
		goto b0
	}
	gG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	gH = float64(0)
	a2 = base.F64_gt(gG, gH) | base.F64_lt(gG, gH) ^ 1
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = base.F64_convert_i32_u(a2)
	a3 = Fn10106(m, 0, 2)
	b = m.M
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = sg
	Fn10157(m, a+5744, a+1912, 128032, 5143200)
	b = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = fS
	cj = 3
	Fn9120(m, a+5744, cj)
	b = m.M
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = si
	uU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	j = d + base.I32_trunc_sat_f64_u(uU)
	kj = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(kj)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4688354277037441024
	uV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = uV
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(sj)
	kk = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(kk)
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(cj)
	ck = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[248])))
	if ck != 0 {
		goto b1
	}
	kl = Fn10115(m, 677224)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = base.F64_convert_i32_u(kl)
	fU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fU
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = sk
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = sm
	Fn9394(m, a+5744, a+1896, 2433408, a+1880)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
b2:
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = so
	Fn10112(m, a3, 0, a+1864)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+a3))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 72
	gI = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = gI
	cl = 3
	Fn9120(m, a+5744, cl)
	b = m.M
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = sp
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = sq
	uW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	l = d + base.I32_trunc_sat_f64_u(uW)
	kn = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(kn)
	ko = 18439
	*(*uint16)(unsafe.Add(b, uint32(l)+17)) = uint16(ko)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4694064040920481792
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(l)+40)) = gI
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(cl)
	cm = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[251])))
	if cm != 0 {
		goto b3
	}
	kp = Fn10115(m, 677264)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = base.F64_convert_i32_u(kp)
	fV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fV
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = sr
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = st
	Fn9394(m, a+5744, a+1848, 2433480, a+1832)
	b = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
b4:
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = su
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = sz
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = sB
	Fn9876(m, a+5744, a+1816, a+1800, a+1784, a+1768)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto b5
	}
	if base.I32_trunc_sat_f64_u(gx) == 0 {
		goto b
	}
b5:
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = sD
	Fn8778(m, a+4792, a+1752)
	b = m.M
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if 1 < uint64(fW+-1) {
		goto b6
	}
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	gK = float64(0)
	if base.F64_gt(gJ, gK)|base.F64_lt(gJ, gK) == 1 {
		goto aa
	}
ab:
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = sP
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = sT
	Fn8759(m, a+5744, a+1624, a+1608, a+1592)
	b = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = sV
b:
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = sW
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = sX
	a4 = Fn10114(m, f, 3)
	b = m.M
	E = d + a4
	*(*uint8)(unsafe.Add(b, uint32(E)+48)) = uint8(bQ)
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(b, uint32(E)+32)) = uint8(sY)
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(b, uint32(E)+16)) = uint8(sZ)
	uX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(b, uint32(E)+24)) = uX
	uY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(b, uint32(E)+8)) = uY
	*(*float64)(unsafe.Add(b, uint32(E)+40)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(a4)
	kw = Fn10113(m, z+8287, a4)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_convert_i32_u(kw)
	f3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = f3
	kx = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f3
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s2
	Fn106(m, a+5744, kx, a+600, a+584)
	b = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	i = ae
	goto at
aT:
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = nx
	Fn9207(m, a+5760, a+3208)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	us = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	aL = d + base.I32_trunc_sat_f64_u(us)
	h7 = *(*int32)(unsafe.Add(b, uint32(aL)))
	if uint32(h7) < 3 {
		goto A
	}
	h8 = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	if uint32(h8) <= 2 {
		goto A
	}
	h9 = *(*int32)(unsafe.Add(b, uint32(aL)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+h9)+16))
	if t == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(t) {
		goto b7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = t
B:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	if 1 < uint64(dP+-1) {
		goto b8
	}
	gy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	gz = float64(0)
	if base.F64_gt(gy, gz)|base.F64_lt(gy, gz) != 1 {
		W = a + 5760
		X = h
		goto q
	}
	goto n
aU:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto p
A:
	dO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = dO
	goto B
b7:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto B
b8:
	bP = a + 5760
	if dP == 0 {
		W = bP
		X = h
		goto q
	}
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = nz
	ia = Fn10003(m, a+3192)
	b = m.M
	if ia == 0 {
		W = bP
		X = h
		goto q
	}
	goto n
x:
	bd = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto S
bx:
	if base.F64_ge(y, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto x
	}
b9:
	nD = Fn9997(m, y)
	b = m.M
	bd = nD
	goto S
by:
	dS = 9221120237041090560
	goto bz
y:
	e7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = e7
	goto z
T:
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ot
	Fn10157(m, a+5744, a+1576, 139696, 5143272)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ea
	iF = Fn10129(m, a+1560, 215840, 4)
	b = m.M
	if iF == 0 {
		goto b
	}
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ov
	aN = Fn10114(m, f, 1)
	b = m.M
	bT = d + aN
	*(*uint8)(unsafe.Add(b, uint32(bT)+16)) = uint8(bM)
	*(*float64)(unsafe.Add(b, uint32(bT)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_convert_i32_u(aN)
	iG = Fn10113(m, z+8286, aN)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(iG)
	uw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	iH = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(uw))+12))
	if iH == 0 {
		goto ca
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ec
	Fn10157(m, a+5744, a+1544, 296120, 5143488)
	b = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bf
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = oz
	Fn9870(m, a+5744, a+1528, a+1512, a+1496)
	b = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = oA
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = oB
cb:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bh
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = oI
	if bh == 0 {
		goto b
	}
	if bh != 7 {
		goto cc
	}
	ux = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	if base.I32_trunc_sat_f64_u(ux) == 0 {
		goto b
	}
cc:
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = oK
	uy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	iL = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(uy))+12))
	if iL == 0 {
		goto cd
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ef
	eg = 4687831596697387008
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = eg
	eh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eh
	Fn9303(m, a+5744, a+1432, a+1416, 2099370986)
	b = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ej
	ek = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = ek
	el = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ei
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = oM
	Fn9870(m, a+5744, a+1400, a+1384, a+1368)
	b = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = oO
ce:
	gA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	gB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if ep != 1 {
		goto cf
	}
	if eo != 1 {
		goto d
	}
	if base.F64_ne(gA, gB) != 0 {
		goto d
	}
	goto b
bH:
	if bR&-129 != 67 {
		goto cg
	}
	d6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = d6
	d7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = d7
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ol
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = d7
	Fn9060(m, a+5744, a+2728, a+2712)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = on
	goto U
bI:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto z
cg:
	d8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = d8
	d9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = d9
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = op
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = d9
	Fn9878(m, a+5744, a+2760, a+2744)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = or
	goto U
ca:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = as
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = oF
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = as
	Fn8725(m, a+5744, a+1480, a+1464, a+1448)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = oH
	goto cb
cd:
	em = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = em
	en = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = en
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = oQ
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = en
	Fn8722(m, a+5744, a+1352, a+1336)
	b = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = oS
	goto ce
d:
	o1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = o2
	Fn10157(m, a+5744, a+1256, 127048, 5143560)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eq
	Fn10157(m, a+5744, a+1240, 622128, 5143632)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = o6
	Fn10157(m, a+5744, a+1224, 598376, 5143704)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = et
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = o8
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = es
	Fn9900(m, a+5792, a+1208, a+1192)
	b = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = pa
	Fn10157(m, a+5744, a+1176, 622176, 5143776)
	b = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eu
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = pb
	bV = base.I32_wrap_i64(eu)
	if bV != 72 {
		goto ch
	}
	uz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	bW = base.I32_trunc_sat_f64_u(uz)
	aP = d + bW
	iW = *(*int32)(unsafe.Add(b, uint32(aP)))
	if iW == 0 {
		goto C
	}
	iX = *(*int32)(unsafe.Add(b, uint32(aP)+8))
	if iX == 0 {
		goto C
	}
	iY = *(*int32)(unsafe.Add(b, uint32(aP)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+iY)))
	if v == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(v) {
		goto ci
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = v
D:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eA
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = pk
	if base.I32_wrap_i64(eA) != 0 {
		goto cj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = base.F64_convert_i32_u(bW)
	eB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eB
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = pl
	Fn9424(m, a+5744, a+1096, 0)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = pm
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = pn
cj:
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pp
ac:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if eC == 0 {
		goto ck
	}
	if eC != 7 {
		goto ad
	}
	uA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(uA) != 0 {
		goto ad
	}
ck:
	eD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eD
ae:
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = pt
	Fn10157(m, a+5744, a+1064, 622144, 5143920)
	b = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eF
	Fn10157(m, a+5744, a+1048, 111736, 5143992)
	b = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eH
cl:
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = pv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = G
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = P
	i5 = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bX = *(*int32)(unsafe.Add(b, uint32(g)))
	aQ = bX
	aR = i5
	aS = bX
cm:
	if aQ != aS {
		goto cn
	}
	ah = aR
	aT = aQ
co:
	bY = d + aT
	bZ = *(*int32)(unsafe.Add(b, uint32(bY)))
	if bZ <= ah {
		goto b
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(bY)+4))
	aU = d + (i9 + ah<<3)
	aV = ah
cp:
	w = *(*int64)(unsafe.Add(b, uint32(aU)))
	if w != -1 {
		goto cq
	}
	b0 = aV + 1
	if bZ != b0 {
		aU = aU + 8
		aV = b0
		goto cp
	}
	goto b
cf:
	bU = base.I32_wrap_i64(eo)
	aO = base.I32_wrap_i64(ep)
	if aO&-129 != 67 {
		goto cr
	}
	if bU&-129 == 67 {
		goto cs
	}
cr:
	if aO != bU {
		goto d
	}
	if aO != 4 {
		goto ct
	}
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = oW
	iP = Fn10146(m, a+1320, a+1304)
	b = m.M
	if iP != 0 {
		goto d
	}
	goto b
ct:
	if base.I32_trunc_sat_f64_u(gA) == base.I32_trunc_sat_f64_u(gB) {
		goto b
	}
	goto d
cs:
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = o0
	iQ = Fn10130(m, a+1288, a+1272)
	b = m.M
	if iQ != 0 {
		goto b
	}
	goto d
C:
	ez = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = ez
	goto D
ch:
	if bV&-129 != 67 {
		goto cu
	}
	ev = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = ev
	ew = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = ew
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = pd
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ew
	Fn9060(m, a+5744, a+1128, a+1112)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pf
	goto ac
ci:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto D
cu:
	ex = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = ex
	ey = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = ey
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ph
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ey
	Fn9878(m, a+5744, a+1160, a+1144)
	b = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pj
	goto ac
ad:
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = pq
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = pr
	Fn10157(m, a+5744, a+1080, 111736, 5143848)
	b = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = Z
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Z
	if Z == 0 {
		goto ae
	}
	gC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if Z != 7 {
		goto cv
	}
	if base.I32_trunc_sat_f64_u(gC) == 0 {
		goto ae
	}
cv:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gC
	goto cl
cw:
	Fn10017(m, 42, 96824)
	b = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn10017(m, 42, 96824)
	b = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = base.F64_convert_i32_s(aS)
	eJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = eJ
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = pw
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = px
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eJ
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = py
	i6 = Fn8894(m, a+1032, a+1016, aR)
	b = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(b, uint32(g)))
	ah = i6
	aT = i8
	goto co
cq:
	if 18444492273895866367 < uint64(w) {
		goto cy
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = w
af:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bi
	Fn10157(m, a+5744, a+1000, 244576, 5144064)
	b = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eK
	Fn10157(m, a+5744, a+984, 128040, 5144136)
	b = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eM
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = pA
	Fn10157(m, a+5744, a+968, 111736, 5144208)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = eO
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if pC != 1 {
		goto ag
	}
	if eO != 1 {
		goto ag
	}
	uB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	uC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	if base.F64_le(uB, uC) == 0 {
		goto ah
	}
ai:
	jx = *(*int32)(unsafe.Add(b, uint32(g)))
	aQ = jx
	aR = aV + 1
	aS = aT
	goto cm
cy:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto af
ah:
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = pI
	Fn10157(m, a+5744, a+920, 244576, 5144280)
	b = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eP
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = pK
	Fn10157(m, a+5744, a+904, 244576, 5144352)
	b = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eR
	Fn10157(m, a+5744, a+888, 128016, 5144424)
	b = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = eT
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = pM
	Fn10157(m, a+5744, a+872, 244576, 5144496)
	b = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eV
	Fn10157(m, a+5744, a+856, 128016, 5144568)
	b = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = pO
	T = Fn10049(m, Q, 72)
	b = m.M
	ai = d + T
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ai)+4)) = T + 16
	b1 = 0
	*(*int32)(unsafe.Add(b, uint32(ai))) = b1
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = pQ
	Fn10109(m, T, b1, a+840)
	b = m.M
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = pS
	Fn10109(m, T, 1, a+824)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ai))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = base.F64_convert_i32_u(T)
	eX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eX
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = pT
	Fn8762(m, a+5744, a+808)
	b = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eZ
	jl = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eZ
	Fn3492(m, a+5744, jl, a+792)
	b = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = pV
	jn = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if jn == 0 {
		goto cx
	}
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = pZ
	Fn9166(m, a+5744, a+776, 128016, a+760, 5144640, 1)
	b = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = p3
	Fn10157(m, a+5744, a+744, 244576, 5144712)
	b = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = e0
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = p7
	Fn10157(m, a+5744, a+728, 244576, 5144784)
	b = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e2
	Fn10157(m, a+5744, a+712, 128040, 5144856)
	b = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = p9
	U = Fn10049(m, Q, 72)
	b = m.M
	aj = d + U
	*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(aj)+4)) = U + 16
	b2 = 0
	*(*int32)(unsafe.Add(b, uint32(aj))) = b2
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = qb
	Fn10109(m, U, b2, a+696)
	b = m.M
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = qd
	Fn10109(m, U, 1, a+680)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(aj))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = base.F64_convert_i32_u(U)
	e4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e4
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = qe
	Fn8761(m, a+5744, a+664)
	b = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = e6
	jt = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e6
	Fn3492(m, a+5744, jt, a+648)
	b = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = qg
	jv = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if jv == 0 {
		goto cw
	}
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = qk
	Fn9166(m, a+5744, a+632, 128040, a+616, 5144928, 1)
	b = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = qm
	goto ai
ag:
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = pG
	jd = Fn10149(m, a+952, a+936)
	b = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd < 1 {
		goto ai
	}
	goto ah
V:
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = qu
	Fn10157(m, a+5744, a+2680, 111736, 5142264)
	b = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aa
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aa
	if aa == 0 {
		goto W
	}
	gD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if aa != 7 {
		goto cz
	}
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto W
	}
cz:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = gD
	goto bL
cA:
	Fn10017(m, 42, 96824)
	b = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ry
	Fn10157(m, a+5744, a+2216, 111736, 5143056)
	b = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = fC
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = rA
	cc = 2
	Fn9120(m, a+5744, cc)
	b = m.M
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = rC
	uN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	C = d + base.I32_trunc_sat_f64_u(uN)
	uO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(C)+24)) = uO
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(C)+16)) = uint8(rD)
	uP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(b, uint32(C)+32)) = uP
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*uint8)(unsafe.Add(b, uint32(C)+17)) = uint8(rE)
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(cc)
	cd = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[282])))
	if cd != 0 {
		goto cB
	}
	j6 = Fn10115(m, 677104)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = base.F64_convert_i32_u(j6)
	fE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fE
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = rG
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = rH
	Fn9394(m, a+5744, a+2200, 2433264, a+2184)
	b = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
cC:
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = rI
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = rJ
	ce = 2
	Fn9120(m, a+5744, ce)
	b = m.M
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = rK
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = rL
	uQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	D = d + base.I32_trunc_sat_f64_u(uQ)
	uR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(D)+24)) = uR
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*uint8)(unsafe.Add(b, uint32(D)+16)) = uint8(rM)
	uS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(D)+32)) = uS
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(D)+17)) = uint8(rN)
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(ce)
	cf = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[285])))
	if cf != 0 {
		goto cD
	}
	j8 = Fn10115(m, 677136)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = base.F64_convert_i32_u(j8)
	fF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fF
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = rQ
	Fn9394(m, a+5744, a+2168, 2433336, a+2152)
	b = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
cE:
	am = Fn10049(m, Q, 72)
	b = m.M
	an = d + am
	*(*int64)(unsafe.Add(b, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(an)+4)) = am + 16
	cg = 0
	*(*int32)(unsafe.Add(b, uint32(an))) = cg
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = rS
	Fn10109(m, am, cg, a+2136)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(an))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = base.F64_convert_i32_u(am)
	fG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fG
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = rU
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = rV
	Fn9301(m, a+5744, a+2120, a+2104)
	b = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto bX
bT:
	*(*uint16)(unsafe.Add(b, uint32(A)+6)) = uint16(b8)
	goto bU
bN:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = base.F64_convert_i32_s(aY)
	fh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = fh
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = qA
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fh
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = qB
	jF = Fn8894(m, a+2632, a+2616, aX)
	b = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(b, uint32(g)))
	ak = jF
	aZ = jH
	goto bO
bR:
	if 18444492273895866367 < uint64(x) {
		goto cF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = x
aj:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bk
	Fn10157(m, a+5744, a+2600, 244576, 5142480)
	b = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fp
	Fn10157(m, a+5744, a+2584, 128040, 5142552)
	b = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fr
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = qS
	Fn10157(m, a+5744, a+2568, 111736, 5142624)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ft
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if qU != 1 {
		goto ak
	}
	if ft != 1 {
		goto ak
	}
	uI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	uJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	if base.F64_gt(uI, uJ) != 0 {
		goto al
	}
am:
	j1 = *(*int32)(unsafe.Add(b, uint32(g)))
	aW = j1
	aX = a1 + 1
	aY = aZ
	goto bM
cF:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto aj
al:
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = q0
	Fn10157(m, a+5744, a+2520, 244576, 5142696)
	b = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = fu
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = q2
	Fn10157(m, a+5744, a+2504, 244576, 5142768)
	b = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fw
	Fn10157(m, a+6000, a+2488, 128040, 5142840)
	b = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	V = Fn10049(m, Q, 72)
	b = m.M
	al = d + V
	*(*int64)(unsafe.Add(b, uint32(al)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(al)+4)) = V + 16
	b9 = 0
	*(*int32)(unsafe.Add(b, uint32(al))) = b9
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = q4
	Fn10109(m, V, b9, a+2472)
	b = m.M
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = q6
	Fn10109(m, V, 1, a+2456)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(al))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(V)
	fy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fy
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = q7
	Fn8761(m, a+5744, a+2440)
	b = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = fA
	jX = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fA
	Fn3492(m, a+5744, jX, a+2424)
	b = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = q8
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = q9
	jZ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if jZ == 0 {
		goto cA
	}
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = rd
	Fn9166(m, a+5744, a+2408, 128040, a+2392, 5142912, 1)
	b = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = re
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = rf
	goto am
ak:
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = qX
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = qY
	jR = Fn10149(m, a+2552, a+2536)
	b = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if jR != 1 {
		goto am
	}
	goto al
bV:
	*(*uint16)(unsafe.Add(b, uint32(B)+6)) = uint16(cb)
	goto bW
cB:
	*(*uint16)(unsafe.Add(b, uint32(C)+6)) = uint16(cd)
	goto cC
cD:
	*(*uint16)(unsafe.Add(b, uint32(D)+6)) = uint16(cf)
	goto cE
X:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fM
	fN = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = fN
	fO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fO
	Fn9303(m, a+5744, a+2040, a+2024, -1535856657)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fP
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = r1
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = r4
	Fn9870(m, a+5744, a+2008, a+1992, a+1976)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = r5
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = r6
	goto bZ
bY:
	if fK == 0 {
		goto Y
	}
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = rZ
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = r0
	kc = Fn10003(m, a+2056)
	b = m.M
	if kc == 0 {
		goto Y
	}
	goto X
b0:
	if base.B2i32(fR == 0) != 0 {
		a2 = 1
		goto Z
	}
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = se
	kh = Fn10003(m, a+1928)
	b = m.M
	a2 = base.B2i32(kh == 0)
	goto Z
b1:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(ck)
	goto b2
b3:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(cm)
	goto b4
aa:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = fY
	fZ = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = fZ
	f0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = f0
	Fn9303(m, a+5744, a+1720, a+1704, 1512546099)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = f1
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = sJ
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = sL
	Fn9876(m, a+5744, a+1688, a+1672, a+1656, a+1640)
	b = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = sN
	goto b
b6:
	if fW == 0 {
		goto ab
	}
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = sE
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = sF
	ks = Fn10003(m, a+1736)
	b = m.M
	if ks == 0 {
		goto ab
	}
	goto aa
r:
	bn = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto P
aW:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto cG
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto r
	}
cG:
	s7 = Fn9997(m, ac)
	b = m.M
	bn = s7
	goto P
aX:
	f9 = 9221120237041090560
	goto aY
s:
	bp = bo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto Q
a4:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto cH
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto s
	}
cH:
	tE = Fn9997(m, ad)
	b = m.M
	bp = tE
	goto Q
a5:
	gi = 9221120237041090560
	goto a6
}
func Fn8859(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn9813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var gk, a, gl, gm, bz, au, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, f int32
	var gN, gO, ag, gP, bA, j, bB, av, gQ, gR, gS, gT, gU, gV, gW, bC int32
	var bD, aw, gX, gY, gZ, g0, g1, g2, g3, bE, bF, k, bG, ax, g4, g5 int32
	var g6, g7, g8, g9, ha, bH, bI, ay, hb, hc, hd, he, hf, hg, hh, bJ int32
	var az, hi, hj, bK, l, bL, aA, hk, hl, hm, hn, ho, hp, hq, bM, bN int32
	var aB, hr, hs, ht, hu, hv, hw, hx, n, hy, bO, o, bP, aC, hz, hA int32
	var hB, hC, hD, hE, hF, bQ, bR, aD, hG, hH, hI, hJ, hK, hL, hM, aj int32
	var bS, p, bT, aE, hN, hO, hP, hQ, hR, hS, hT, bU, bV, aF, hU, hV int32
	var hW, hX, hY, hZ, bW, q, bX, aG, h0, h1, h2, h3, h4, h5, h6, bY int32
	var bZ, aH, h7, h8, h9, ia, ib, ic, b0, aI, id, ie, b1, r, b2, b3 int32
	var aJ, ig, ih, ii, ij, ik, il, im, b4, b5, b6, aK, in, io, ip, iq int32
	var ir, is, b7, s, b8, b9, aL, it, iu, iv, iw, ix, iy, iz, ca, cb int32
	var cc, aM, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, cd, aN int32
	var iM, iN, iO, iP, ce, iQ, iR, iS, iT, iU, iV, iW, iX, cf, iY, iZ int32
	var cg, i0, i1, i2, i3, i4, i5, ch, aO, i6, i7, i8, i9, ja, h, ak int32
	var jb, jc, al, ci, t, cj, aP, jd, je, jf, jg, jh, ji, jj, ck, cl int32
	var aQ, jk, jl, jm, jn, jo, jp, cm, u, cn, aR, jq, jr, js, jt, ju int32
	var jv, jw, co, cp, aS, jx, jy, jz, jA, jB, jC, cq, aT, jD, jE, cr int32
	var v, cs, ct, aU, jF, jG, jH, jI, jJ, jK, jL, cu, cv, cw, cx, aV int32
	var jM, jN, jO, jP, jQ, jR, cy, w, cz, cA, aW, jS, jT, jU, jV, jW int32
	var jX, jY, cB, cC, cD, cE, aX, jZ, j0, j1, j2, j3, j4, j5, j6, cF int32
	var j7, j8, i, j9, ka, am, cG, x, cH, aY, kb, kc, kd, ke, kf, kg int32
	var kh, cI, cJ, aZ, ki, kj, kk, kl, km, kn, cK, cL, y, cM, a0, ko int32
	var kp, kq, kr, ks, kt, ku, cN, cO, a1, kv, kw, kx, ky, kz, kA, cP int32
	var a2, kB, kC, kD, kE, cQ, z, cR, cS, a3, kF, kG, kH, kI, kJ, kK int32
	var kL, cT, cU, cV, cW, a4, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, cX int32
	var d, cY, cZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, c0, la, lb int64
	var lc, ld, le, lf, lg, lh, c1, c2, li, lj, lk, ll, lm, ln, c3, lo int64
	var lp, lq, lr, ls, lt, lu, lv, a5, lw, lx, ly, lz, lA, lB, c4, lC int64
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, c5, c6, c7 int64
	var c8, lQ, lR, lS, lT, lU, c9, A, lV, lW, lX, lY, lZ, l4, l5, l6 int64
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, da, db, mh, dc, mi, mj int64
	var mk, ml, mm, B, dd, de, mn, mo, mp, mq, df, dg, mr, ms, mt, mu int64
	var dh, di, mv, dj, mw, mx, my, mz, mA, C, mB, mC, mD, mE, mF, mG int64
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, dk, dl, mT, dm int64
	var mU, mV, mW, mX, mY, D, dn, do, mZ, m0, m1, m2, dp, dq, m3, m4 int64
	var m5, m6, dr, ds, m7, dt, m8, m9, na, nb, nc, nd, ne, du, dv, nf int64
	var ng, nh, ni, nj, nk, nl, nm, E, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, dw, dx, nF, dy, nG, nH int64
	var nI, nJ, nK, F, dz, dA, nL, nM, nN, nO, dB, dC, nP, nQ, nR, nS int64
	var dD, dE, nT, dF, nU, nV, nW, nX, nY, dG, G, nZ, n0, n1, n2, n3 int64
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, dH, dI, oh int64
	var dJ, oi, oj, ok, H, ol, a6, dK, om, on, a7, dL, dM, oo, op, oq int64
	var or, dN, dO, os, ot, ou, ov, dP, I, ow, ox, oy, oz, oA, oB, oC int64
	var oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, dQ, dR, oO, dS, oP int64
	var oQ, oR, oS, oT, J, oU, a8, dT, oV, oW, an, dU, dV, oX, oY, oZ int64
	var o0, dW, dX, o1, o2, o3, o4, o5, ao, K, o6, a9, dY, o7, o8, ba int64
	var o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po int64
	var L, pp, bb, dZ, pq, d0, d1, pr, ps, d2, d3, pt, pu, pv, ah, ap int64
	var pw, px, py, pz, pA, pB, pC, pD, af, d4, N, d5, d6, pE, d7, pF int64
	var pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int64
	var pW, pX, pY, pZ, p0, p1, O, p2, bc, d8, p3, p4, bd, d9, ea, p5 int64
	var p6, p7, p8, eb, ec, p9, qa, qb, qc, qd, qe, ed, P, ee, ef, qf int64
	var eg, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu int64
	var qv, qw, qx, qy, qz, qA, qB, qC, Q, qD, be, eh, qE, qF, bf, ei int64
	var ej, qG, qH, qI, qJ, ek, el, qK, qL, qM, qN, qO, qP, em, qQ, qR int64
	var qS, qT, qU, qV, en, qW, qX, qY, qZ, eo, ep, q0, q1, q2, q3, q4 int64
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, eq, ri, rj int64
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, er int64
	var rz, rA, rB, rC, rD, rE, bg, rF, rG, rH, rI, es, et, rJ, rK, rL int64
	var rM, rN, rO, rP, rQ, rR, rS, bh, bi, rT, rU, eu, rV, rW, rX, rY int64
	var rZ, R, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd int64
	var se, sf, sg, sh, ev, ew, si, ex, sj, sk, sl, sm, sn, S, ey, ez int64
	var so, sp, sq, sr, eA, eB, ss, st, su, sv, eC, eD, sw, eE, sx, sy int64
	var sz, sA, sB, sC, sD, T, sE, bj, eF, sF, sG, bk, sH, sI, sJ, sK int64
	var sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, U, eG int64
	var eH, sZ, s0, eI, eJ, s1, s2, s3, eK, bl, s4, eL, s5, s6, eM, aq int64
	var eN, s7, s8, s9, ta, tb, tc, td, te, eO, V, eP, eQ, eR, tf, tg int64
	var eS, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv int64
	var tw, tx, ty, eT, W, eU, eV, eW, tz, eX, eY, tA, tB, eZ, e0, tC int64
	var tD, tE, bm, e1, X, e2, e3, e4, tF, tG, e5, tH, tI, tJ, tK, tL int64
	var tM, tN, tO, tP, tQ, tR, tS, e6, Y, e7, e8, e9, tT, fa, fb, tU int64
	var tV, fc, fd, tW, tX, tY, bn, tZ, t0, t1, t2, t3, t4, t5, t6, fe int64
	var t7, t8, t9, ua, ub, Z, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul int64
	var um, un, uo, up, uq, ur, us, ut, ff, fg, uu, fh, uv, uw, ux, uy int64
	var uz, aa, fi, fj, uA, uB, uC, uD, fk, fl, uE, uF, uG, uH, fm, fn int64
	var uI, fo, uJ, uK, uL, uM, uN, uO, uP, ab, uQ, bo, fp, uR, uS, bp int64
	var uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8 int64
	var u9, va, ac, fq, fr, vb, vc, fs, ft, vd, ve, vf, fu, bq, vg, fv int64
	var vh, fw, vi, fx, ar, fy, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs int64
	var fz, fA, fB, ad, fC, fD, fE, vt, vu, fF, vv, vw, vx, vy, vz, vA int64
	var vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, fG, ae, fH, fI int64
	var fJ, vN, fK, fL, vO, vP, fM, fN, vQ, vR, vS, fO, vT, vU, vV, vW int64
	var vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8 int64
	var fP, fQ, fR, fS, fT, v9, wa, wb, wc, wd, we, c, wf, wg, wh, wi float64
	var wj, fU, fV, wk, wl, wm, wn, wo, wp, fW, wq, br, wr, ws, wt, wu float64
	var fX, wv, bs, bt, ww, wx, fY, wy, bu, wz, wA, fZ, wB, ai, wC, wD float64
	var wE, f0, wF, bv, wG, wH, wI, f1, wJ, bw, wK, wL, f2, f3, wM, wN float64
	var f4, wO, wP, f5, wQ, wR, wS, f6, wT, wU, f7, wV, wW, f8, f9, e float64
	var wX, wY, wZ, w0, w1, ga, w2, bx, w3, w4, w5, as, gb, w6, w7, w8 float64
	var gc, w9, xa, xb, gd, ge, g, xc, xd, xe, xf, xg, gf, xh, by, xi float64
	var xj, xk, at, gg, xl, xm, xn, xo, gh, gi, xp, xq, xr, xs, gj float64
	_, _ = gP, hy
	gk = m.G0
	a = gk - 7488
	m.G0 = a
	if 33030144 <= uint32(a+5408) {
		goto aB
	}
	gl = *(*int32)(unsafe.Add(b, _consts[12]))
	if uint32(gl-(a+5408)) < 131073 {
		goto aB
	}
	Fn8678(m, a+5408)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
aB:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = d
	fP = *(*float64)(unsafe.Add(b, uint32(l2)))
	cY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	fQ = *(*float64)(unsafe.Add(b, uint32(l3)))
	cZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if cZ != 1 {
		goto bB
	}
	if cY != 1 {
		goto i
	}
	if base.F64_eq(fP, fQ) != 0 {
		goto k
	}
i:
	k8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = k9
	Fn10157(m, a+5392, a+4080, 1196768, 6350288)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	if 1 < uint64(c0+-1) {
		goto bC
	}
	fR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) != 1 {
		goto C
	}
l:
	lo = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = lr
	Fn9665(m, a+5360, a+3936, a+3920)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = lv
	Fn9665(m, a+5344, a+3904, a+3888)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	a5 = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))))
	if a5 != 72 {
		goto bD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	gz = *(*int32)(unsafe.Add(b, _consts[0]))
	v9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	gA = *(*int32)(unsafe.Add(b, uint32(gz+base.I32_trunc_sat_f64_u(v9))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = base.F64_convert_i32_u(gA)
bE:
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = lB
	c4 = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))))
	if c4 != 72 {
		goto bF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = 1
	gC = *(*int32)(unsafe.Add(b, _consts[0]))
	wa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	gD = *(*int32)(unsafe.Add(b, uint32(gC+base.I32_trunc_sat_f64_u(wa))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = base.F64_convert_i32_u(gD)
bG:
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	if lE != 1 {
		goto aC
	}
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	if lF != 1 {
		goto aC
	}
	wb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	wc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	if base.F64_lt(wb, wc) != 0 {
		goto aD
	}
bH:
	if c4 != 72 {
		goto bI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = 1
	gK = *(*int32)(unsafe.Add(b, _consts[0]))
	we = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	gL = *(*int32)(unsafe.Add(b, uint32(gK+base.I32_trunc_sat_f64_u(we))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = base.F64_convert_i32_u(gL)
D:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = c5
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	c = float64(0)
	c7 = a5
bJ:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = c
	c8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = c8
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	if lQ != c8 {
		goto bK
	}
	wf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if base.F64_lt(c, wf) != 0 {
		goto aE
	}
bL:
	er = c7 & 4294967295
	if er != 72 {
		goto bM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	i0 = *(*int32)(unsafe.Add(b, _consts[0]))
	wV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	i1 = *(*int32)(unsafe.Add(b, uint32(i0+base.I32_trunc_sat_f64_u(wV))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = base.F64_convert_i32_u(i1)
bN:
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = rD
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = rE
	bg = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))))
	if bg != 72 {
		goto bO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = 1
	i3 = *(*int32)(unsafe.Add(b, _consts[0]))
	wW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	i4 = *(*int32)(unsafe.Add(b, uint32(i3+base.I32_trunc_sat_f64_u(wW))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = base.F64_convert_i32_u(i4)
bP:
	f8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	f9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	if et != 1 {
		goto bQ
	}
	if es != 1 {
		goto c
	}
	if base.F64_ne(f8, f9) != 0 {
		goto c
	}
E:
	rR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = rS
	Fn10157(m, a+7472, a+3648, 1196896, 6350792)
	b = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bh
	i9 = Fn10129(m, a+3632, 1197520, 6)
	b = m.M
	if i9 != 0 {
		goto bR
	}
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = rU
	ja = Fn10129(m, a+3616, 1110376, 7)
	b = m.M
	if ja == 0 {
		goto aF
	}
bR:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	ak = base.I32_wrap_i64(bg)
	e = float64(0)
bS:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = e
	eu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eu
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	if rV != eu {
		goto bT
	}
	wX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if base.F64_lt(e, wX) != 0 {
		goto aG
	}
aF:
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = t3
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = t4
	j7 = Fn10129(m, a+2704, 1197536, 4)
	b = m.M
	if j7 != 0 {
		goto bU
	}
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = t6
	j8 = Fn10129(m, a+2688, 1110376, 7)
	b = m.M
	if j8 == 0 {
		goto aH
	}
bU:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	g = float64(0)
bV:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = g
	fe = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fe
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	if t7 != fe {
		goto bW
	}
	xc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if base.F64_lt(g, xc) != 0 {
		goto aI
	}
aH:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
b:
	m.G0 = a + 7488
	return
a:
	return
k:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
bB:
	bz = base.I32_wrap_i64(cY)
	au = base.I32_wrap_i64(cZ)
	if au&-129 != 67 {
		goto bX
	}
	if bz&-129 == 67 {
		goto bY
	}
bX:
	if au != bz {
		goto i
	}
	if au != 4 {
		goto bZ
	}
	k0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = k3
	gn = Fn10146(m, a+4144, a+4128)
	b = m.M
	if gn == 0 {
		goto k
	}
	goto i
bZ:
	if base.I32_trunc_sat_f64_u(fP) == base.I32_trunc_sat_f64_u(fQ) {
		goto k
	}
	goto i
bY:
	k4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = k7
	gp = Fn10130(m, a+4112, a+4096)
	b = m.M
	if gp == 0 {
		goto i
	}
	goto k
C:
	lc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = ld
	Fn10157(m, a+5376, a+4048, 1196752, 6350360)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = lf
	gt = Fn10129(m, a+4032, 1196728, 4)
	b = m.M
	if gt == 0 {
		goto l
	}
	lg = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = lh
	Fn10157(m, a+7472, a+4016, 1141560, 6350432)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c1
	gv = Fn10129(m, a+4000, 1113960, 7)
	b = m.M
	if gv != 0 {
		goto l
	}
	li = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ln
	Fn9812(m, a+7472, a+3984, a+3968, a+3952)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	fT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_wrap_i64(c3) != 0 {
		goto b0
	}
	if base.I32_trunc_sat_f64_u(fT) == 0 {
		goto l
	}
b0:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c3
	*(*float64)(unsafe.Add(b, uint32(l0))) = fT
	goto b
bC:
	if c0 == 0 {
		goto C
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = lb
	gr = Fn10003(m, a+4064)
	b = m.M
	if gr != 0 {
		goto l
	}
	goto C
bD:
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = lx
	Fn9872(m, a+7472, a+3872)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = lz
	goto bE
bF:
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = lD
	Fn9872(m, a+5312, a+3856)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto bG
aD:
	if a5 != 72 {
		goto b1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = 1
	gH = *(*int32)(unsafe.Add(b, _consts[0]))
	wd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	gI = *(*int32)(unsafe.Add(b, uint32(gH+base.I32_trunc_sat_f64_u(wd))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = base.F64_convert_i32_u(gI)
	goto D
aC:
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = lJ
	gF = Fn10149(m, a+3840, a+3824)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF != -1 {
		goto bH
	}
	goto aD
b1:
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = lL
	Fn9872(m, a+5280, a+3792)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto D
bI:
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = lN
	Fn9872(m, a+7472, a+3808)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = lP
	goto D
d:
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	if rs != 1 {
		goto aJ
	}
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	if rt != 1 {
		goto aJ
	}
	wT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	wU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	cg = base.F64_lt(wT, wU)
b2:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if cg != 0 {
		goto b3
	}
	f7 = float64(1)
b4:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = f7
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ry
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	goto b
b5:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c
	if aj != 72 {
		goto b6
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto aK
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto aK
	}
	r = base.I32_trunc_sat_f64_u(c)
b7:
	if 2147483646 < uint32(r) {
		goto aL
	}
	if base.F64_ne(c, base.F64_convert_i32_u(r)) != 0 {
		goto aL
	}
	wC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	b2 = base.I32_trunc_sat_f64_u(wC)
	b3 = *(*int32)(unsafe.Add(b, _consts[0]))
	aJ = b3 + b2
	ig = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if uint32(ig) <= uint32(r) {
		goto b8
	}
	ih = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	if uint32(r) < uint32(ih) {
		goto b9
	}
b8:
	d4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = d4
m:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = d6
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = pE
	if base.I32_wrap_i64(d6) != 0 {
		goto ca
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = base.F64_convert_i32_u(b2)
	d7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d7
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = pF
	Fn9424(m, a+7472, a+496, r)
	b = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = pH
ca:
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = pJ
F:
	b4 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	if b4 != 72 {
		goto cb
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[0]))
	wD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	b6 = base.I32_trunc_sat_f64_u(wD)
	aK = b5 + b6
	in = *(*int32)(unsafe.Add(b, uint32(aK)))
	if uint32(in) < 4 {
		goto n
	}
	io = *(*int32)(unsafe.Add(b, uint32(aK)+8))
	if uint32(io) < 4 {
		goto n
	}
	ip = *(*int32)(unsafe.Add(b, uint32(aK)+4))
	O = *(*int64)(unsafe.Add(b, uint32(b5+ip)+24))
	if O == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(O) {
		goto cc
	}
	bd = 1
	bv = base.F64_reinterpret_i64(O)
aM:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = bv
aN:
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = qd
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = qe
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c
	if n != 72 {
		goto cd
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto aO
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto aO
	}
	s = base.I32_trunc_sat_f64_u(c)
ce:
	if 2147483646 < uint32(s) {
		goto aP
	}
	if base.F64_ne(c, base.F64_convert_i32_u(s)) != 0 {
		goto aP
	}
	wG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	b8 = base.I32_trunc_sat_f64_u(wG)
	b9 = *(*int32)(unsafe.Add(b, _consts[0]))
	aL = b9 + b8
	it = *(*int32)(unsafe.Add(b, uint32(aL)))
	if uint32(it) <= uint32(s) {
		goto cf
	}
	iu = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	if uint32(s) < uint32(iu) {
		goto cg
	}
cf:
	ed = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ed
o:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = ef
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = qf
	if base.I32_wrap_i64(ef) != 0 {
		goto ch
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = base.F64_convert_i32_u(b8)
	eg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eg
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = qg
	Fn9424(m, a+7472, a+304, s)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = qi
ch:
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = qk
G:
	ca = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	if ca != 72 {
		goto ci
	}
	cb = *(*int32)(unsafe.Add(b, _consts[0]))
	wH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	cc = base.I32_trunc_sat_f64_u(wH)
	aM = cb + cc
	iA = *(*int32)(unsafe.Add(b, uint32(aM)))
	if uint32(iA) < 4 {
		goto p
	}
	iB = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	if uint32(iB) < 4 {
		goto p
	}
	iC = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(cb+iC)+24))
	if Q == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(Q) {
		goto cj
	}
	bw = base.F64_reinterpret_i64(Q)
	bf = 1
aQ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = bf
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = bw
aR:
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = qP
	em = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))))
	if em != 72 {
		goto ck
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	iG = *(*int32)(unsafe.Add(b, _consts[0]))
	wK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	iH = *(*int32)(unsafe.Add(b, uint32(iG+base.I32_trunc_sat_f64_u(wK))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = base.F64_convert_i32_u(iH)
cl:
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = qV
	en = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))))
	if en != 72 {
		goto cm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = 1
	iJ = *(*int32)(unsafe.Add(b, _consts[0]))
	wL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	iK = *(*int32)(unsafe.Add(b, uint32(iJ+base.I32_trunc_sat_f64_u(wL))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = base.F64_convert_i32_u(iK)
cn:
	f2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	f3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if ep != 1 {
		goto co
	}
	if eo != 1 {
		goto e
	}
	if base.F64_ne(f2, f3) != 0 {
		goto e
	}
H:
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	if q8 != 1 {
		goto aS
	}
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	if q9 != 1 {
		goto aS
	}
	wM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	wN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	ce = base.F64_lt(wM, wN)
cp:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if ce != 0 {
		goto cq
	}
	f4 = float64(1)
cr:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = f4
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = re
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	goto b
aE:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = c
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	ag = base.I32_wrap_i64(c9)
	gP = base.B2i32(ag != 72)
	if ag != 72 {
		goto cs
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto aT
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto aT
	}
	j = base.I32_trunc_sat_f64_u(c)
ct:
	if 2147483646 < uint32(j) {
		goto aU
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto aU
	}
	wg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	bB = base.I32_trunc_sat_f64_u(wg)
	av = f + bB
	gQ = *(*int32)(unsafe.Add(b, uint32(av)))
	if uint32(gQ) <= uint32(j) {
		goto I
	}
	gR = *(*int32)(unsafe.Add(b, uint32(av)+8))
	if uint32(gR) <= uint32(j) {
		goto I
	}
	gS = *(*int32)(unsafe.Add(b, uint32(av)+4))
	A = *(*int64)(unsafe.Add(b, uint32(f+gS+j<<3)))
	if A == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(A) {
		goto cu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = A
J:
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = db
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = mh
	if base.I32_wrap_i64(db) != 0 {
		goto cv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = base.F64_convert_i32_u(bB)
	dc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dc
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = mi
	Fn9424(m, a+7472, a+1808, j)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = mk
cv:
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mm
K:
	bC = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	if bC != 72 {
		goto cw
	}
	wh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	bD = base.I32_trunc_sat_f64_u(wh)
	aw = f + bD
	gX = *(*int32)(unsafe.Add(b, uint32(aw)))
	if gX == 0 {
		goto L
	}
	gY = *(*int32)(unsafe.Add(b, uint32(aw)+8))
	if gY == 0 {
		goto L
	}
	gZ = *(*int32)(unsafe.Add(b, uint32(aw)+4))
	B = *(*int64)(unsafe.Add(b, uint32(f+gZ)))
	if B == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(B) {
		goto cx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = B
M:
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = di
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = mv
	if base.I32_wrap_i64(di) != 0 {
		goto cy
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = base.F64_convert_i32_u(bD)
	dj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dj
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = mw
	Fn9424(m, a+5296, a+1728, 0)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
cy:
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = my
aV:
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = mA
	Fn9667(m, a+5264, a+1712)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = c
	bE = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	if bE != 72 {
		goto cz
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto aW
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto aW
	}
	k = base.I32_trunc_sat_f64_u(c)
cA:
	if 2147483646 < uint32(k) {
		goto aX
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto aX
	}
	wi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	bG = base.I32_trunc_sat_f64_u(wi)
	ax = f + bG
	g4 = *(*int32)(unsafe.Add(b, uint32(ax)))
	if uint32(g4) <= uint32(k) {
		goto N
	}
	g5 = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if uint32(g5) <= uint32(k) {
		goto N
	}
	g6 = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	C = *(*int64)(unsafe.Add(b, uint32(f+g6+k<<3)))
	if C == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(C) {
		goto cB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = C
O:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = dl
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = mT
	if base.I32_wrap_i64(dl) != 0 {
		goto cC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = base.F64_convert_i32_u(bG)
	dm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dm
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = mU
	Fn9424(m, a+7472, a+1600, k)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = mW
cC:
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mY
P:
	bH = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	if bH != 72 {
		goto cD
	}
	wj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	bI = base.I32_trunc_sat_f64_u(wj)
	ay = f + bI
	hb = *(*int32)(unsafe.Add(b, uint32(ay)))
	if hb == 0 {
		goto Q
	}
	hc = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if hc == 0 {
		goto Q
	}
	hd = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	D = *(*int64)(unsafe.Add(b, uint32(f+hd)))
	if D == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(D) {
		goto cE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = D
R:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = ds
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = m7
	if base.I32_wrap_i64(ds) != 0 {
		goto cF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = base.F64_convert_i32_u(bI)
	dt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dt
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = m8
	Fn9424(m, a+7472, a+1520, 0)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = na
cF:
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = nc
aY:
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ne
	Fn9667(m, a+5248, a+1504)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	fU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	fV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	if dv != 1 {
		goto cG
	}
	if du != 1 {
		goto d
	}
	if base.F64_ne(fU, fV) != 0 {
		goto d
	}
S:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = c
	if ag != 72 {
		goto cH
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto aZ
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto aZ
	}
	l = base.I32_trunc_sat_f64_u(c)
cI:
	if 2147483646 < uint32(l) {
		goto a0
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto a0
	}
	wk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	bL = base.I32_trunc_sat_f64_u(wk)
	aA = f + bL
	hk = *(*int32)(unsafe.Add(b, uint32(aA)))
	if uint32(hk) <= uint32(l) {
		goto T
	}
	hl = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(hl) <= uint32(l) {
		goto T
	}
	hm = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	E = *(*int64)(unsafe.Add(b, uint32(f+hm+l<<3)))
	if E == 0 {
		goto T
	}
	if 18444492273895866367 < uint64(E) {
		goto cJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = E
U:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = dx
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = nF
	if base.I32_wrap_i64(dx) != 0 {
		goto cK
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = base.F64_convert_i32_u(bL)
	dy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dy
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = nG
	Fn9424(m, a+7472, a+1328, l)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = nI
cK:
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = nK
V:
	bM = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	if bM != 72 {
		goto cL
	}
	wl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	bN = base.I32_trunc_sat_f64_u(wl)
	aB = f + bN
	hr = *(*int32)(unsafe.Add(b, uint32(aB)))
	if uint32(hr) < 4 {
		goto W
	}
	hs = *(*int32)(unsafe.Add(b, uint32(aB)+8))
	if uint32(hs) <= 3 {
		goto W
	}
	ht = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	F = *(*int64)(unsafe.Add(b, uint32(f+ht)+24))
	if F == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(F) {
		goto cM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = F
X:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = dE
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = nT
	if base.I32_wrap_i64(dE) != 0 {
		goto cN
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = base.F64_convert_i32_u(bN)
	dF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dF
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = nU
	Fn9424(m, a+7472, a+1248, 3)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = nW
cN:
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = nY
a1:
	dG = c9 & 4294967295
	hx = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	if hx != 0 {
		goto cO
	}
	wm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	if base.I32_trunc_sat_f64_u(wm) == 0 {
		af = dG
		goto j
	}
cO:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c
	n = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	hy = base.B2i32(n != 72)
	if n != 72 {
		goto cP
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto a2
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto a2
	}
	o = base.I32_trunc_sat_f64_u(c)
cQ:
	if 2147483646 < uint32(o) {
		goto a3
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto a3
	}
	wn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	bP = base.I32_trunc_sat_f64_u(wn)
	aC = f + bP
	hz = *(*int32)(unsafe.Add(b, uint32(aC)))
	if uint32(hz) <= uint32(o) {
		goto Y
	}
	hA = *(*int32)(unsafe.Add(b, uint32(aC)+8))
	if uint32(hA) <= uint32(o) {
		goto Y
	}
	hB = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	G = *(*int64)(unsafe.Add(b, uint32(f+hB+o<<3)))
	if G == 0 {
		goto Y
	}
	if 18444492273895866367 < uint64(G) {
		goto cR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = G
Z:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = dI
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = oh
	if base.I32_wrap_i64(dI) != 0 {
		goto cS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = base.F64_convert_i32_u(bP)
	dJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dJ
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = oi
	Fn9424(m, a+5232, a+1136, o)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
cS:
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = ok
aa:
	bQ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	if bQ != 72 {
		goto cT
	}
	wo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	bR = base.I32_trunc_sat_f64_u(wo)
	aD = f + bR
	hG = *(*int32)(unsafe.Add(b, uint32(aD)))
	if uint32(hG) < 4 {
		goto q
	}
	hH = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	if uint32(hH) < 4 {
		goto q
	}
	hI = *(*int32)(unsafe.Add(b, uint32(aD)+4))
	H = *(*int64)(unsafe.Add(b, uint32(f+hI)+24))
	if H == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(H) {
		goto cU
	}
	a7 = 1
	br = base.F64_reinterpret_i64(H)
a4:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = a7
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = br
a5:
	hM = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	if hM != 0 {
		goto cV
	}
	wr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	if base.I32_trunc_sat_f64_u(wr) == 0 {
		af = dG
		goto j
	}
cV:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	aj = base.I32_wrap_i64(dP)
	if aj != 72 {
		goto cW
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto a6
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto a6
	}
	p = base.I32_trunc_sat_f64_u(c)
cX:
	if 2147483646 < uint32(p) {
		goto a7
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto a7
	}
	ws = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	bT = base.I32_trunc_sat_f64_u(ws)
	aE = f + bT
	hN = *(*int32)(unsafe.Add(b, uint32(aE)))
	if uint32(hN) <= uint32(p) {
		goto ab
	}
	hO = *(*int32)(unsafe.Add(b, uint32(aE)+8))
	if uint32(hO) <= uint32(p) {
		goto ab
	}
	hP = *(*int32)(unsafe.Add(b, uint32(aE)+4))
	I = *(*int64)(unsafe.Add(b, uint32(f+hP+p<<3)))
	if I == 0 {
		goto ab
	}
	if 18444492273895866367 < uint64(I) {
		goto cY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = I
ac:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = dR
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = oO
	if base.I32_wrap_i64(dR) != 0 {
		goto cZ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = base.F64_convert_i32_u(bT)
	dS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dS
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = oP
	Fn9424(m, a+7472, a+944, p)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = oR
cZ:
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = oT
ad:
	bU = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	if bU != 72 {
		goto c0
	}
	wt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	bV = base.I32_trunc_sat_f64_u(wt)
	aF = f + bV
	hU = *(*int32)(unsafe.Add(b, uint32(aF)))
	if uint32(hU) < 4 {
		goto r
	}
	hV = *(*int32)(unsafe.Add(b, uint32(aF)+8))
	if uint32(hV) < 4 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(b, uint32(aF)+4))
	J = *(*int64)(unsafe.Add(b, uint32(f+hW)+24))
	if J == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(J) {
		goto c1
	}
	an = 1
	bs = base.F64_reinterpret_i64(J)
a8:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = an
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = bs
	ao = an
c2:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = c
	bt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	if n != 72 {
		goto c3
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto a9
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto a9
	}
	q = base.I32_trunc_sat_f64_u(c)
c4:
	if 2147483646 < uint32(q) {
		goto ba
	}
	if base.F64_ne(c, base.F64_convert_i32_u(q)) != 0 {
		goto ba
	}
	ww = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	bX = base.I32_trunc_sat_f64_u(ww)
	aG = f + bX
	h0 = *(*int32)(unsafe.Add(b, uint32(aG)))
	if uint32(h0) <= uint32(q) {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(b, uint32(aG)+8))
	if uint32(h1) <= uint32(q) {
		goto s
	}
	h2 = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	K = *(*int64)(unsafe.Add(b, uint32(f+h2+q<<3)))
	if K == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(K) {
		goto c5
	}
	bu = base.F64_reinterpret_i64(K)
	ba = 1
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = ba
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = bu
ae:
	bY = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	if bY != 72 {
		goto c6
	}
	wz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	bZ = base.I32_trunc_sat_f64_u(wz)
	aH = f + bZ
	h7 = *(*int32)(unsafe.Add(b, uint32(aH)))
	if uint32(h7) < 4 {
		goto t
	}
	h8 = *(*int32)(unsafe.Add(b, uint32(aH)+8))
	if uint32(h8) < 4 {
		goto t
	}
	h9 = *(*int32)(unsafe.Add(b, uint32(aH)+4))
	L = *(*int64)(unsafe.Add(b, uint32(f+h9)+24))
	if L == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(L) {
		goto c7
	}
	ai = base.F64_reinterpret_i64(L)
	ah = 1
bc:
	ap = dP & 4294967295
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = ao
	if ao != 1 {
		goto c8
	}
	if ah != 1 {
		goto f
	}
	if base.F64_ne(bt, ai) != 0 {
		goto f
	}
	af = ap
j:
	c = base.F64_add(c, float64(1))
	c7 = af
	goto bJ
bK:
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = lU
	gN = Fn10149(m, a+3776, a+3760)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != -1 {
		goto bL
	}
	goto aE
I:
	da = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = da
	goto J
cs:
	if ag&-129 != 67 {
		goto c9
	}
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = l8
	Fn9060(m, a+7472, a+1872, a+1856)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ma
	goto K
aT:
	if base.F64_gt(c, float64(0)) != 0 {
		goto da
	}
	bA = 0
db:
	j = bA
	goto ct
da:
	bA = -1
	goto db
aU:
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = lY
	Fn9878(m, a+7472, a+1840, a+1824)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = lZ
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = l4
	goto K
cu:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto J
c9:
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = me
	Fn9878(m, a+7472, a+1904, a+1888)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mg
	goto K
L:
	dh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dh
	goto M
cw:
	if bC&-129 != 67 {
		goto dc
	}
	dd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = dd
	de = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = de
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = mo
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = de
	Fn9060(m, a+7472, a+1760, a+1744)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = mq
	goto aV
cx:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto M
dc:
	df = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = df
	dg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = dg
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ms
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dg
	Fn9878(m, a+7472, a+1792, a+1776)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = mu
	goto aV
N:
	dk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dk
	goto O
cz:
	if bE&-129 != 67 {
		goto dd
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = mK
	Fn9060(m, a+7472, a+1664, a+1648)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mM
	goto P
aW:
	if base.F64_gt(c, float64(0)) != 0 {
		goto de
	}
	bF = 0
df:
	k = bF
	goto cA
de:
	bF = -1
	goto df
aX:
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = mE
	Fn9878(m, a+7472, a+1632, a+1616)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mG
	goto P
cB:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto O
dd:
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = mQ
	Fn9878(m, a+7472, a+1696, a+1680)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mS
	goto P
Q:
	dr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dr
	goto R
cD:
	if bH&-129 != 67 {
		goto dg
	}
	dn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = dn
	do = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = do
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = do
	Fn9060(m, a+7472, a+1552, a+1536)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = m2
	goto aY
cE:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto R
dg:
	dp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = dp
	dq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = dq
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = m4
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dq
	Fn9878(m, a+7472, a+1584, a+1568)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = m6
	goto aY
cG:
	bJ = base.I32_wrap_i64(du)
	az = base.I32_wrap_i64(dv)
	if az&-129 != 67 {
		goto dh
	}
	if bJ&-129 == 67 {
		goto di
	}
dh:
	if az != bJ {
		goto d
	}
	if az != 4 {
		goto dj
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ni
	hi = Fn10146(m, a+1488, a+1472)
	b = m.M
	if hi != 0 {
		goto d
	}
	goto S
dj:
	if base.I32_trunc_sat_f64_u(fU) != base.I32_trunc_sat_f64_u(fV) {
		goto d
	}
	goto S
di:
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = nm
	hj = Fn10130(m, a+1456, a+1440)
	b = m.M
	if hj != 0 {
		goto S
	}
	goto d
T:
	dw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dw
	goto U
cH:
	if ag&-129 != 67 {
		goto dk
	}
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = nw
	Fn9060(m, a+7472, a+1392, a+1376)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ny
	goto V
aZ:
	if base.F64_gt(c, float64(0)) != 0 {
		goto dl
	}
	bK = 0
dm:
	l = bK
	goto cI
dl:
	bK = -1
	goto dm
a0:
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = nq
	Fn9878(m, a+7472, a+1360, a+1344)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ns
	goto V
cJ:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto U
dk:
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = nC
	Fn9878(m, a+7472, a+1424, a+1408)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = nE
	goto V
W:
	dD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dD
	goto X
cL:
	if bM&-129 != 67 {
		goto dn
	}
	dz = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = dz
	dA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = dA
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = nM
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dA
	Fn9060(m, a+7472, a+1280, a+1264)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = nO
	goto a1
cM:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto X
dn:
	dB = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = dB
	dC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = dC
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = nQ
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dC
	Fn9878(m, a+7472, a+1312, a+1296)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = nS
	goto a1
f:
	goto b5
Y:
	dH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dH
	goto Z
cP:
	if n&-129 != 67 {
		goto do
	}
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = n8
	Fn9060(m, a+7472, a+1200, a+1184)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = oa
	goto aa
a2:
	if base.F64_gt(c, float64(0)) != 0 {
		goto dp
	}
	bO = 0
dq:
	o = bO
	goto cQ
dp:
	bO = -1
	goto dq
a3:
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = n2
	Fn9878(m, a+7472, a+1168, a+1152)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = n4
	goto aa
cR:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto Z
do:
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = oe
	Fn9878(m, a+7472, a+1232, a+1216)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = og
	goto aa
cT:
	if bQ&-129 != 67 {
		goto dr
	}
	dL = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = dL
	dM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = dM
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = op
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dM
	Fn9060(m, a+7472, a+1088, a+1072)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = or
	goto a5
q:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = base.F64_convert_i32_u(bR)
	dK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dK
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = om
	Fn9424(m, a+7472, a+1056, 3)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	a7 = on
	br = wq
	goto a4
cU:
	if H&4398046511104 == 0 {
		goto ds
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	a6 = ol
	fW = wp
dt:
	if base.I32_wrap_i64(a6) != 0 {
		a7 = a6
		br = fW
		goto a4
	}
	goto q
ds:
	a6 = int64(uint64(H)>>43) & 255
	fW = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto dt
dr:
	dN = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = dN
	dO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = dO
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ot
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dO
	Fn9878(m, a+7472, a+1120, a+1104)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = ov
	goto a5
ab:
	dQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = dQ
	goto ac
cW:
	if aj&-129 != 67 {
		goto du
	}
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = oF
	Fn9060(m, a+7472, a+1008, a+992)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = oH
	goto ad
a6:
	if base.F64_gt(c, float64(0)) != 0 {
		goto dv
	}
	bS = 0
dw:
	p = bS
	goto cX
dv:
	bS = -1
	goto dw
a7:
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = oz
	Fn9878(m, a+7472, a+976, a+960)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = oA
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = oB
	goto ad
cY:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto ac
du:
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = oI
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = oK
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = oL
	Fn9878(m, a+7472, a+1040, a+1024)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = oN
	goto ad
c0:
	if bU&-129 != 67 {
		goto dx
	}
	dU = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = dU
	dV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = dV
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = oY
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dV
	Fn9060(m, a+7472, a+896, a+880)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = o0
dy:
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	ao = o5
	goto c2
r:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = base.F64_convert_i32_u(bV)
	dT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dT
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = oV
	Fn9424(m, a+7472, a+864, 3)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	an = oW
	bs = wv
	goto a8
c1:
	if J&4398046511104 == 0 {
		goto dz
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	a8 = oU
	fX = wu
dA:
	if base.I32_wrap_i64(a8) != 0 {
		an = a8
		bs = fX
		goto a8
	}
	goto r
dz:
	a8 = int64(uint64(J)>>43) & 255
	fX = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto dA
dx:
	dW = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = dW
	dX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = dX
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = o2
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dX
	Fn9878(m, a+7472, a+928, a+912)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = o4
	goto dy
c3:
	if n&-129 != 67 {
		goto dB
	}
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = pg
	Fn9060(m, a+7472, a+816, a+800)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = pi
	goto ae
a9:
	if base.F64_gt(c, float64(0)) != 0 {
		goto dC
	}
	bW = 0
dD:
	q = bW
	goto c4
dC:
	bW = -1
	goto dD
ba:
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = pa
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = pc
	Fn9878(m, a+5200, a+784, a+768)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto ae
s:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = base.F64_convert_i32_u(bX)
	dY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dY
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = o7
	Fn9424(m, a+7472, a+752, q)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bu = wy
	ba = o8
	goto bb
c5:
	if K&4398046511104 == 0 {
		goto dE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	fY = wx
	a9 = o6
dF:
	if base.I32_wrap_i64(a9) != 0 {
		bu = fY
		ba = a9
		goto bb
	}
	goto s
dE:
	fY = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	a9 = int64(uint64(K)>>43) & 255
	goto dF
dB:
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = pm
	Fn9878(m, a+7472, a+848, a+832)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = po
	goto ae
af:
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	ai = wB
	ah = pv
	goto bc
c6:
	if bY&-129 != 67 {
		goto dG
	}
	d0 = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = d0
	d1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = d1
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ps
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d1
	Fn9060(m, a+7472, a+704, a+688)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto af
t:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = base.F64_convert_i32_u(bZ)
	dZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dZ
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = pq
	Fn9424(m, a+7472, a+672, 3)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto af
c7:
	if L&4398046511104 == 0 {
		goto dH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	fZ = wA
	bb = pp
dI:
	if base.I32_wrap_i64(bb) != 0 {
		ai = fZ
		ah = bb
		goto bc
	}
	goto t
dH:
	fZ = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	bb = int64(uint64(L)>>43) & 255
	goto dI
dG:
	d2 = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = d2
	d3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = d3
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = pu
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d3
	Fn9878(m, a+7472, a+736, a+720)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto af
c8:
	b0 = base.I32_wrap_i64(ah)
	aI = base.I32_wrap_i64(ao)
	if aI&-129 != 67 {
		goto dJ
	}
	if b0&-129 == 67 {
		goto dK
	}
dJ:
	if aI != b0 {
		goto f
	}
	if aI != 4 {
		goto dL
	}
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = pw
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = pz
	id = Fn10146(m, a+656, a+640)
	b = m.M
	if id != 0 {
		goto f
	}
	af = ap
	goto j
dL:
	if base.I32_trunc_sat_f64_u(bt) != base.I32_trunc_sat_f64_u(ai) {
		goto f
	}
	af = ap
	goto j
dK:
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = pD
	ie = Fn10130(m, a+624, a+608)
	b = m.M
	if ie != 0 {
		af = ap
		goto j
	}
	goto f
b6:
	if aj&-129 != 67 {
		goto dM
	}
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = pQ
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = pT
	Fn9060(m, a+7472, a+560, a+544)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = pV
	goto F
aK:
	if base.F64_gt(c, float64(0)) != 0 {
		goto dN
	}
	b1 = 0
dO:
	r = b1
	goto b7
dN:
	b1 = -1
	goto dO
aL:
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = pN
	Fn9878(m, a+7472, a+528, a+512)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = pO
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = pP
	goto F
b9:
	ii = *(*int32)(unsafe.Add(b, uint32(aJ)+4))
	N = *(*int64)(unsafe.Add(b, uint32(b3+ii+r<<3)))
	if N == 0 {
		d5 = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = d5
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = d5
		goto m
	}
	if !(18444492273895866367 < uint64(N)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = N
		goto m
	}
	if N&4398046511104 != 0 {
		Fn9998(m, a+7472, N)
		b = m.M
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto m
dM:
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = pZ
	Fn9878(m, a+7472, a+592, a+576)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = p1
	goto F
cb:
	if b4&-129 != 67 {
		goto dP
	}
	d9 = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = d9
	ea = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = ea
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p6
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ea
	Fn9060(m, a+7472, a+448, a+432)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = p7
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = p8
	goto aN
n:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = base.F64_convert_i32_u(b6)
	d8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d8
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p3
	Fn9424(m, a+7472, a+416, 3)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bd = p4
	bv = wF
	goto aM
cc:
	if O&4398046511104 == 0 {
		goto dQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bc = p2
	f0 = wE
dR:
	if base.I32_wrap_i64(bc) != 0 {
		bd = bc
		bv = f0
		goto aM
	}
	goto n
dQ:
	bc = int64(uint64(O)>>43) & 255
	f0 = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto dR
dP:
	eb = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = eb
	ec = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = ec
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p9
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = qa
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ec
	Fn9878(m, a+7472, a+480, a+464)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = qb
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = qc
	goto aN
cd:
	if n&-129 != 67 {
		goto dS
	}
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = qu
	Fn9060(m, a+7472, a+368, a+352)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = qw
	goto G
aO:
	if base.F64_gt(c, float64(0)) != 0 {
		goto dT
	}
	b7 = 0
dU:
	s = b7
	goto ce
dT:
	b7 = -1
	goto dU
aP:
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = qm
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = qo
	Fn9878(m, a+7472, a+336, a+320)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = qq
	goto G
cg:
	iv = *(*int32)(unsafe.Add(b, uint32(aL)+4))
	P = *(*int64)(unsafe.Add(b, uint32(b9+iv+s<<3)))
	if P == 0 {
		ee = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = ee
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ee
		goto o
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = P
		goto o
	}
	if P&4398046511104 != 0 {
		Fn9998(m, a+7472, P)
		b = m.M
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto o
dS:
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = qy
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = qA
	Fn9878(m, a+7472, a+400, a+384)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = qB
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = qC
	goto G
ci:
	if ca&-129 != 67 {
		goto dV
	}
	ei = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = ei
	ej = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = ej
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = qH
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ej
	Fn9060(m, a+7472, a+256, a+240)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = qJ
	goto aR
p:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = base.F64_convert_i32_u(cc)
	eh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eh
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = qE
	Fn9424(m, a+7472, a+224, 3)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bw = wJ
	bf = qF
	goto aQ
cj:
	if Q&4398046511104 == 0 {
		goto dW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	f1 = wI
	be = qD
dX:
	if base.I32_wrap_i64(be) != 0 {
		bw = f1
		bf = be
		goto aQ
	}
	goto p
dW:
	f1 = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	be = int64(uint64(Q)>>43) & 255
	goto dX
dV:
	ek = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ek
	el = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = el
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = qK
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = qL
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = el
	Fn9878(m, a+7472, a+288, a+272)
	b = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = qN
	goto aR
ck:
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = qQ
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = qR
	Fn9872(m, a+7472, a+208)
	b = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = qS
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = qT
	goto cl
cm:
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = qX
	Fn9872(m, a+7472, a+192)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = qZ
	goto cn
e:
	if em != 72 {
		goto dY
	}
	iQ = *(*int32)(unsafe.Add(b, _consts[0]))
	wO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	iR = *(*int32)(unsafe.Add(b, uint32(iQ+base.I32_trunc_sat_f64_u(wO))))
	f5 = base.F64_convert_i32_u(iR)
	eq = 1
dZ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = eq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = f5
	if en != 72 {
		goto d0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = 1
	iT = *(*int32)(unsafe.Add(b, _consts[0]))
	wQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	iU = *(*int32)(unsafe.Add(b, uint32(iT+base.I32_trunc_sat_f64_u(wQ))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = base.F64_convert_i32_u(iU)
d1:
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	if rm != 1 {
		goto bd
	}
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	if rn != 1 {
		goto bd
	}
	wR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	wS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	cf = base.F64_lt(wR, wS)
d2:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if cf != 0 {
		goto d3
	}
	f6 = float64(1)
d4:
	*(*float64)(unsafe.Add(b, uint32(l0))) = f6
	goto b
co:
	cd = base.I32_wrap_i64(eo)
	aN = base.I32_wrap_i64(ep)
	if aN&-129 != 67 {
		goto d5
	}
	if cd&-129 == 67 {
		goto d6
	}
d5:
	if aN != cd {
		goto e
	}
	if aN != 4 {
		goto d7
	}
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = q2
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q3
	iM = Fn10146(m, a+176, a+160)
	b = m.M
	if iM != 0 {
		goto e
	}
	goto H
d7:
	if base.I32_trunc_sat_f64_u(f2) != base.I32_trunc_sat_f64_u(f3) {
		goto e
	}
	goto H
d6:
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q6
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = q7
	iN = Fn10130(m, a+144, a+128)
	b = m.M
	if iN != 0 {
		goto H
	}
	goto e
aS:
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = rd
	iO = Fn10149(m, a+112, a+96)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	ce = base.B2i32(iO == -1)
	goto cp
cq:
	f4 = float64(-1)
	goto cr
dY:
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = rg
	Fn9872(m, a+7472, a+80)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	wP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	f5 = wP
	eq = rh
	goto dZ
d0:
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ri
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = rj
	Fn9872(m, a+7472, a+64)
	b = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = rl
	goto d1
bd:
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ro
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = rr
	iW = Fn10149(m, a+48, a+32)
	b = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	cf = base.B2i32(iW == -1)
	goto d2
d3:
	f6 = float64(-1)
	goto d4
aJ:
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a))) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = rx
	iY = Fn10149(m, a+16, a)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	cg = base.B2i32(iY == -1)
	goto b2
b3:
	f7 = float64(-1)
	goto b4
bM:
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = rA
	Fn9872(m, a+7472, a+3744)
	b = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = rC
	goto bN
bO:
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = rG
	Fn9872(m, a+7472, a+3728)
	b = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = rI
	goto bP
c:
	if er != 72 {
		goto d8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	kS = *(*int32)(unsafe.Add(b, _consts[0]))
	xp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	kT = *(*int32)(unsafe.Add(b, uint32(kS+base.I32_trunc_sat_f64_u(xp))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = base.F64_convert_i32_u(kT)
d9:
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = vY
	if bg != 72 {
		goto ea
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = 1
	kV = *(*int32)(unsafe.Add(b, _consts[0]))
	xq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	kW = *(*int32)(unsafe.Add(b, uint32(kV+base.I32_trunc_sat_f64_u(xq))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = base.F64_convert_i32_u(kW)
eb:
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if v3 != 1 {
		goto be
	}
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	if v4 != 1 {
		goto be
	}
	xr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	xs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	cX = base.F64_lt(xr, xs)
ec:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if cX != 0 {
		goto ed
	}
	gj = float64(1)
ee:
	*(*float64)(unsafe.Add(b, uint32(l0))) = gj
	goto b
bQ:
	ch = base.I32_wrap_i64(es)
	aO = base.I32_wrap_i64(et)
	if aO&-129 != 67 {
		goto ef
	}
	if ch&-129 == 67 {
		goto eg
	}
ef:
	if aO != ch {
		goto c
	}
	if aO != 4 {
		goto eh
	}
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = rK
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = rM
	i6 = Fn10146(m, a+3712, a+3696)
	b = m.M
	if i6 != 0 {
		goto c
	}
	goto E
eh:
	if base.I32_trunc_sat_f64_u(f8) != base.I32_trunc_sat_f64_u(f9) {
		goto c
	}
	goto E
eg:
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = rQ
	i7 = Fn10130(m, a+3680, a+3664)
	b = m.M
	if i7 != 0 {
		goto E
	}
	goto c
ei:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = e
	if al != 72 {
		goto ej
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto bf
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto bf
	}
	v = base.I32_trunc_sat_f64_u(e)
ek:
	if 2147483646 < uint32(v) {
		goto bg
	}
	if base.F64_ne(e, base.F64_convert_i32_u(v)) != 0 {
		goto bg
	}
	w6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	cs = base.I32_trunc_sat_f64_u(w6)
	ct = *(*int32)(unsafe.Add(b, _consts[0]))
	aU = ct + cs
	jF = *(*int32)(unsafe.Add(b, uint32(aU)))
	if uint32(jF) <= uint32(v) {
		goto el
	}
	jG = *(*int32)(unsafe.Add(b, uint32(aU)+8))
	if uint32(v) < uint32(jG) {
		goto em
	}
el:
	eO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eO
u:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_wrap_i64(eQ) != 0 {
		eS = eQ
		goto en
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = base.F64_convert_i32_u(cs)
	eR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = eR
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = tf
	Fn9424(m, a+7472, a+3024, v)
	b = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	eS = tg
en:
	w7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = eS
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = w7
ag:
	cu = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	if cu != 72 {
		goto eo
	}
	w8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	cv = base.I32_trunc_sat_f64_u(w8)
	cw = 1
	cx = *(*int32)(unsafe.Add(b, _consts[0]))
	aV = cx + cv
	jM = *(*int32)(unsafe.Add(b, uint32(aV)))
	if uint32(jM) <= uint32(cw) {
		goto ep
	}
	jN = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	if uint32(cw) < uint32(jN) {
		goto eq
	}
ep:
	eT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eT
v:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_wrap_i64(eV) != 0 {
		bm = eV
		goto er
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = base.F64_convert_i32_u(cv)
	eW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = eW
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = tz
	Fn9424(m, a+7472, a+2944, 1)
	b = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
bh:
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	bm = tE
er:
	gc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = e
	if ak != 72 {
		goto es
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto bi
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto bi
	}
	w = base.I32_trunc_sat_f64_u(e)
et:
	if 2147483646 < uint32(w) {
		goto bj
	}
	if base.F64_ne(e, base.F64_convert_i32_u(w)) != 0 {
		goto bj
	}
	w9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	cz = base.I32_trunc_sat_f64_u(w9)
	cA = *(*int32)(unsafe.Add(b, _consts[0]))
	aW = cA + cz
	jS = *(*int32)(unsafe.Add(b, uint32(aW)))
	if uint32(jS) <= uint32(w) {
		goto eu
	}
	jT = *(*int32)(unsafe.Add(b, uint32(aW)+8))
	if uint32(w) < uint32(jT) {
		goto ev
	}
eu:
	e1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = e1
w:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_wrap_i64(e3) != 0 {
		e5 = e3
		goto ew
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(cz)
	e4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = e4
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = tF
	Fn9424(m, a+7472, a+2832, w)
	b = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	e5 = tG
ew:
	xa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = e5
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = xa
ah:
	cB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	if cB != 72 {
		goto ex
	}
	xb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	cC = base.I32_trunc_sat_f64_u(xb)
	cD = 1
	cE = *(*int32)(unsafe.Add(b, _consts[0]))
	aX = cE + cC
	jZ = *(*int32)(unsafe.Add(b, uint32(aX)))
	if uint32(jZ) <= uint32(cD) {
		goto ey
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	if uint32(cD) < uint32(j0) {
		goto ez
	}
ey:
	e6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = e6
x:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_wrap_i64(e8) != 0 {
		bn = e8
		goto eA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = base.F64_convert_i32_u(cC)
	e9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = e9
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = tT
	Fn9424(m, a+7472, a+2752, 1)
	b = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
bk:
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	bn = tY
eA:
	gd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = bn
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = bm
	if bm != 1 {
		goto bl
	}
	if bn != 1 {
		goto bl
	}
	cF = base.F64_lt(gc, gd)
eB:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if cF != 0 {
		goto eC
	}
	ge = float64(1)
eD:
	*(*float64)(unsafe.Add(b, uint32(l0))) = ge
	goto b
aG:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = e
	al = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	if al != 72 {
		goto eE
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto bm
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto bm
	}
	t = base.I32_trunc_sat_f64_u(e)
eF:
	if 2147483646 < uint32(t) {
		goto bn
	}
	if base.F64_ne(e, base.F64_convert_i32_u(t)) != 0 {
		goto bn
	}
	wY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	cj = base.I32_trunc_sat_f64_u(wY)
	aP = h + cj
	jd = *(*int32)(unsafe.Add(b, uint32(aP)))
	if uint32(jd) <= uint32(t) {
		goto ai
	}
	je = *(*int32)(unsafe.Add(b, uint32(aP)+8))
	if uint32(je) <= uint32(t) {
		goto ai
	}
	jf = *(*int32)(unsafe.Add(b, uint32(aP)+4))
	R = *(*int64)(unsafe.Add(b, uint32(h+jf+t<<3)))
	if R == 0 {
		goto ai
	}
	if 18444492273895866367 < uint64(R) {
		goto eG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = R
aj:
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = ew
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = si
	if base.I32_wrap_i64(ew) != 0 {
		goto eH
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = base.F64_convert_i32_u(cj)
	ex = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = ex
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = sj
	Fn9424(m, a+7472, a+3472, t)
	b = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = sk
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = sl
eH:
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = sm
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = sn
ak:
	ck = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	if ck != 72 {
		goto eI
	}
	wZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	cl = base.I32_trunc_sat_f64_u(wZ)
	aQ = h + cl
	jk = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if uint32(jk) < 2 {
		goto al
	}
	jl = *(*int32)(unsafe.Add(b, uint32(aQ)+8))
	if uint32(jl) <= 1 {
		goto al
	}
	jm = *(*int32)(unsafe.Add(b, uint32(aQ)+4))
	S = *(*int64)(unsafe.Add(b, uint32(h+jm)+8))
	if S == 0 {
		goto al
	}
	if 18444492273895866367 < uint64(S) {
		goto eJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = S
am:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = eD
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = sw
	if base.I32_wrap_i64(eD) != 0 {
		goto eK
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = base.F64_convert_i32_u(cl)
	eE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = eE
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = sx
	Fn9424(m, a+7472, a+3392, 1)
	b = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = sz
eK:
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = sB
bo:
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = sD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = e
	if ak != 72 {
		goto eL
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto bp
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto bp
	}
	u = base.I32_trunc_sat_f64_u(e)
eM:
	if 2147483646 < uint32(u) {
		goto bq
	}
	if base.F64_ne(e, base.F64_convert_i32_u(u)) != 0 {
		goto bq
	}
	w0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	cn = base.I32_trunc_sat_f64_u(w0)
	aR = h + cn
	jq = *(*int32)(unsafe.Add(b, uint32(aR)))
	if uint32(jq) <= uint32(u) {
		goto y
	}
	jr = *(*int32)(unsafe.Add(b, uint32(aR)+8))
	if uint32(jr) <= uint32(u) {
		goto y
	}
	js = *(*int32)(unsafe.Add(b, uint32(aR)+4))
	T = *(*int64)(unsafe.Add(b, uint32(h+js+u<<3)))
	if T == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(T) {
		goto eN
	}
	bk = 1
	bx = base.F64_reinterpret_i64(T)
br:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = bk
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = bx
an:
	co = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	if co != 72 {
		goto eO
	}
	w3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	cp = base.I32_trunc_sat_f64_u(w3)
	aS = h + cp
	jx = *(*int32)(unsafe.Add(b, uint32(aS)))
	if uint32(jx) < 2 {
		goto ao
	}
	jy = *(*int32)(unsafe.Add(b, uint32(aS)+8))
	if uint32(jy) <= 1 {
		goto ao
	}
	jz = *(*int32)(unsafe.Add(b, uint32(aS)+4))
	U = *(*int64)(unsafe.Add(b, uint32(h+jz)+8))
	if U == 0 {
		goto ao
	}
	if 18444492273895866367 < uint64(U) {
		goto eP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = U
ap:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = bl
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = s4
	if base.I32_wrap_i64(bl) != 0 {
		eM = bl
		goto eQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_convert_i32_u(cp)
	eL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = eL
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = s5
	Fn9424(m, a+5216, a+3200, 1)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	eM = s6
eQ:
	w5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	aq = eM
	as = w5
eR:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = as
	gb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	if eN != 1 {
		goto eS
	}
	if aq != 1 {
		goto g
	}
	if base.F64_ne(gb, as) != 0 {
		goto g
	}
aq:
	e = base.F64_add(e, float64(1))
	goto bS
bT:
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = rX
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = rZ
	jb = Fn10149(m, a+3600, a+3584)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb != -1 {
		goto aF
	}
	goto aG
ai:
	ev = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ev
	goto aj
eE:
	if al&-129 != 67 {
		goto eT
	}
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = r6
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = r8
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = r9
	Fn9060(m, a+7472, a+3536, a+3520)
	b = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = sa
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = sb
	goto ak
bm:
	if base.F64_gt(e, float64(0)) != 0 {
		goto eU
	}
	ci = 0
eV:
	t = ci
	goto eF
eU:
	ci = -1
	goto eV
bn:
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = r1
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = r3
	Fn9878(m, a+7472, a+3504, a+3488)
	b = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = r4
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = r5
	goto ak
eG:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto aj
eT:
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = sc
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = se
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = sf
	Fn9878(m, a+7472, a+3568, a+3552)
	b = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = sg
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = sh
	goto ak
al:
	eC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eC
	goto am
eI:
	if ck&-129 != 67 {
		goto eW
	}
	ey = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = ey
	ez = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ez
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = so
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = sp
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ez
	Fn9060(m, a+7472, a+3424, a+3408)
	b = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = sq
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = sr
	goto bo
eJ:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto am
eW:
	eA = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = eA
	eB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = eB
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = st
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = eB
	Fn9878(m, a+7472, a+3456, a+3440)
	b = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = su
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = sv
	goto bo
eL:
	if ak&-129 != 67 {
		goto eX
	}
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = sP
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = sQ
	Fn9060(m, a+7472, a+3344, a+3328)
	b = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = sS
	goto an
bp:
	if base.F64_gt(e, float64(0)) != 0 {
		goto eY
	}
	cm = 0
eZ:
	u = cm
	goto eM
eY:
	cm = -1
	goto eZ
bq:
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = sJ
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = sK
	Fn9878(m, a+7472, a+3312, a+3296)
	b = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = sL
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = sM
	goto an
y:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = base.F64_convert_i32_u(cn)
	eF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = eF
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = sF
	Fn9424(m, a+7472, a+3280, u)
	b = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	w2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bk = sG
	bx = w2
	goto br
eN:
	if T&4398046511104 == 0 {
		goto e0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	w1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bj = sE
	ga = w1
e1:
	if base.I32_wrap_i64(bj) != 0 {
		bk = bj
		bx = ga
		goto br
	}
	goto y
e0:
	bj = int64(uint64(T)>>43) & 255
	ga = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto e1
eX:
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = sT
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = sV
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = sW
	Fn9878(m, a+7472, a+3376, a+3360)
	b = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = sX
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = sY
	goto an
ao:
	eK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eK
	goto ap
eO:
	if co&-129 != 67 {
		goto e2
	}
	eG = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = eG
	eH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = eH
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = s0
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = eH
	Fn9060(m, a+7472, a+3232, a+3216)
	b = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
e3:
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	w4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	aq = s3
	as = w4
	goto eR
eP:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto ap
e2:
	eI = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = eI
	eJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = eJ
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = s2
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = eJ
	Fn9878(m, a+7472, a+3264, a+3248)
	b = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto e3
g:
	goto ei
eS:
	cq = base.I32_wrap_i64(aq)
	aT = base.I32_wrap_i64(eN)
	if aT&-129 != 67 {
		goto e4
	}
	if cq&-129 == 67 {
		goto e5
	}
e4:
	if aT != cq {
		goto g
	}
	if aT != 4 {
		goto e6
	}
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = s8
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ta
	jD = Fn10146(m, a+3184, a+3168)
	b = m.M
	if jD != 0 {
		goto g
	}
	goto aq
e6:
	if base.I32_trunc_sat_f64_u(gb) != base.I32_trunc_sat_f64_u(as) {
		goto g
	}
	goto aq
e5:
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = td
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = te
	jE = Fn10130(m, a+3152, a+3136)
	b = m.M
	if jE != 0 {
		goto aq
	}
	goto g
ej:
	if al&-129 != 67 {
		goto e7
	}
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = to
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = tq
	Fn9060(m, a+7472, a+3088, a+3072)
	b = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = ts
	goto ag
bf:
	if base.F64_gt(e, float64(0)) != 0 {
		goto e8
	}
	cr = 0
e9:
	v = cr
	goto ek
e8:
	cr = -1
	goto e9
bg:
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = tk
	Fn9878(m, a+7472, a+3056, a+3040)
	b = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = tm
	goto ag
em:
	jH = *(*int32)(unsafe.Add(b, uint32(aU)+4))
	V = *(*int64)(unsafe.Add(b, uint32(ct+jH+v<<3)))
	if V == 0 {
		eP = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eP
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eP
		goto u
	}
	if !(18444492273895866367 < uint64(V)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = V
		goto u
	}
	if V&4398046511104 != 0 {
		Fn9998(m, a+7472, V)
		b = m.M
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto u
e7:
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = tu
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = tv
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = tw
	Fn9878(m, a+7472, a+3120, a+3104)
	b = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = ty
	goto ag
eo:
	if cu&-129 != 67 {
		goto fa
	}
	eX = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = eX
	eY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = eY
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = tA
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = tB
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = eY
	Fn9060(m, a+7472, a+2976, a+2960)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto bh
eq:
	jO = *(*int32)(unsafe.Add(b, uint32(aV)+4))
	W = *(*int64)(unsafe.Add(b, uint32(cx+jO+8)))
	if W == 0 {
		eU = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = eU
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eU
		goto v
	}
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = W
		goto v
	}
	if W&4398046511104 != 0 {
		Fn9998(m, a+7472, W)
		b = m.M
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto v
fa:
	eZ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = eZ
	e0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = e0
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = tC
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = tD
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = e0
	Fn9878(m, a+7472, a+3008, a+2992)
	b = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto bh
es:
	if ak&-129 != 67 {
		goto fb
	}
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = tL
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = tN
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = tO
	Fn9060(m, a+5120, a+2896, a+2880)
	b = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto ah
bi:
	if base.F64_gt(e, float64(0)) != 0 {
		goto fc
	}
	cy = 0
fd:
	w = cy
	goto et
fc:
	cy = -1
	goto fd
bj:
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = tH
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = tK
	Fn9878(m, a+5120, a+2864, a+2848)
	b = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto ah
ev:
	jU = *(*int32)(unsafe.Add(b, uint32(aW)+4))
	X = *(*int64)(unsafe.Add(b, uint32(cA+jU+w<<3)))
	if X == 0 {
		e2 = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = e2
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = e2
		goto w
	}
	if !(18444492273895866367 < uint64(X)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = X
		goto w
	}
	if X&4398046511104 != 0 {
		Fn9998(m, a+7472, X)
		b = m.M
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto w
fb:
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = tS
	Fn9878(m, a+5120, a+2928, a+2912)
	b = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto ah
ex:
	if cB&-129 != 67 {
		goto fe
	}
	fa = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fa
	fb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = fb
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = tU
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = tV
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = fb
	Fn9060(m, a+7472, a+2784, a+2768)
	b = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto bk
ez:
	j1 = *(*int32)(unsafe.Add(b, uint32(aX)+4))
	Y = *(*int64)(unsafe.Add(b, uint32(cE+j1+8)))
	if Y == 0 {
		e7 = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = e7
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = e7
		goto x
	}
	if !(18444492273895866367 < uint64(Y)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = Y
		goto x
	}
	if Y&4398046511104 != 0 {
		Fn9998(m, a+7472, Y)
		b = m.M
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto x
fe:
	fc = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = fc
	fd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fd
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = tX
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = fd
	Fn9878(m, a+7472, a+2816, a+2800)
	b = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto bk
bl:
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = tZ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = t0
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = t1
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = t2
	j5 = Fn10149(m, a+2736, a+2720)
	b = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	cF = base.B2i32(j5 == -1)
	goto eB
eC:
	ge = float64(-1)
	goto eD
ff:
	vr = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = vs
	Fn10157(m, a+7472, a+2192, 1141872, 6350864)
	b = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fz
	kE = Fn10129(m, a+2176, 1141888, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = g
	if am != 72 {
		goto fg
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto bs
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto bs
	}
	z = base.I32_trunc_sat_f64_u(g)
fh:
	if 2147483646 < uint32(z) {
		goto bt
	}
	if base.F64_ne(g, base.F64_convert_i32_u(z)) != 0 {
		goto bt
	}
	xl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	cR = base.I32_trunc_sat_f64_u(xl)
	cS = *(*int32)(unsafe.Add(b, _consts[0]))
	a3 = cS + cR
	kF = *(*int32)(unsafe.Add(b, uint32(a3)))
	if uint32(kF) <= uint32(z) {
		goto fi
	}
	kG = *(*int32)(unsafe.Add(b, uint32(a3)+8))
	if uint32(z) < uint32(kG) {
		goto fj
	}
fi:
	fB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fB
z:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_wrap_i64(fD) != 0 {
		fF = fD
		goto fk
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = base.F64_convert_i32_u(cR)
	fE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fE
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = vt
	Fn9424(m, a+7472, a+2064, z)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	fF = vu
fk:
	xm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = fF
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = xm
ar:
	cT = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	if cT != 72 {
		goto fl
	}
	xn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	cU = base.I32_trunc_sat_f64_u(xn)
	cV = 2
	cW = *(*int32)(unsafe.Add(b, _consts[0]))
	a4 = cW + cU
	kM = *(*int32)(unsafe.Add(b, uint32(a4)))
	if uint32(kM) <= uint32(cV) {
		goto fm
	}
	kN = *(*int32)(unsafe.Add(b, uint32(a4)+8))
	if uint32(cV) < uint32(kN) {
		goto fn
	}
fm:
	fG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fG
A:
	fI = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))))
	if fI != 0 {
		fO = fI
		goto fo
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = base.F64_convert_i32_u(cU)
	fJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fJ
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = vN
	Fn9424(m, a+7472, a+1984, 2)
	b = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
bu:
	vS = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))))
	fO = vS
fo:
	xo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if kE == base.I32_trunc_sat_f64_u(xo) {
		goto fp
	}
	gh = float64(1)
fq:
	if base.I32_wrap_i64(fO) == 2 {
		goto fr
	}
	gi = float64(1)
fs:
	*(*float64)(unsafe.Add(b, uint32(l0))) = gi
	goto b
aI:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = g
	am = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	if am != 72 {
		goto ft
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto bv
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto bv
	}
	x = base.I32_trunc_sat_f64_u(g)
fu:
	if 2147483646 < uint32(x) {
		goto bw
	}
	if base.F64_ne(g, base.F64_convert_i32_u(x)) != 0 {
		goto bw
	}
	xd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	cH = base.I32_trunc_sat_f64_u(xd)
	aY = i + cH
	kb = *(*int32)(unsafe.Add(b, uint32(aY)))
	if uint32(kb) <= uint32(x) {
		goto as
	}
	kc = *(*int32)(unsafe.Add(b, uint32(aY)+8))
	if uint32(kc) <= uint32(x) {
		goto as
	}
	kd = *(*int32)(unsafe.Add(b, uint32(aY)+4))
	Z = *(*int64)(unsafe.Add(b, uint32(i+kd+x<<3)))
	if Z == 0 {
		goto as
	}
	if 18444492273895866367 < uint64(Z) {
		goto fv
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = Z
at:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = fg
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = uu
	if base.I32_wrap_i64(fg) != 0 {
		goto fw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = base.F64_convert_i32_u(cH)
	fh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fh
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = uv
	Fn9424(m, a+7472, a+2544, x)
	b = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = uw
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = ux
fw:
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = uy
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = uz
au:
	cI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	if cI != 72 {
		goto fx
	}
	xe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	cJ = base.I32_trunc_sat_f64_u(xe)
	aZ = i + cJ
	ki = *(*int32)(unsafe.Add(b, uint32(aZ)))
	if uint32(ki) < 3 {
		goto av
	}
	kj = *(*int32)(unsafe.Add(b, uint32(aZ)+8))
	if uint32(kj) <= 2 {
		goto av
	}
	kk = *(*int32)(unsafe.Add(b, uint32(aZ)+4))
	aa = *(*int64)(unsafe.Add(b, uint32(i+kk)+16))
	if aa == 0 {
		goto av
	}
	if 18444492273895866367 < uint64(aa) {
		goto fy
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = aa
aw:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = fn
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = uI
	if base.I32_wrap_i64(fn) != 0 {
		goto fz
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = base.F64_convert_i32_u(cJ)
	fo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fo
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = uJ
	Fn9424(m, a+7472, a+2464, 2)
	b = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = uL
fz:
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = uM
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = uN
bx:
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = uO
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = uP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = g
	cK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	if cK != 72 {
		goto fA
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto by
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto by
	}
	y = base.I32_trunc_sat_f64_u(g)
fB:
	if 2147483646 < uint32(y) {
		goto bz
	}
	if base.F64_ne(g, base.F64_convert_i32_u(y)) != 0 {
		goto bz
	}
	xf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	cM = base.I32_trunc_sat_f64_u(xf)
	a0 = i + cM
	ko = *(*int32)(unsafe.Add(b, uint32(a0)))
	if uint32(ko) <= uint32(y) {
		goto B
	}
	kp = *(*int32)(unsafe.Add(b, uint32(a0)+8))
	if uint32(kp) <= uint32(y) {
		goto B
	}
	kq = *(*int32)(unsafe.Add(b, uint32(a0)+4))
	ab = *(*int64)(unsafe.Add(b, uint32(i+kq+y<<3)))
	if ab == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(ab) {
		goto fC
	}
	bp = 1
	by = base.F64_reinterpret_i64(ab)
bA:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = bp
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = by
ax:
	cN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	if cN != 72 {
		goto fD
	}
	xi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	cO = base.I32_trunc_sat_f64_u(xi)
	a1 = i + cO
	kv = *(*int32)(unsafe.Add(b, uint32(a1)))
	if uint32(kv) < 3 {
		goto ay
	}
	kw = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	if uint32(kw) <= 2 {
		goto ay
	}
	kx = *(*int32)(unsafe.Add(b, uint32(a1)+4))
	ac = *(*int64)(unsafe.Add(b, uint32(i+kx)+16))
	if ac == 0 {
		goto ay
	}
	if 18444492273895866367 < uint64(ac) {
		goto fE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ac
az:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = bq
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = vg
	if base.I32_wrap_i64(bq) != 0 {
		fx = bq
		goto fF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = base.F64_convert_i32_u(cO)
	fv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = fv
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = vh
	Fn9424(m, a+7472, a+2272, 2)
	b = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = fw
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = vi
	fx = fw
fF:
	xk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	ar = fx
	at = xk
fG:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = at
	gg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	if fy != 1 {
		goto fH
	}
	if ar != 1 {
		goto h
	}
	if base.F64_ne(gg, at) != 0 {
		goto h
	}
aA:
	g = base.F64_add(g, float64(1))
	goto bV
bW:
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ua
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ub
	j9 = Fn10149(m, a+2672, a+2656)
	b = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if j9 != -1 {
		goto aH
	}
	goto aI
as:
	ff = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ff
	goto at
ft:
	if am&-129 != 67 {
		goto fI
	}
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = uj
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = uk
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ul
	Fn9060(m, a+7472, a+2608, a+2592)
	b = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = um
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = un
	goto au
bv:
	if base.F64_gt(g, float64(0)) != 0 {
		goto fJ
	}
	cG = 0
fK:
	x = cG
	goto fu
fJ:
	cG = -1
	goto fK
bw:
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = uc
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ud
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = uf
	Fn9878(m, a+7472, a+2576, a+2560)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = uh
	goto au
fv:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto at
fI:
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = up
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = uq
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ur
	Fn9878(m, a+7472, a+2640, a+2624)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = us
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ut
	goto au
av:
	fm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fm
	goto aw
fx:
	if cI&-129 != 67 {
		goto fL
	}
	fi = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = fi
	fj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = fj
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = uA
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = uB
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fj
	Fn9060(m, a+7472, a+2496, a+2480)
	b = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = uC
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = uD
	goto bx
fy:
	if aa&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto aw
fL:
	fk = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = fk
	fl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = fl
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = uE
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = uF
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fl
	Fn9878(m, a+7472, a+2528, a+2512)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = uG
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = uH
	goto bx
fA:
	if cK&-129 != 67 {
		goto fM
	}
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = uZ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = u0
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = u1
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = u2
	Fn9060(m, a+7472, a+2416, a+2400)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = u3
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = u4
	goto ax
by:
	if base.F64_gt(g, float64(0)) != 0 {
		goto fN
	}
	cL = 0
fO:
	y = cL
	goto fB
fN:
	cL = -1
	goto fO
bz:
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = uU
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = uV
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = uW
	Fn9878(m, a+7472, a+2384, a+2368)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = uX
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = uY
	goto ax
B:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = base.F64_convert_i32_u(cM)
	fp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fp
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = uR
	Fn9424(m, a+7472, a+2352, y)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	xh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bp = uS
	by = xh
	goto bA
fC:
	if ab&4398046511104 == 0 {
		goto fP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	xg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	bo = uQ
	gf = xg
fQ:
	if base.I32_wrap_i64(bo) != 0 {
		bp = bo
		by = gf
		goto bA
	}
	goto B
fP:
	bo = int64(uint64(ab)>>43) & 255
	gf = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto fQ
fM:
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = u5
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = u6
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = u7
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = u8
	Fn9878(m, a+7472, a+2448, a+2432)
	b = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = va
	goto ax
ay:
	fu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fu
	goto az
fD:
	if cN&-129 != 67 {
		goto fR
	}
	fq = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = fq
	fr = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = fr
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = vb
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = vc
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fr
	Fn9060(m, a+7472, a+2304, a+2288)
	b = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
fS:
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	xj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	ar = vf
	at = xj
	goto fG
fE:
	if ac&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto az
fR:
	fs = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = fs
	ft = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = ft
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ve
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ft
	Fn9878(m, a+7472, a+2336, a+2320)
	b = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto fS
h:
	goto ff
fH:
	cP = base.I32_wrap_i64(ar)
	a2 = base.I32_wrap_i64(fy)
	if a2&-129 != 67 {
		goto fT
	}
	if cP&-129 == 67 {
		goto fU
	}
fT:
	if a2 != cP {
		goto h
	}
	if a2 != 4 {
		goto fV
	}
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = vl
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = vm
	kB = Fn10146(m, a+2256, a+2240)
	b = m.M
	if kB != 0 {
		goto h
	}
	goto aA
fV:
	if base.I32_trunc_sat_f64_u(gg) != base.I32_trunc_sat_f64_u(at) {
		goto h
	}
	goto aA
fU:
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = vn
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = vo
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = vp
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = vq
	kC = Fn10130(m, a+2224, a+2208)
	b = m.M
	if kC != 0 {
		goto aA
	}
	goto h
fg:
	if am&-129 != 67 {
		goto fW
	}
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = vB
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = vD
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = vE
	Fn9060(m, a+7472, a+2128, a+2112)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = vF
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = vG
	goto ar
bs:
	if base.F64_gt(g, float64(0)) != 0 {
		goto fX
	}
	cQ = 0
fY:
	z = cQ
	goto fh
fX:
	cQ = -1
	goto fY
bt:
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = vw
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = vx
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = vy
	Fn9878(m, a+7472, a+2096, a+2080)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = vz
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = vA
	goto ar
fj:
	kH = *(*int32)(unsafe.Add(b, uint32(a3)+4))
	ad = *(*int64)(unsafe.Add(b, uint32(cS+kH+z<<3)))
	if ad == 0 {
		fC = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fC
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fC
		goto z
	}
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ad
		goto z
	}
	if ad&4398046511104 != 0 {
		Fn9998(m, a+7472, ad)
		b = m.M
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto z
fW:
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = vH
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = vI
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = vJ
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = vK
	Fn9878(m, a+7472, a+2160, a+2144)
	b = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = vM
	goto ar
fl:
	if cT&-129 != 67 {
		goto fZ
	}
	fK = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = fK
	fL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = fL
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = vO
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = vP
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fL
	Fn9060(m, a+7472, a+2016, a+2000)
	b = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto bu
fn:
	kO = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	ae = *(*int64)(unsafe.Add(b, uint32(cW+kO+16)))
	if ae == 0 {
		fH = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fH
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fH
		goto A
	}
	if !(18444492273895866367 < uint64(ae)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ae
		goto A
	}
	if ae&4398046511104 != 0 {
		Fn9998(m, a+7472, ae)
		b = m.M
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto A
fZ:
	fM = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = fM
	fN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = fN
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = vQ
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = vR
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fN
	Fn9878(m, a+7472, a+2048, a+2032)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto bu
fp:
	gh = float64(-1)
	goto fq
fr:
	gi = gh
	goto fs
d8:
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = vT
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = vU
	Fn9872(m, a+7472, a+1968)
	b = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = vV
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = vW
	goto d9
ea:
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = v0
	Fn9872(m, a+7472, a+1952)
	b = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = v1
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = v2
	goto eb
be:
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = v6
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = v8
	kY = Fn10149(m, a+1936, a+1920)
	b = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	cX = base.B2i32(kY == -1)
	goto ec
ed:
	gj = float64(-1)
	goto ee
}
