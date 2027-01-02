package p75

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p74"
	"math"
	"unsafe"
)

func Fn2642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e7, b, e8, e9, d, ag, e, fa, fb, fc, aR, aS, fd, fe, ff, fg int32
	var fh, aT, fi, fj, fk, fl, aU, Q, aV, aW, A, ah, fm, fn, fo, fp int32
	var aX, aY, h, aZ, ai, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, a0, fE, a1, fF, fG, a2, a3, fH, fI, fJ, a4, f, a5 int32
	var fK, fL, fM, aj, fN, a6, R, fO, fP, fQ, a7, S, a8, a9, ak, fR int32
	var fS, B, ba, bb, fT, fU, fV, bc, bd, be, bf, bg, fW, bh, bi, fX int32
	var fY, bj, bk, fZ, f0, f1, f2, bl, bm, f3, f4, f5, f6, bn, bo, f7 int32
	var f8, f9, ga, gb, gc, gd, bp, bq, ge, br, T, bs, C, al, bt, gf int32
	var gg, gh, am, bu, gi, gj, bv, bw, gk, gl, gm, gn, gp, gq, bx, by int32
	var gr, gs, gt, gu, bz, an, g, bA, gv, gw, gx, ao, gy, gz, gA, bB int32
	var bC, gB, gC, gD, bD, U, bE, bF, y, gE, gF, gG, bG, bH, i, bI int32
	var ap, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, bJ, bK, gZ, g0, g1, g2, g3, g4, bL, V, bM, D, aq int32
	var bN, g5, g6, g7, ar, bO, g8, g9, bP, bQ, ha, hb, hc, hd, he, hf int32
	var hg, hh, bR, bS, bT, bU, hi, hj, hk, bV, bW, hl, hm, bX, bY, hn int32
	var ho, bZ, b0, hp, hq, hr, hs, ht, hu, hv, b1, b2, hw, hx, hy, hz int32
	var b3, b4, hA, hB, b5, b6, hC, hD, hE, hF, hG, E, W, b7, b8, j int32
	var b9, as, hH, hI, hJ, hK, hL, hM, hN, hO, hP, at, hQ, ca, X, hR int32
	var hS, hT, cb, Y, cc, cd, au, hU, hV, F, ce, cf, hW, hX, hY, cg int32
	var ch, ci, cj, ck, hZ, cl, cm, h0, h1, G, h2, h3, h4 int32
	var c, cn, h5, h6, h7, h8, Z, co, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, av, ij, ik, il, im, in, io, ip, iq, ir, aa, cp, is, it, cq int64
	var cr, iu, iv, aw, iw, ix, iy, iz, iA, cs, ct, iB, iC, k, cu, cv int64
	var iD, cw, iE, iF, iG, cx, cy, iH, iI, cz, iJ, iK, l, iL, iM, iN int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, cA, cB int64
	var i2, cC, i3, i4, i5, cD, cE, ax, ay, i6, i7, i8, i9, cF, ja, jb int64
	var jc, jd, je, az, jf, jg, jh, cG, ji, jj, jk, cH, jl, jm, jn, jo int64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, cI, jL, jM, jN, cJ, jO, jP, jQ, jR, jS int64
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, ab, cK int64
	var kn, ko, kp, kq, kr, ks, aA, kt, ku, kv, kw, kx, ky, kz, ac, cL int64
	var kA, kB, kC, kD, cM, cN, aB, kE, kF, kG, kH, kI, kJ, kK, ad, cO int64
	var kL, kM, kN, kO, cP, cQ, aC, kP, kQ, kR, kS, kT, cR, cS, aD, kU int64
	var kV, kW, kX, kY, kZ, k0, k1, k2, n, cT, cU, k3, cV, k4, k5, k6 int64
	var cW, cX, cY, k7, cZ, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li int64
	var lj, lk, ll, c0, c1, aE, lm, ln, o, c2, c3, c4, lo, lp, lq, lr int64
	var ls, lt, aF, lu, lv, lw, lx, ly, lz, c5, c6, lA, lB, lC, lD, lE int64
	var lF, lG, lH, c7, lI, c8, c9, lJ, lK, da, db, p, lL, lM, lN, lO int64
	var q, dc, dd, lP, lQ, lR, lS, lT, lU, lV, lW, lX, r, de, df, lY int64
	var dg, lZ, l6, l7, dh, di, l8, s, l9, ma, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, dj, dk, ms, dl, mt int64
	var mu, mv, mw, mx, dm, dn, aG, do, my, mz, mA, mB, dp, mC, mD, dq int64
	var dr, mE, mF, mG, mH, mI, mJ, aH, ds, dt, du, mK, mL, mM, mN, mO int64
	var mP, aI, mQ, mR, mS, mT, mU, aJ, mV, dv, dw, mW, dx, dy, ae, mX int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, t, dz, dA, m9, dB int64
	var na, nb, nc, dC, dD, dE, nd, dF, ne, nf, ng, nh, ni, nj, nk, nl int64
	var nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, dG, dH, af int64
	var nz, nA, nB, nC, u, dI, dJ, dK, dL, dM, nD, nE, nF, nG, nH, nI int64
	var nJ, nK, nL, dN, dO, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW int64
	var dP, dQ, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, dR, dS, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, dT, dU, oj, ok, ol, om int64
	var aK, on, dV, oo, op, oq, or, os, aL, ot, ou, ov, ow, ox, oy, oz int64
	var oA, dW, dX, oB, oC, oD, oE, oF, oG, aM, oH, oI, oJ, oK, oL, oM int64
	var oN, oO, dY, dZ, oP, oQ, oR, oS, d0, oT, oU, oV, oW, oX, oY, oZ int64
	var d1, d2, d3, o0, d4, o1, o2, o3, aN, H, o4, o5, v, o6, o7, o8 int64
	var o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, d5 int64
	var d6, po, d7, pp, pq, pr, aO, ps, pt, pu, d8, d9, ea, pv, pw, px int64
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN int64
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int64
	var p4, p5, p6, p7, p8, p9, eb, z, ec, ed, ee, ef, qa, qb int64
	var qc, eg, eh, qd, ei, ej, ek, el, em, en, qe, I, qf, qg, qh, qi float64
	var eo, ep, eq, er, qj, qk, es, ql, qm, qn, qo, J, qp, w, K, qq float64
	var qr, et, aP, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG float64
	var eH, eI, qs, eJ, eK, qt, qu, eL, eM, eN, eO, eP, qv, qw, qx, eQ float64
	var eR, qy, qz, L, qA, qB, eS, eT, qC, eU, eV, qD, qE, qF, qG, qH float64
	var eW, eX, eY, qI, qJ, qK, qL, qM, eZ, e0, qN, e1, e2, qO, qP, N float64
	var qQ, e3, e4, qR, O, qS, qT, x, P, qU, qV, e5, aQ, e6 float64
	e7 = m.G0
	b = e7 - 6144
	m.G0 = b
	if 33030144 <= uint32(b+4080) {
		goto W
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e8-(b+4080)) < 131073 {
		goto W
	}
	Fn8678(m, b+4080)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
W:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn10114(m, l1, 1)
	a = m.M
	e = d + ag
	qc = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = qc
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cn)
	if uint32(base.I32_wrap_i64(cn)) < 3 {
		goto aJ
	}
	Fn10056(m, ag)
	a = m.M
aJ:
	fa = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fa != 0 {
		goto aK
	}
	Fn9120(m, b+4064, 2)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(l5))) = h6
aK:
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h8
	Fn10157(m, b+6128, b+3008, 129480, 2703120)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Z
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = Z
	if 1 < uint64(Z+-1) {
		goto aL
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto X
	}
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = av
	ij = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ij
	if 1 < uint64(av+-1) {
		goto aM
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) != 1 {
		goto g
	}
Y:
	io = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ir
	Fn10157(m, b+6128, b+2912, 129496, 2703264)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = aa
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = aa
	if 1 < uint64(aa+-1) {
		goto aN
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		goto h
	}
c:
	kl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = km
	Fn10157(m, b+6128, b+2192, 129664, 2703840)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ab
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ab
	if 1 < uint64(ab+-1) {
		goto aO
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	ew = float64(0)
	if base.F64_gt(ev, ew)|base.F64_lt(ev, ew) != 1 {
		goto i
	}
Z:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aA
	kt = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kt
	if 1 < uint64(aA+-1) {
		goto aP
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ey = float64(0)
	if base.F64_gt(ex, ey)|base.F64_lt(ex, ey) != 1 {
		goto j
	}
aa:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kz
	Fn10157(m, b+6128, b+2128, 129680, 2703984)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ac
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ac
	if 1 < uint64(ac+-1) {
		goto aQ
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	eA = float64(0)
	if base.F64_gt(ez, eA)|base.F64_lt(ez, eA) != 1 {
		goto k
	}
ab:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aB
	kE = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kE
	if 1 < uint64(aB+-1) {
		goto aR
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) != 1 {
		goto l
	}
ac:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kK
	Fn10157(m, b+6128, b+2064, 129696, 2704128)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ad
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ad
	if 1 < uint64(ad+-1) {
		goto aS
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) != 1 {
		goto m
	}
ad:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aC
	kP = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kP
	if 1 < uint64(aC+-1) {
		goto aT
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) != 1 {
		goto n
	}
ae:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aD
	kU = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = kU
	if 1 < uint64(aD+-1) {
		goto aU
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto af
	}
ag:
	bp = 0
	bq = Fn10106(m, bp, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bq))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 72
	eJ = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = eJ
	eK = eJ
aV:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = k0
	Fn9551(m, b+6128, b+1968)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = k2
	qt = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	br = base.I32_trunc_sat_f64_u(qt)
	T = d + br
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if bs < 1 {
		eN = eK
		goto ah
	}
	C = 0
	al = d
	bt = bs
aW:
	if uint32(bt) <= uint32(C) {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(gf) <= uint32(C) {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n = *(*int64)(unsafe.Add(a, uint32(al+gg)))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n
p:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cU
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = k3
	if base.I32_wrap_i64(cU) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(br)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cV
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = k4
	Fn9424(m, b+6128, b+1952, C)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = k6
aY:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cX
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = d + am
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+208)))
	qu = *(*float64)(unsafe.Add(a, uint32(bu)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = cY
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = k7
	Fn9886(m, b+3520, b+1936, b+1920)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(cZ+-1) {
		goto aZ
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) == 1 {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(am)
	la = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if la&4294967167 != 67 {
		goto a0
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lc
a1:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if lh&4294967167 != 67 {
		goto a2
	}
	li = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lj
a3:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c1
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 4683650153976954880
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = 4683652353000210432
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aE
	Fn10143(m, b+3856, 5, b+3440)
	a = m.M
	c2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = o
	c3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = o
	c4 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lp
	Fn9118(m, b+3424, b+64, b+48, b+32, b+16)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b))) = lr
	Fn10015(m, b)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
X:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 37
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(aR)
	aS = d + aR
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+176)))
	qd = *(*float64)(unsafe.Add(a, uint32(aS)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = id
	Fn10157(m, b+3984, b+2976, 129480, 2703192)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ii
	Fn9878(m, b+4032, b+2960, b+2944)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto f
aL:
	if Z == 0 {
		goto f
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ia
	fc = Fn10003(m, b+2992)
	a = m.M
	if fc == 0 {
		goto f
	}
	goto X
g:
	Fn9120(m, b+4000, 2)
	a = m.M
	im = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = in
	goto Y
aM:
	if av == 0 {
		goto g
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = il
	ff = Fn10003(m, b+2928)
	a = m.M
	if ff != 0 {
		goto Y
	}
	goto g
ak:
	eb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eb
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = z
	ec = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ec
	ed = 4683636410081607680
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = z
	ef = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = z
	Fn9118(m, b+3632, b+2560, b+2544, b+2528, b+2512)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = qb
	Fn10015(m, b+2496)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10017(m, 42, 96824)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = b + 6128
	Fn9120(m, aT, 2)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cq
	iu = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iv
	Fn10157(m, aT, b+2880, 129496, 2703336)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = aw
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = iw
	if 1 < uint64(aw+-1) {
		goto a5
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) == 1 {
		goto al
	}
	goto c
aN:
	if aa == 0 {
		goto h
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = it
	fh = Fn10003(m, b+2896)
	a = m.M
	if fh != 0 {
		goto c
	}
	goto h
al:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iA
	Fn10157(m, b+6128, b+2848, 129496, 2703408)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cs
	Fn8902(m, b+3952, b+2832)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = iC
	qe = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	aU = base.I32_trunc_sat_f64_u(qe)
	Q = d + aU
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aV < 1 {
		goto c
	}
	aW = aV
	A = 0
	ah = d
a6:
	if uint32(aW) <= uint32(A) {
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(fm) <= uint32(A) {
		goto q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ah+fn)))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = k
r:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cv
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = iD
	if base.I32_wrap_i64(cv) != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(aU)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cw
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iE
	Fn9424(m, b+6128, b+2816, A)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = iG
a8:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cx
	iH = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iI
	Fn10157(m, b+6128, b+2800, 129496, 2703480)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = cz
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = iJ
	aX = base.I32_wrap_i64(cz)
	if aX != 72 {
		goto a9
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if iK != 1 {
		goto s
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto am
	}
	h = base.I32_trunc_sat_f64_u(I)
ba:
	if 2147483646 < uint32(h) {
		goto an
	}
	if base.F64_ne(I, base.F64_convert_i32_u(h)) != 0 {
		goto an
	}
	qf = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	aZ = base.I32_trunc_sat_f64_u(qf)
	ai = d + aZ
	fq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(fq) <= uint32(h) {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(fr) <= uint32(h) {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+fs+h<<3)))
	if l == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(l) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
u:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cB
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = i2
	if base.I32_wrap_i64(cB) != 0 {
		goto bc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(aZ)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cC
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = i3
	Fn9424(m, b+3888, b+2688, h)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
bc:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = i5
v:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cD
	Fn10157(m, b+6128, b+2672, 6328, 2703552)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ax
	Fn8719(m, b+6128, b+2656)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	qg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_eq(qg, float64(0)) != 0 {
		goto bd
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+3880))
	if fz != 72 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	qh = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	fA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(qh))))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(fA)
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 0
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cF
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if ja != cF {
		goto bg
	}
	qi = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	a0 = base.F64_gt(qi, float64(0))
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(a0)
bi:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if 1 < uint64(cH+-1) {
		goto bj
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) != 1 {
		goto w
	}
	goto ak
a5:
	if aw == 0 {
		goto c
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iy
	fj = Fn10003(m, b+2864)
	a = m.M
	if fj == 0 {
		goto c
	}
	goto al
q:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cu
	goto r
a7:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
t:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cA
	goto u
s:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iZ
	Fn9878(m, b+6128, b+2752, b+2736)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = i1
	goto v
a9:
	if aX&-129 != 67 {
		goto s
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if iP != 1 {
		goto s
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iT
	Fn9060(m, b+6128, b+2784, b+2768)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = iV
	goto v
am:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bk
	}
	aY = 0
bl:
	h = aY
	goto ba
bk:
	aY = -1
	goto bl
an:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iO
	Fn9878(m, b+3904, b+2720, b+2704)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto v
bb:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto u
bd:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = az
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = jf
	if 1 < uint64(az+-1) {
		goto bm
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		goto ao
	}
x:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = jk
	goto bi
be:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = i7
	Fn9872(m, b+6128, b+2624)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = i9
	goto bf
bg:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = je
	fC = Fn10149(m, b+2608, b+2592)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	a0 = base.B2i32(fC == 1)
	goto bh
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+3880))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.B2i32(2 < uint32(a1&-5)) & base.B2i32(a1&-129 != 67))
	cG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cG
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ji
	goto x
bm:
	if az == 0 {
		goto x
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jh
	fE = Fn10003(m, b+2640)
	a = m.M
	if fE == 0 {
		goto x
	}
	goto ao
w:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = js
	Fn8719(m, b+6128, b+2480)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	qj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_eq(qj, float64(0)) != 0 {
		goto bn
	}
	a2 = 0
	a3 = Fn10106(m, a2, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+a3))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(a3)
bo:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jy
	Fn10157(m, b+3840, b+2464, 128088, 2703624)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jC
	Fn10157(m, b+3808, b+2448, 129584, 2703696)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jG
	Fn10157(m, b+6128, b+2432, 129600, 2703768)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	qk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	a4 = 4
	Fn9120(m, b+3776, a4)
	a = m.M
	es = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	f = d + base.I32_trunc_sat_f64_u(es)
	ql = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ql
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(jI)
	qm = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = qm
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(jJ)
	qn = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = qn
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jH)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = qk
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if a5 != 0 {
		goto bp
	}
	fK = Fn10115(m, 129616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(fK)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cI
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jN
	Fn9394(m, b+6128, b+2416, 2104080, b+2400)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
bq:
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3992)))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	if fM != 1 {
		goto br
	}
	aj = base.I32_wrap_i64(cJ)
	if aj == 72 {
		goto bs
	}
	if aj == 81 {
		goto bt
	}
	if aj != 0 {
		goto bu
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if cH == 0 {
		goto w
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jm
	fF = Fn10003(m, b+2576)
	a = m.M
	if fF != 0 {
		goto ak
	}
	goto w
bn:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ju
	goto bo
bp:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a5)
	goto bq
b:
	bj = A + 1
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bj < bk {
		aW = bk
		A = bj
		ah = ah + 8
		goto a6
	}
	goto c
br:
	if cJ == 0 {
		goto a4
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ki
	Fn9292(m, b+6128, b+2384, b+2368, b+2352)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kk
	goto b
bu:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kc
	Fn9292(m, b+6128, b+2240, b+2224, b+2208)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto b
bt:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if jY == 1 {
		w = es
		goto bv
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+3784))
	if fP != 1 {
		goto bw
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j0
bx:
	qp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	w = qp
bv:
	K = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	S = base.I32_trunc_sat_f64_u(K)
by:
	if base.F64_ne(K, base.F64_convert_i32_u(S)) != 0 {
		goto b
	}
	qq = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	a8 = d + base.I32_trunc_sat_f64_u(qq)
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != -1 {
		bg = a9
		goto bz
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j4
	ak = b + 2320
	fR = 0
	fS = m.G0
	B = fS - 16
	m.G0 = B
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	qr = *(*float64)(unsafe.Add(a, uint32(ak)))
	bb = ba + base.I32_trunc_sat_f64_u(qr)
	fT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(fT-fU+ba)))
	if fV&2147483647 == 2147483646 {
		bf = fR
		goto bA
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(B))) = j6
	bc = Fn9061(m, B)
	a = m.M
	bd = 0
	if bd < bc {
		goto bB
	}
	be = bd
bC:
	bf = be
bA:
	m.G0 = B + 16
	bg = bf
bz:
	if uint32(bg) <= uint32(S) {
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bE:
	*(*uint8)(unsafe.Add(a, uint32(d+fW+S)+4)) = uint8(bi)
	goto b
bs:
	qo = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	J = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_gt(J, float64(-1)) == 0 {
		goto aq
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto aq
	}
	R = base.I32_trunc_sat_f64_u(J)
bF:
	if 2147483646 < uint32(R) {
		goto ar
	}
	if base.F64_ne(J, base.F64_convert_i32_u(R)) != 0 {
		goto ar
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jP
	Fn10112(m, base.I32_trunc_sat_f64_u(qo), R, b+2256)
	a = m.M
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jR
	goto b
aq:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bG
	}
	a6 = 0
bH:
	R = a6
	goto bF
bG:
	a6 = -1
	goto bH
ar:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jX
	Fn9292(m, b+3760, b+2304, b+2288, b+2272)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto b
bw:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = j2
	Fn9062(m, b+6128, b+2336)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto bx
ap:
	if base.F64_gt(K, float64(0)) != 0 {
		goto bI
	}
	a7 = 0
bJ:
	S = a7
	goto by
bI:
	a7 = -1
	goto bJ
bB:
	be = bc
	goto bC
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bh = 0
		goto bK
	}
	et = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), et)), w)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bL
	}
	eu = aP
bM:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eu))
bK:
	bi = bh
	goto bE
bL:
	eu = base.F64_add(aP, et)
	goto bM
i:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kq
	Fn10157(m, b+4016, b+2160, 129664, 2703912)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ks
	goto Z
aO:
	if ab == 0 {
		goto i
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ko
	f0 = Fn10003(m, b+2176)
	a = m.M
	if f0 != 0 {
		goto Z
	}
	goto i
j:
	bl = 0
	bm = Fn10106(m, bl, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bm))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(bm)
	goto aa
aP:
	if aA == 0 {
		goto j
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kv
	f2 = Fn10003(m, b+2144)
	a = m.M
	if f2 != 0 {
		goto aa
	}
	goto j
k:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kD
	Fn10157(m, b+6128, b+2096, 129680, 2704056)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cM
	goto ab
aQ:
	if ac == 0 {
		goto k
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kB
	f4 = Fn10003(m, b+2112)
	a = m.M
	if f4 != 0 {
		goto ab
	}
	goto k
l:
	bn = 0
	bo = Fn10106(m, bn, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bo))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(bo)
	goto ac
aR:
	if aB == 0 {
		goto l
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kG
	f6 = Fn10003(m, b+2080)
	a = m.M
	if f6 != 0 {
		goto ac
	}
	goto l
m:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kO
	Fn10157(m, b+6128, b+2032, 129696, 2704200)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cP
	goto ad
aS:
	if ad == 0 {
		goto m
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kM
	f8 = Fn10003(m, b+2048)
	a = m.M
	if f8 != 0 {
		goto ad
	}
	goto m
n:
	kS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kT
	Fn10157(m, b+6128, b+2000, 129664, 2704272)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cR
	goto ae
aT:
	if aC == 0 {
		goto n
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kR
	ga = Fn10003(m, b+2016)
	a = m.M
	if ga != 0 {
		goto ae
	}
	goto n
af:
	qs = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	eK = qs
	goto aV
aU:
	if aD == 0 {
		goto ag
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kW
	gc = Fn10003(m, b+1984)
	a = m.M
	if gc == 0 {
		goto ag
	}
	goto af
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = eN
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lt
	Fn10157(m, b+6128, b+1888, 129760, 2704344)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = aF
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lu
	if 1 < uint64(aF+-1) {
		goto bN
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) == 1 {
		goto as
	}
y:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lH
	Fn9891(m, b+6128, b+1792, b+1776)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c7
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lI
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c8
	c9 = c7 & 4294967295
	if c9 == 72 {
		goto bO
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lK
	Fn9115(m, b+6128, b+1760)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = da
	Fn10116(m, b+1744)
	a = m.M
bO:
	qw = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	bz = base.I32_trunc_sat_f64_u(qw)
	an = d + bz
	g = 0
bP:
	if c9 != 72 {
		goto bQ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if bA <= g {
		goto z
	}
	if uint32(bA) <= uint32(g) {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(gv) <= uint32(g) {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+gw+g<<3)))
	if p == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(p) {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = p
B:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d3
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = o0
	if base.I32_wrap_i64(d3) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(bz)
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d4
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o1
	Fn9424(m, b+6128, b+432, g)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = o3
bS:
	E = b + 3984
	W = g + 1
C:
	aN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aN
	H = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = H
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = H
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+3976))
	if b7 != 72 {
		goto bT
	}
	if H != 1 {
		goto D
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto at
	}
	j = base.I32_trunc_sat_f64_u(N)
bU:
	if 2147483646 < uint32(j) {
		goto au
	}
	if base.F64_ne(N, base.F64_convert_i32_u(j)) != 0 {
		goto au
	}
	qQ = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	b9 = base.I32_trunc_sat_f64_u(qQ)
	as = d + b9
	hH = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(hH) <= uint32(j) {
		goto E
	}
	hI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(hI) <= uint32(j) {
		goto E
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+hJ+j<<3)))
	if v == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(v) {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = v
F:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d6
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = po
	if base.I32_wrap_i64(d6) != 0 {
		goto bW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(b9)
	d7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d7
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = pp
	Fn9424(m, b+3856, b+320, j)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
bW:
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = pr
G:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aO
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ps
	if 1 < uint64(aO+-1) {
		goto bX
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) != 1 {
		goto H
	}
av:
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3992)))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	if hP != 1 {
		goto bY
	}
	at = base.I32_wrap_i64(ea)
	if at == 72 {
		goto bZ
	}
	if at == 81 {
		goto b0
	}
	if at != 0 {
		goto b1
	}
	Fn10017(m, 42, 96824)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 37
	eN = base.F64_convert_i32_u(am)
	goto ah
o:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cT
	goto p
aX:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
ai:
	bv = C + 1
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if bw <= bv {
		goto b2
	}
	C = bv
	al = al + 8
	bt = bw
	goto aW
aZ:
	if cZ == 0 {
		goto aj
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k9
	gj = Fn10003(m, b+1904)
	a = m.M
	if gj == 0 {
		goto aj
	}
	goto ai
a0:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = le
	Fn9072(m, b+6128, b+96)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto a1
a2:
	lk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ll
	Fn9072(m, b+6128, b+80)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto a3
as:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(bx)
	by = d + bx
	lx = int64(*(*uint8)(unsafe.Add(a, uint32(by)+224)))
	qv = *(*float64)(unsafe.Add(a, uint32(by)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lz
	Fn10157(m, b+6128, b+1856, 129760, 2704416)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c6
	lA = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c5
	lC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lD
	Fn9873(m, b+6128, b+1840, b+1824, b+1808)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto y
bN:
	if aF == 0 {
		goto y
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lw
	gq = Fn10003(m, b+1872)
	a = m.M
	if gq == 0 {
		goto y
	}
	goto as
b3:
	Fn10017(m, 42, 96824)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d2
	goto B
z:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if lR != 0 {
		goto b4
	}
	qy = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	if base.I32_trunc_sat_f64_u(qy) == 0 {
		goto b5
	}
b4:
	Fn10117(m)
	a = m.M
	lS = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lT
	Fn9116(m, b+6128, b+1696)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
b5:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lV
	Fn9551(m, b+6128, b+1680)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = lX
	qz = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	bD = base.I32_trunc_sat_f64_u(qz)
	U = d + bD
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if bE < 1 {
		goto b6
	}
	bF = bE
	y = 0
b7:
	if uint32(bF) <= uint32(y) {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(gE) <= uint32(y) {
		goto I
	}
	gF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+gF+y<<3)))
	if r == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(r) {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
J:
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = df
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lY
	if base.I32_wrap_i64(df) != 0 {
		goto b9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(bD)
	dg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dg
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lZ
	Fn9424(m, b+6128, b+1664, y)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = l7
b9:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dh
	bG = *(*int32)(unsafe.Add(a, uint32(b)+3976))
	if bG != 72 {
		goto ca
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if l8 != 1 {
		goto K
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	i = base.I32_trunc_sat_f64_u(L)
cb:
	if 2147483646 < uint32(i) {
		goto ax
	}
	if base.F64_ne(L, base.F64_convert_i32_u(i)) != 0 {
		goto ax
	}
	qA = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	bI = base.I32_trunc_sat_f64_u(qA)
	ap = d + bI
	gH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(gH) <= uint32(i) {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(gI) <= uint32(i) {
		goto L
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+gJ+i<<3)))
	if s == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(s) {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
M:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = dk
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ms
	if base.I32_wrap_i64(dk) != 0 {
		goto cd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(bI)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dl
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mt
	Fn9424(m, b+6128, b+1552, i)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = mv
cd:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mx
N:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dm
	Fn10157(m, b+6128, b+1536, 6328, 2704488)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aG
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = do
	if base.I32_wrap_i64(aG) != 0 {
		goto ce
	}
	qB = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.I32_trunc_sat_f64_u(qB) == 0 {
		goto O
	}
ce:
	my = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mB
	Fn9889(m, b+3280, b+1520, b+1504)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(dp+-1) {
		goto cf
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	eT = float64(0)
	if base.F64_gt(eS, eT)|base.F64_lt(eS, eT) != 1 {
		goto P
	}
O:
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mJ
	Fn10157(m, b+6128, b+1440, 6328, 2704632)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aH
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ds
	if base.I32_wrap_i64(aH) != 0 {
		goto ay
	}
	qC = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.I32_trunc_sat_f64_u(qC) != 0 {
		goto ay
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if gU == 0 {
		goto cg
	}
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dt
	du = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = du
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = du
	Fn9166(m, b+6128, b+1264, 6328, b+1248, 2704704, 1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mN
d:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = m6
	Fn9551(m, b+6128, b+1232)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = m8
	qF = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	bL = base.I32_trunc_sat_f64_u(qF)
	V = d + bL
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1 <= bM {
		goto ch
	}
	qG = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	eY = qG
ci:
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = eY
	bR = y + 1
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if bR < bS {
		bF = bS
		y = bR
		goto b7
	}
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(bT)
	bU = d + bT
	nF = int64(*(*uint8)(unsafe.Add(a, uint32(bU)+256)))
	qI = *(*float64)(unsafe.Add(a, uint32(bU)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = nH
	hi = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if hi == 0 {
		goto cj
	}
	nI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nL
	Fn9166(m, b+6128, b+1152, 129664, b+1136, 2705064, 1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dO
	nM = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	nP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nO
	Fn9873(m, b+6128, b+1120, b+1104, b+1088)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(bV)
	bW = d + bV
	nQ = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+272)))
	qJ = *(*float64)(unsafe.Add(a, uint32(bW)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nW
	Fn9166(m, b+6128, b+1072, 129696, b+1056, 2705136, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dQ
	nX = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nZ
	Fn9873(m, b+6128, b+1040, b+1024, b+1008)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(bX)
	bY = d + bX
	n1 = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+288)))
	qK = *(*float64)(unsafe.Add(a, uint32(bY)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = n7
	Fn9166(m, b+6128, b+992, 129496, b+976, 2705208, 1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dS
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ob = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ob
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = oa
	Fn9873(m, b+6128, b+960, b+944, b+928)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(bZ)
	b0 = d + bZ
	oc = int64(*(*uint8)(unsafe.Add(a, uint32(b0)+304)))
	qL = *(*float64)(unsafe.Add(a, uint32(b0)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oi
	Fn9166(m, b+6128, b+912, 129680, b+896, 2705280, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dU
	oj = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	om = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = om
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ol
	Fn9873(m, b+6128, b+880, b+864, b+848)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = aK
	on = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = on
	if aK == 0 {
		goto az
	}
	if aK != 7 {
		goto ck
	}
	qM = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.I32_trunc_sat_f64_u(qM) == 0 {
		goto az
	}
ck:
	hr = *(*int32)(unsafe.Add(a, _consts[5]))
	hs = Fn10113(m, hr+409, ag)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(hs)
	dV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dV
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oq
	Fn9892(m, b+6128, b+832, b+816)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = os
	Fn10157(m, b+6128, b+800, 129600, 2705424)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = aL
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ot
	if 1 < uint64(aL+-1) {
		goto cl
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) == 1 {
		goto aA
	}
Q:
	oF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oG
	Fn10157(m, b+6128, b+704, 129808, 2705568)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = aM
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = oH
	if 1 < uint64(aM+-1) {
		goto cm
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) == 1 {
		goto aB
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(b5)
	b6 = d + b5
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(b6)+176)))
	qP = *(*float64)(unsafe.Add(a, uint32(b6)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d0
	oT = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = oX
	Fn9873(m, b+6128, b+608, b+592, b+576)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hD == 0 {
		goto cn
	}
	oY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oZ
co:
	m.G0 = b + 6144
	return
bQ:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lM
	Fn9207(m, b+6128, b+1728)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lO
	qx = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ao = d + base.I32_trunc_sat_f64_u(qx)
	gy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(gy) < 3 {
		goto S
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(gz) <= 2 {
		goto S
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+gA)+16))
	if q == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(q) {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = q
T:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(dd+-1) {
		goto cq
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) != 1 {
		E = b + 3760
		W = g
		goto C
	}
	goto z
bR:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto B
S:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dc
	goto T
cp:
	if q&4398046511104 != 0 {
		bB = b + 3344
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto T
cq:
	bC = b + 3760
	if dd == 0 {
		E = bC
		W = g
		goto C
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lQ
	gB = Fn10003(m, b+1712)
	a = m.M
	if gB == 0 {
		E = bC
		W = g
		goto C
	}
	goto z
I:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = de
	goto J
b8:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto J
L:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dj
	goto M
K:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mp
	Fn9878(m, b+6128, b+1616, b+1600)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mr
	goto N
ca:
	if bG&-129 != 67 {
		goto K
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if mf != 1 {
		goto K
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mj
	Fn9060(m, b+6128, b+1648, b+1632)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ml
	goto N
aw:
	if base.F64_gt(L, float64(0)) != 0 {
		goto cr
	}
	bH = 0
cs:
	i = bH
	goto cb
cr:
	bH = -1
	goto cs
ax:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mc
	Fn9878(m, b+6128, b+1584, b+1568)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = me
	goto N
cc:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto M
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 37
	eY = base.F64_convert_i32_u(ar)
	goto ci
cu:
	Fn10017(m, 42, 96824)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if gR == 0 {
		goto cu
	}
	dq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dq
	dr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dr
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dr
	Fn9166(m, b+6128, b+1472, 128088, b+1456, 2704560, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mH
	goto O
cf:
	if dp == 0 {
		goto P
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mD
	gQ = Fn10003(m, b+1488)
	a = m.M
	if gQ != 0 {
		goto O
	}
	goto P
cg:
	Fn10017(m, 42, 96824)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn10017(m, 42, 96824)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = mP
	Fn10157(m, b+6128, b+1424, 129600, 2704776)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aI
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mQ
	if 1 < uint64(aI+-1) {
		goto cw
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) == 1 {
		goto d
	}
aC:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mU
	Fn10157(m, b+6128, b+1392, 6328, 2704848)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = aJ
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mV
	if aJ == 0 {
		goto d
	}
	if aJ != 7 {
		goto cx
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.I32_trunc_sat_f64_u(qD) == 0 {
		goto d
	}
cx:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(bJ)
	bK = d + bJ
	mW = int64(*(*uint8)(unsafe.Add(a, uint32(bK)+64)))
	qE = *(*float64)(unsafe.Add(a, uint32(bK)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dv
	Fn10157(m, b+6128, b+1376, 6328, 2704920)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dx
	Fn2639(m, b+3808, b+1360)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ae
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = m0
	Fn9870(m, b+3792, b+1344, b+1328, b+1312)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+3896))
	if g2 == 0 {
		goto cv
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = m4
	Fn9166(m, b+6128, b+1296, 129600, b+1280, 2704992, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto d
cw:
	if aI == 0 {
		goto aC
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mS
	gX = Fn10003(m, b+1408)
	a = m.M
	if gX != 0 {
		goto d
	}
	goto aC
ch:
	D = 0
	aq = d
	bN = bM
cy:
	if uint32(bN) <= uint32(D) {
		goto U
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(g5) <= uint32(D) {
		goto U
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aq+g6)))
	if t == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(t) {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
V:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dA
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = m9
	if base.I32_wrap_i64(dA) != 0 {
		goto cA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(bL)
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dB
	na = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = na
	Fn9424(m, b+6128, b+1216, D)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = nc
cA:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = dD
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = d + ar
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(bO)+240)))
	qH = *(*float64)(unsafe.Add(a, uint32(bO)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dE
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nd
	Fn9886(m, b+3200, b+1200, b+1184)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(dF+-1) {
		goto cB
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto aD
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(ar)
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if ng&4294967167 != 67 {
		goto cC
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ni
cD:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if nn&4294967167 != 67 {
		goto cE
	}
	no = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = np
cF:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if nu&4294967167 != 67 {
		goto cG
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nw
cH:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = dH
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4683655101779279872
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4683652353000210432
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = af
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = u
	Fn10143(m, b+6128, 7, b+3088)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dJ
	dK = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dK
	dL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = u
	dM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	Fn9118(m, b+3072, b+512, b+496, b+480, b+464)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nE
	Fn10015(m, b+448)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dz
	goto V
cz:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto V
aD:
	bP = D + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if bQ <= bP {
		goto ct
	}
	D = bP
	aq = aq + 8
	bN = bQ
	goto cy
cB:
	if dF == 0 {
		goto aE
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nf
	g9 = Fn10003(m, b+1168)
	a = m.M
	if g9 == 0 {
		goto aE
	}
	goto aD
cC:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nk
	Fn9072(m, b+6128, b+560)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto cD
cE:
	nq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nr
	Fn9072(m, b+6128, b+544)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto cF
cG:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ny
	Fn9072(m, b+6128, b+528)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto cH
az:
	Fn10017(m, 42, 97192)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn10017(m, 42, 96824)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(b1)
	b2 = d + b1
	ow = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+336)))
	qN = *(*float64)(unsafe.Add(a, uint32(b2)+328))
	ox = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = oy
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ow
	oz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = oA
	Fn10157(m, b+6128, b+768, 129600, 2705496)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = dX
	oB = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	oE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = oD
	Fn9873(m, b+6128, b+752, b+736, b+720)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto Q
cl:
	if aL == 0 {
		goto Q
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ov
	hv = Fn10003(m, b+784)
	a = m.M
	if hv == 0 {
		goto Q
	}
	goto aA
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(b3)
	b4 = d + b3
	oK = int64(*(*uint8)(unsafe.Add(a, uint32(b4)+352)))
	qO = *(*float64)(unsafe.Add(a, uint32(b4)+344))
	oL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = oM
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oK
	oN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = oO
	Fn10157(m, b+6128, b+672, 129808, 2705640)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = dZ
	oP = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	oS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = oR
	Fn9873(m, b+6128, b+656, b+640, b+624)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto R
cm:
	if aM == 0 {
		goto R
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = oJ
	hz = Fn10003(m, b+688)
	a = m.M
	if hz == 0 {
		goto R
	}
	goto aB
cn:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
	goto co
E:
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d5
	goto F
D:
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pl
	Fn9878(m, b+6128, b+384, b+368)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = pn
	goto G
bT:
	if b7&-129 != 67 {
		goto D
	}
	if H != 1 {
		goto D
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pf
	Fn9060(m, b+6128, b+416, b+400)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ph
	goto G
at:
	if base.F64_gt(N, float64(0)) != 0 {
		goto cI
	}
	b8 = 0
cJ:
	j = b8
	goto bU
cI:
	b8 = -1
	goto cJ
au:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o9
	Fn9878(m, b+6128, b+352, b+336)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = pb
	goto G
bV:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto F
H:
	Fn9120(m, b+6128, 2)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d8
	goto av
bX:
	if aO == 0 {
		goto H
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pu
	hO = Fn10003(m, b+304)
	a = m.M
	if hO != 0 {
		goto av
	}
	goto H
e:
	p8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = p9
	g = W
	goto bP
bY:
	if ea == 0 {
		goto b3
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p5
	Fn9292(m, b+6128, b+288, b+272, b+256)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = p7
	G = b + 3760
	goto e
b1:
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pZ
	Fn9292(m, b+3824, b+144, b+128, b+112)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	G = b + 3824
	goto e
b0:
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if pJ != 1 {
		goto cK
	}
	qS = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	x = qS
cL:
	P = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto aF
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto aF
	}
	Y = base.I32_trunc_sat_f64_u(P)
cM:
	if base.F64_ne(P, base.F64_convert_i32_u(Y)) != 0 {
		goto aG
	}
	qU = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	cc = d + base.I32_trunc_sat_f64_u(qU)
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd != -1 {
		ck = cd
		goto cN
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pP
	au = b + 224
	hU = 0
	hV = m.G0
	F = hV - 16
	m.G0 = F
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	qV = *(*float64)(unsafe.Add(a, uint32(au)))
	cf = ce + base.I32_trunc_sat_f64_u(qV)
	hW = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(hW-hX+ce)))
	if hY&2147483647 == 2147483646 {
		cj = hU
		goto cO
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(F))) = pR
	cg = Fn9061(m, F)
	a = m.M
	ch = 0
	if ch < cg {
		goto cP
	}
	ci = ch
cQ:
	cj = ci
cO:
	m.G0 = F + 16
	ck = cj
cN:
	if uint32(ck) <= uint32(Y) {
		goto aG
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto cR
	}
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
cS:
	*(*uint8)(unsafe.Add(a, uint32(d+hZ+Y)+4)) = uint8(cm)
aG:
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = pT
	G = b + 3824
	goto e
bZ:
	qR = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	O = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	X = base.I32_trunc_sat_f64_u(O)
cT:
	if 2147483646 < uint32(X) {
		goto aI
	}
	if base.F64_ne(O, base.F64_convert_i32_u(X)) != 0 {
		goto aI
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pw
	Fn10112(m, base.I32_trunc_sat_f64_u(qR), X, b+160)
	a = m.M
	px = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = py
cU:
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = pI
	G = b + 3824
	goto e
aH:
	if base.F64_gt(O, float64(0)) != 0 {
		goto cV
	}
	ca = 0
cW:
	X = ca
	goto cT
cV:
	ca = -1
	goto cW
aI:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = pE
	Fn9292(m, b+6128, b+208, b+192, b+176)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = pG
	goto cU
cK:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	if hS != 1 {
		goto cX
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pL
cY:
	qT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	x = qT
	goto cL
cX:
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pN
	Fn9062(m, b+6128, b+240)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto cY
aF:
	if base.F64_gt(P, float64(0)) != 0 {
		goto cZ
	}
	cb = 0
c0:
	Y = cb
	goto cM
cZ:
	cb = -1
	goto c0
cP:
	ci = cg
	goto cQ
cR:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cl = 0
		goto c1
	}
	e5 = float64(4.294967296e+09)
	aQ = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), e5)), x)
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto c2
	}
	e6 = aQ
c3:
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e6))
c1:
	cm = cl
	goto cS
c2:
	e6 = base.F64_add(aQ, e5)
	goto c3
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fk, b, fl, fm, c, t, q, fn, fo, fp, bl, u, fq, v, ao, fr int32
	var bm, bn, bo, fs, w, h, ft, bp, fu, fv, fw, bq, x, fx, y, ap int32
	var fy, br, bs, bt, fz, fA, bu, z, fB, A, aq, fC, bv, bw, bx, fD int32
	var by, n, bz, fE, fF, fG, fH, fI, fJ, ar, r, fK, fL, fM, bA, fN int32
	var fO, fP, fQ, fR, bB, B, fS, C, as, fT, bC, bD, bE, fU, fV, bF int32
	var bG, fW, fX, fY, fZ, f0, bH, D, f1, E, at, f2, bI, bJ, bK, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bL, F, ge, G, au, gf int32
	var bM, bN, bO, gg, gh, gi, gj, bP, H, gk, I, av, gl, bQ, bR, bS int32
	var gm, gn, gp, bT, J, gq, K, aw, gr, bU, bV, bW, gs, gt, gu, L int32
	var gv, bX, gw, gx, gy, gz, gA, bY, N, gB, O, ax, gC, bZ, b0, b1 int32
	var gD, gE, b2, P, gF, Q, ay, gG, b3, b4, b5, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var b6, R, g2, S, az, g3, b7, b8, b9, g4, g5, g6, T, g7, ca, g8 int32
	var g9, ha, hb, hc, cb, U, hd, V, aA, he, cc, cd, ce, hf, hg, cf int32
	var W, hh, X, aB, hi, cg, ch, ci, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, cj, aC, e, ck, hy, hz, cl, hA, aD int32
	var hB, hC, hD, cm, cn, hE, hF, hG, hH, hI, co, Y, hJ, Z, aE, hK int32
	var cp, cq, cr, hL, hM, cs, aa, hN, ab, aF, hO, ct, cu, cv, hP, hQ int32
	var hR, hS, s, ac, cw, ad, hT, ae, aG, hU, cx, cy, cz, hV, hW, hX int32
	var hY, hZ, cA, o, cB, h0, h1, h2, h3, h4, h5, h6, h7, h8, cC, aH int32
	var f, cD, h9, ia, cE, ib, aI, ic, id, ie, cF, ig, ih, ii, ij, ik int32
	var cG, af, il, ag, aJ, im, cH, cI, cJ, in, io, cK, ah, ip, ai, aK int32
	var iq, cL, cM, cN, ir, is, it, iu, cO, cP, aj, iv, ak, aL, iw, cQ int32
	var cR, cS, ix, iy, iz, iA, iB, cT, p, cU, iC, iD, iE, cV, al, iF int32
	var am, aM, iG, cW, cX, cY, iH, iI, cZ, c0, iJ, an, iK, c1, iL, iM int32
	var iN, iO int32
	var d, c2, aN, iP, iQ, aO, iR, iS, iT, c3, c4, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, c5, c6, c7, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, aP, aQ, c8, c9, jh, ji, jj, jk, jl, jm, jn int64
	var jo, da, db, jp, jq, jr, dc, js, jt, ju, jv, jw, jx, jy, jz, jA int64
	var dd, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, de, jN, jO int64
	var df, dg, dh, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int64
	var j2, j3, j4, di, j5, j6, dj, dk, dl, j7, j8, j9, ka, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, km, dm, kn, ko, dn, do, kp, kq int64
	var dp, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, aR int64
	var aS, dq, dr, kF, kG, kH, kI, kJ, kK, aT, aU, ds, dt, kL, kM, kN int64
	var kO, kP, kQ, aV, aW, du, dv, kR, kS, kT, kU, kV, kW, kX, kY, aX int64
	var aY, kZ, k0, dw, dx, k1, k2, k3, k4, aZ, a0, dy, dz, k5, k6, k7 int64
	var k8, k9, la, lb, lc, a1, a2, ld, le, dA, dB, lf, lg, dC, dD, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, dE, dF, lv int64
	var lw, dG, dH, dI, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, a3, a4, dJ, dK, lU int64
	var lV, lW, lX, lY, lZ, l5, l6, a5, a6, l7, l8, dL, dM, l9, ma, dN int64
	var dO, mb, mc, md, me, dP, mf, mg, mh, mi, mj, mk, ml, mm, mn, dQ int64
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, dR, mx, my, mz, mA, mB, mC int64
	var mD, mE, mF, dS, mG, mH, mI, mJ, mK, mL, mM, dT, mN, mO, dU, mP int64
	var mQ, dV, mR, mS, dW, mT, mU, dX, mV, mW, dY, mX, mY, mZ, m0, m1 int64
	var m2, m3, m4, m5, m6, m7, m8, m9, na, dZ, d0, nb, nc, d1, d2, d3 int64
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, a7, a8, d4, d5, nA, nB, nC, nD, nE int64
	var nF, nG, nH, a9, ba, nI, nJ, d6, d7, nK, nL, d8, nM, nN, d9, nO int64
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, bb, ea, eb, ec, nY, nZ, n0 int64
	var n1, i, n2, n3, j, ed, ee, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, bc, bd int64
	var ef, eg, or, os, ot, ou, ov, ow, ox, oy, be, bf, oz, oA, eh, ei int64
	var oB, oC, ej, ek, oD, el, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int64
	var oO, em, en, oP, oQ, oR, oS, oT, oU, oV, oW, eo, ep, oX, eq, oY int64
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, er, o9, pa, es, pb, pc int64
	var pd, pe, pf, pg, ph, pi, pj, pk, bg, et, eu, ev, pl, pm, ew, ex int64
	var k, pn, po, pp, l, ey, ez, pq, pr, ps, pt, pu, pv, pw, px, py int64
	var pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, bh, bi int64
	var eA, eB, pN, pO, pP, pQ, pR, pS, pT, pU, bj, bk, pV, pW, eC, eD int64
	var pX, pY, eE, eF, pZ, eG, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, eH, eI, qb, qc, eJ, eK, eL, eM, qd, qe, eN, eO, qf, qg, qh int64
	var eP, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw int64
	var qx, qy, eQ, eR, eS, qz, eT, eU, eV, qA, qB, qC, qD, qE, qF, qG int64
	var qH, qI, qJ, qK, qL, qM int64
	var qN, qO, g, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1 float64
	var q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh float64
	var ri, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, rj, rk, rl float64
	var rm, rn, ro, rp, e8, e9, fa, fb, rq, rr, rs, rt, fc, fd, ru, rv float64
	var rw, rx, ry, rz, rA, rB, rC, fe, ff, fg, fh, rD, rE, rF, rG, rH float64
	var fi, fj, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU float64
	fk = m.G0
	b = fk - 6256
	m.G0 = b
	if 33030144 <= uint32(b+4208) {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fl-(b+4208)) < 131073 {
		goto A
	}
	Fn8678(m, b+4208)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
A:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn10114(m, l1, 2)
	a = m.M
	q = c + t
	qN = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = qN
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(q)+32)) = uint8(c2)
	if uint32(base.I32_wrap_i64(c2)) < 3 {
		goto ad
	}
	Fn10056(m, t)
	a = m.M
ad:
	qO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = qO
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto ae
	}
	Fn10056(m, t)
	a = m.M
ae:
	iP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iQ
	Fn10157(m, b+3872, b+3312, 368, 3240096)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aO
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iR
	g = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	iS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iT
	Fn10157(m, b+3872, b+3296, 128032, 3240168)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c3
	Fn10157(m, b+4160, b+3280, 128016, 3240240)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iX
	bl = 0
	qP = *(*float64)(unsafe.Add(a, uint32(l2)))
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iY == 7 {
		goto af
	}
	u = bl
ag:
	if u == 0 {
		v = bl
		goto ah
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = fq
ah:
	if v == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[20])))
	if int32(uint32(ao)>>16) != v {
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bm = c + fr
	bn = ao & 65535
	bo = bn << 3
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = iZ
	qQ = *(*float64)(unsafe.Add(a, uint32(bm+bo+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = qQ
ai:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c5
	Fn9120(m, b+4112, 2)
	a = m.M
	qR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	w = c + base.I32_trunc_sat_f64_u(qR)
	h = base.I32_wrap_i64(aO)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = g
	ft = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ft)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if bp != 0 {
		goto aj
	}
	fu = Fn10115(m, 282616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(fu)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c7
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = i4
	Fn9394(m, b+3872, b+3248, 2218128, b+3232)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
ak:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ja
	Fn9870(m, b+4144, b+3216, b+3200, b+3184)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jc
	bq = 0
	qS = *(*float64)(unsafe.Add(a, uint32(l2)))
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jd == 7 {
		goto al
	}
	x = bq
am:
	if x == 0 {
		y = bq
		goto an
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fx
an:
	if y == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[22])))
	if int32(uint32(ap)>>16) != y {
		goto C
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	br = c + fy
	bs = ap & 65535
	bt = bs << 3
	je = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = je
	qT = *(*float64)(unsafe.Add(a, uint32(br+bt+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = qT
ao:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aP
	c8 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c8
	c9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aP
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c8
	Fn9870(m, b+3872, b+3152, b+3136, b+3120)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jk
	bu = 0
	qU = *(*float64)(unsafe.Add(a, uint32(l2)))
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jl == 7 {
		goto ap
	}
	z = bu
aq:
	if z == 0 {
		A = bu
		goto ar
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fB
ar:
	if A == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[23])))
	if int32(uint32(aq)>>16) != A {
		goto D
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bv = c + fC
	bw = aq & 65535
	bx = bw << 3
	jm = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jm
	qV = *(*float64)(unsafe.Add(a, uint32(bv+bx+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = qV
as:
	da = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = da
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jq
	by = 2
	Fn9120(m, b+4080, by)
	a = m.M
	qW = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	n = c + base.I32_trunc_sat_f64_u(qW)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = g
	qX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = qX
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(jr)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if bz != 0 {
		goto at
	}
	fE = Fn10115(m, 282640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(fE)
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dc
	js = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ju
	Fn9394(m, b+3872, b+3088, 2218200, b+3072)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
au:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jA
	Fn9870(m, b+4096, b+3056, b+3040, b+3024)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if dd == 0 {
		goto E
	}
	if dd != 7 {
		goto av
	}
	qY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if base.I32_trunc_sat_f64_u(qY) == 0 {
		goto E
	}
av:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jC
	Fn10157(m, b+4048, b+3008, 162888, 3240528)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jG
	Fn10157(m, b+4032, b+2992, 162944, 3240600)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if aN&4294967295 == 0 {
		goto aw
	}
	jH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jK
	Fn9166(m, b+3872, b+2976, 162944, b+2960, 3240672, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jM
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if ar|128 != 195 {
		goto d
	}
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	r = c + base.I32_trunc_sat_f64_u(qZ)
	fK = *(*int32)(unsafe.Add(a, uint32(r)))
	switch fK + -6 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
d:
	dN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dN
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dO
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dN
	Fn9166(m, b+4192, b+1808, 162928, b+1792, 3242256, 1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = me
	Fn10157(m, b+3872, b+1776, 282144, 3242328)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dP
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mf
	if base.I32_wrap_i64(dP) != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	rf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rf))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(gL)
aA:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mn
	Fn10157(m, b+3872, b+1744, 282168, 3242400)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dQ
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mo
	if base.I32_wrap_i64(dQ) != 72 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	rg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rg))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(gO)
aC:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mw
	Fn10157(m, b+3872, b+1712, 282192, 3242472)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dR
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mx
	if base.I32_wrap_i64(dR) != 72 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	rh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rh))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(gR)
aE:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mF
	Fn10157(m, b+3872, b+1680, 282216, 3242544)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dS
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mG
	if base.I32_wrap_i64(dS) != 72 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	ri = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gU = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ri))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(gU)
aG:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = mM
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(dT+-1) {
		goto aH
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) != 1 {
		goto g
	}
b:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(dX+-1) {
		goto aI
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) != 1 {
		goto h
	}
i:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(d8+-1) {
		goto aJ
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) != 1 {
		goto j
	}
e:
	er = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(er+-1) {
		goto aK
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ff = float64(0)
	if base.F64_gt(fe, ff)|base.F64_lt(fe, ff) != 1 {
		goto k
	}
f:
	qt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qu
	cV = 0
	rR = *(*float64)(unsafe.Add(a, uint32(l2)))
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qv == 7 {
		goto aL
	}
	al = cV
aM:
	if al == 0 {
		am = cV
		goto aN
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(c+al)+6)))
	am = iF
aN:
	if am == 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+am<<2&28)+uint32(_consts[25])))
	if int32(uint32(aM)>>16) != am {
		goto F
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c+al)+12))
	cW = c + iG
	cX = aM & 65535
	cY = cX << 3
	qw = int64(*(*uint8)(unsafe.Add(a, uint32(cW+cX+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = qw
	rS = *(*float64)(unsafe.Add(a, uint32(cW+cY+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rS
aO:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+iI)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(cZ)
	c0 = c + cZ
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(c0)+944)))
	rT = *(*float64)(unsafe.Add(a, uint32(c0)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eS
	qz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qz
	Fn10157(m, b+3872, b+448, 275008, 3244776)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eT
	Fn9120(m, b+3984, 2)
	a = m.M
	rU = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	an = c + base.I32_trunc_sat_f64_u(rU)
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(an)+24)) = g
	iK = 1
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(iK)
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if c1 != 0 {
		goto aP
	}
	iL = Fn10115(m, 282784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(iL)
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eV
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qC
	Fn9394(m, b+3872, b+432, 2218560, b+416)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
aQ:
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qM
	Fn9933(m, b+3872, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
l:
	Fn3574(m, l0, t)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
c:
	m.G0 = b + 6256
	return
a:
	return
af:
	u = base.I32_trunc_sat_f64_u(qP)
	goto ag
B:
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i1
	Fn9162(m, b+3872, b+3264, 282512, 3240312)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bp)
	goto ak
al:
	x = base.I32_trunc_sat_f64_u(qS)
	goto am
C:
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jg
	Fn9162(m, b+3872, b+3168, 268080, 3240384)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto ao
ap:
	z = base.I32_trunc_sat_f64_u(qU)
	goto aq
D:
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jo
	Fn9162(m, b+3872, b+3104, 282120, 3240456)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bz)
	goto au
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96968)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dC
	dD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dD
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dD
	Fn9166(m, b+3872, b+2912, 162928, b+2896, 3241464, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lm
	bT = 0
	q8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ln == 7 {
		goto aX
	}
	J = bT
aY:
	if J == 0 {
		K = bT
		goto aZ
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = gq
aZ:
	if K == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[27])))
	if int32(uint32(aw)>>16) != K {
		goto G
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bU = c + gr
	bV = aw & 65535
	bW = bV << 3
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lo
	q9 = *(*float64)(unsafe.Add(a, uint32(bU+bW+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = q9
a0:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = lu
	Fn10157(m, b+3872, b+2864, 282192, 3241608)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = dE
	lv = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lw
	Fn10157(m, b+3872, b+2848, 282216, 3241680)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dG
	Fn9120(m, b+4000, 2)
	a = m.M
	ra = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	L = c + base.I32_trunc_sat_f64_u(ra)
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = g
	gv = 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(gv)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if bX != 0 {
		goto a1
	}
	gw = Fn10115(m, 282672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(gw)
	dI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dI
	lx = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lz
	Fn9394(m, b+3872, b+2832, 2218272, b+2816)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
a2:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = lC
	lI = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lJ
	Fn9933(m, b+3984, b+2800, b+2784, b+2768, b+2752, b+2736)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if gz == 0 {
		goto aT
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lN
	Fn9166(m, b+3872, b+2720, 162888, b+2704, 3241752, 1)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = lP
	bY = 0
	rb = *(*float64)(unsafe.Add(a, uint32(l2)))
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lQ == 7 {
		goto a3
	}
	N = bY
a4:
	if N == 0 {
		O = bY
		goto a5
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = gB
a5:
	if O == 0 {
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[29])))
	if int32(uint32(ax)>>16) != O {
		goto H
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bZ = c + gC
	b0 = ax & 65535
	b1 = b0 << 3
	lR = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lR
	rc = *(*float64)(unsafe.Add(a, uint32(bZ+b1+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rc
a6:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a3
	dJ = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dJ
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a3
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dJ
	Fn9870(m, b+3872, b+2672, b+2656, b+2640)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = lX
	b2 = 0
	rd = *(*float64)(unsafe.Add(a, uint32(l2)))
	lY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lY == 7 {
		goto a7
	}
	P = b2
a8:
	if P == 0 {
		Q = b2
		goto a9
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = gF
a9:
	if Q == 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[30])))
	if int32(uint32(ay)>>16) != Q {
		goto I
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	b3 = c + gG
	b4 = ay & 65535
	b5 = b4 << 3
	lZ = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lZ
	re = *(*float64)(unsafe.Add(a, uint32(b3+b5+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = re
ba:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a5
	dL = 4681676530605096960
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dL
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a5
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dL
	Fn9876(m, l0, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto c
J:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aZ
	dy = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dy
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aZ
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dy
	Fn9870(m, b+3872, b+2192, b+2176, b+2160)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k8
	bP = 0
	q6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k9 == 7 {
		goto bb
	}
	H = bP
bc:
	if H == 0 {
		I = bP
		goto bd
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gk
bd:
	if I == 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[31])))
	if int32(uint32(av)>>16) != I {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bQ = c + gl
	bR = av & 65535
	bS = bR << 3
	la = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = la
	q7 = *(*float64)(unsafe.Add(a, uint32(bQ+bS+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = q7
be:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a2
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	dA = 4681674881337655296
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a1
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dA
	Fn9876(m, l0, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto c
L:
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = k4
	Fn9162(m, b+3872, b+2208, 268080, 3241320)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto J
M:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aV
	du = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = du
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aV
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = du
	Fn9870(m, b+3872, b+1936, b+1920, b+1904)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kU
	bL = 0
	q4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kV == 7 {
		goto bf
	}
	F = bL
bg:
	if F == 0 {
		G = bL
		goto bh
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = ge
bh:
	if G == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[32])))
	if int32(uint32(au)>>16) != G {
		goto N
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bM = c + gf
	bN = au & 65535
	bO = bN << 3
	kW = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kW
	q5 = *(*float64)(unsafe.Add(a, uint32(bM+bO+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = q5
bi:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aX
	dw = 4681673232070213632
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aX
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dw
	Fn9876(m, l0, b+1872, b+1856, b+1840, b+1824)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto c
O:
	kP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kQ
	Fn9162(m, b+3872, b+1952, 268080, 3240960)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto M
ax:
	if ar != 195 {
		goto bj
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bF = fU
bk:
	bG = bF & 65535
	if bG == 115 {
		goto bl
	}
	if bG != 110 {
		goto d
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = di
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j6
	dj = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = di
	fW = Fn10130(m, b+2320, b+2304)
	a = m.M
	if fW == 0 {
		goto d
	}
	dk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dk
	dl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dl
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dl
	Fn9166(m, b+3872, b+2288, 162928, b+2272, 3241104, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kc
	Fn10157(m, b+3872, b+2256, 282168, 3241176)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ke
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if fZ == 0 {
		goto aU
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ki
	Fn9166(m, b+4128, b+2240, 162888, b+2224, 3241248, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kk
	bH = 0
	q2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kl == 7 {
		goto bm
	}
	D = bH
bn:
	if D == 0 {
		E = bH
		goto bo
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = f1
bo:
	if E == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[33])))
	if int32(uint32(at)>>16) != E {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bI = c + f2
	bJ = at & 65535
	bK = bJ << 3
	km = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = km
	q3 = *(*float64)(unsafe.Add(a, uint32(bI+bK+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = q3
	goto J
ay:
	if ar != 195 {
		goto bp
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bA = fL
bq:
	if bA != 98 {
		goto d
	}
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = de
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jO
	df = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = de
	fN = Fn10130(m, b+2064, b+2048)
	a = m.M
	if fN == 0 {
		goto d
	}
	dg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dg
	dh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dh
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dh
	Fn9166(m, b+3872, b+2032, 162928, b+2016, 3240744, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jU
	Fn10157(m, b+3872, b+2000, 282144, 3240816)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jW
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if fQ == 0 {
		goto aV
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j0
	Fn9166(m, b+4128, b+1984, 162888, b+1968, 3240888, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j2
	bB = 0
	q0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j3 == 7 {
		goto br
	}
	B = bB
bs:
	if B == 0 {
		C = bB
		goto bt
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fS
bt:
	if C == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[34])))
	if int32(uint32(as)>>16) != C {
		goto O
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bC = c + fT
	bD = as & 65535
	bE = bD << 3
	j4 = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = j4
	q1 = *(*float64)(unsafe.Add(a, uint32(bC+bE+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = q1
	goto M
bp:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	bA = fM
	goto bq
br:
	B = base.I32_trunc_sat_f64_u(q0)
	goto bs
bj:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	bF = fV
	goto bk
bl:
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dm
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ko
	dn = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dm
	f3 = Fn10130(m, b+2944, b+2928)
	a = m.M
	if f3 != 0 {
		goto aW
	}
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = do
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kq
	dp = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = do
	f4 = Fn10130(m, b+2544, b+2528)
	a = m.M
	if f4 == 0 {
		goto d
	}
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ku
	Fn10157(m, b+3872, b+2512, 282216, 3241968)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kw
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if f6 == 0 {
		goto aS
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kA
	Fn9166(m, b+4128, b+2496, 162888, b+2480, 3242040, 1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kE
	Fn10155(m, b+3872, b+2464, 268080, 3242112, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aS
	dq = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dq
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aR
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kG
	Fn9870(m, b+3872, b+2448, b+2432, b+2416)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kK
	Fn10155(m, b+3872, b+2400, 245008, 3242184, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aU
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ds
	dt = 4681678179872538624
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dt
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aT
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dt
	Fn9876(m, l0, b+2384, b+2368, b+2352, b+2336)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto c
bm:
	D = base.I32_trunc_sat_f64_u(q2)
	goto bn
bf:
	F = base.I32_trunc_sat_f64_u(q4)
	goto bg
N:
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kY
	Fn9162(m, b+3872, b+1888, 245008, 3241032)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto bi
bb:
	H = base.I32_trunc_sat_f64_u(q6)
	goto bc
K:
	lb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lc
	Fn9162(m, b+3872, b+2144, 245008, 3241392)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto be
aX:
	J = base.I32_trunc_sat_f64_u(q8)
	goto aY
G:
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lq
	Fn9162(m, b+3872, b+2880, 282432, 3241536)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto a0
a1:
	*(*uint16)(unsafe.Add(a, uint32(L)+6)) = uint16(bX)
	goto a2
a3:
	N = base.I32_trunc_sat_f64_u(rb)
	goto a4
H:
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = lT
	Fn9162(m, b+3872, b+2688, 268080, 3241824)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto a6
a7:
	P = base.I32_trunc_sat_f64_u(rd)
	goto a8
I:
	l5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = l6
	Fn9162(m, b+3872, b+2624, 245008, 3241896)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto ba
az:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mh
	Fn9872(m, b+3872, b+1760)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mj
	goto aA
aB:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mq
	Fn9872(m, b+3872, b+1728)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ms
	goto aC
aD:
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mz
	Fn9872(m, b+3872, b+1696)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mB
	goto aE
aF:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mI
	Fn9872(m, b+3872, b+1664)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mK
	goto aG
g:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(dU+-1) {
		goto bu
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		goto m
	}
	goto b
aH:
	if dT == 0 {
		goto g
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mO
	gW = Fn10003(m, b+1648)
	a = m.M
	if gW != 0 {
		goto b
	}
	goto g
m:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(dV+-1) {
		goto bv
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) != 1 {
		goto n
	}
	goto b
bu:
	if dU == 0 {
		goto m
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mQ
	gX = Fn10003(m, b+1632)
	a = m.M
	if gX != 0 {
		goto b
	}
	goto m
n:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(dW+-1) {
		goto bw
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) == 1 {
		goto b
	}
	goto l
bv:
	if dV == 0 {
		goto n
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mS
	gY = Fn10003(m, b+1616)
	a = m.M
	if gY != 0 {
		goto b
	}
	goto n
bw:
	if dW == 0 {
		goto l
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mU
	gZ = Fn10003(m, b+1600)
	a = m.M
	if gZ == 0 {
		goto l
	}
	goto b
h:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(dY+-1) {
		goto bx
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto i
	}
P:
	mZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = m2
	b6 = 0
	rj = *(*float64)(unsafe.Add(a, uint32(l2)))
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m3 == 7 {
		goto by
	}
	R = b6
bz:
	if R == 0 {
		S = b6
		goto bA
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = g2
bA:
	if S == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[35])))
	if int32(uint32(az)>>16) != S {
		goto Q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b7 = c + g3
	b8 = az & 65535
	b9 = b8 << 3
	m4 = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = m4
	rk = *(*float64)(unsafe.Add(a, uint32(b7+b9+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rk
bB:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = na
	Fn10157(m, b+3872, b+304, 282192, 3242904)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = dZ
	nb = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nc
	Fn10157(m, b+3872, b+288, 282216, 3242976)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d1
	Fn9120(m, b+4000, 2)
	a = m.M
	rl = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	T = c + base.I32_trunc_sat_f64_u(rl)
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(T)+24)) = g
	g7 = 1
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(g7)
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if ca != 0 {
		goto bC
	}
	g8 = Fn10115(m, 282696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(g8)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d3
	nd = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nf
	Fn9394(m, b+3872, b+272, 2218344, b+256)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
bD:
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nj = *(*int64)(unsafe.Add(a, uint32(l2)))
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ni
	no = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = np
	Fn9933(m, b+3984, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if hb == 0 {
		goto aR
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nt
	Fn9166(m, b+3872, b+160, 162888, b+144, 3243048, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nv
	cb = 0
	rm = *(*float64)(unsafe.Add(a, uint32(l2)))
	nw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nw == 7 {
		goto bE
	}
	U = cb
bF:
	if U == 0 {
		V = cb
		goto bG
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = hd
bG:
	if V == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[37])))
	if int32(uint32(aA)>>16) != V {
		goto R
	}
	he = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cc = c + he
	cd = aA & 65535
	ce = cd << 3
	nx = int64(*(*uint8)(unsafe.Add(a, uint32(cc+cd+ce&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nx
	rn = *(*float64)(unsafe.Add(a, uint32(cc+ce+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rn
bH:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	d4 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d4
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d4
	Fn9870(m, b+3872, b+112, b+96, b+80)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nD
	cf = 0
	ro = *(*float64)(unsafe.Add(a, uint32(l2)))
	nE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nE == 7 {
		goto bI
	}
	W = cf
bJ:
	if W == 0 {
		X = cf
		goto bK
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = hh
bK:
	if X == 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[38])))
	if int32(uint32(aB)>>16) != X {
		goto S
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cg = c + hi
	ch = aB & 65535
	ci = ch << 3
	nF = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ch+ci&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nF
	rp = *(*float64)(unsafe.Add(a, uint32(cg+ci+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rp
bL:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ba
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a9
	d6 = 4681676530605096960
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	nK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d7
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto c
aI:
	if dX == 0 {
		goto h
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mW
	g0 = Fn10003(m, b+1584)
	a = m.M
	if g0 != 0 {
		goto i
	}
	goto h
bx:
	if dY == 0 {
		goto P
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mY
	g1 = Fn10003(m, b+1568)
	a = m.M
	if g1 != 0 {
		goto i
	}
	goto P
by:
	R = base.I32_trunc_sat_f64_u(rj)
	goto bz
Q:
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m6
	Fn9162(m, b+3872, b+320, 282432, 3242832)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bB
bC:
	*(*uint16)(unsafe.Add(a, uint32(T)+6)) = uint16(ca)
	goto bD
bE:
	U = base.I32_trunc_sat_f64_u(rm)
	goto bF
R:
	ny = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nz
	Fn9162(m, b+3872, b+128, 268080, 3243120)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto bH
bI:
	W = base.I32_trunc_sat_f64_u(ro)
	goto bJ
S:
	nG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nH
	Fn9162(m, b+3872, b+64, 245008, 3243192)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto bL
j:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(d9+-1) {
		goto bM
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) == 1 {
		goto e
	}
T:
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if nQ != 1 {
		goto U
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if nR != 1 {
		goto U
	}
	rq = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	rr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_ge(rq, rr) == 0 {
		goto e
	}
bN:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nX
	Fn10157(m, b+3872, b+1488, 282216, 3243264)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bb
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ea
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ea
	ec = bb & 4294967295
	if ec == 72 {
		goto bO
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nZ
	Fn9115(m, b+4128, b+1472)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n1
	Fn10116(m, b+1456)
	a = m.M
bO:
	rs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	cj = base.I32_trunc_sat_f64_u(rs)
	aC = c + cj
	e = 0
bP:
	if ec != 72 {
		goto bQ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ck <= e {
		goto o
	}
	if uint32(ck) <= uint32(e) {
		goto p
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(hy) <= uint32(e) {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+hz+e<<3)))
	if i == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(i) {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = i
q:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ek
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oD
	if base.I32_wrap_i64(ek) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(cj)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = el
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = oE
	Fn9424(m, b+3872, b+1200, e)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oG
bS:
	s = b + 4080
	ac = e + 1
r:
	oH = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = oK
	cw = 0
	rz = *(*float64)(unsafe.Add(a, uint32(l2)))
	oL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oL == 7 {
		goto bT
	}
	ad = cw
bU:
	if ad == 0 {
		ae = cw
		goto bV
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = hT
bV:
	if ae == 0 {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+3243336+ae<<2&28)))
	if int32(uint32(aG)>>16) != ae {
		goto V
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	cx = c + hU
	cy = aG & 65535
	cz = cy << 3
	oM = int64(*(*uint8)(unsafe.Add(a, uint32(cx+cy+cz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = oM
	rA = *(*float64)(unsafe.Add(a, uint32(cx+cz+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rA
bW:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = em
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = oQ
	Fn10157(m, b+4016, b+1168, 128032, 3243408)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = oS
	Fn10157(m, b+4000, b+1152, 128016, 3243480)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = oW
	Fn10157(m, b+3872, b+1136, 111736, 3243552)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eo
	Fn10157(m, b+3872, b+1120, 368, 3243624)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	rB = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	cA = 2
	Fn9120(m, b+3888, cA)
	a = m.M
	rC = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	o = c + base.I32_trunc_sat_f64_u(rC)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(oX)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = rB
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = g
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if cB != 0 {
		goto bX
	}
	h0 = Fn10115(m, 282720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(h0)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eq
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o0
	Fn9394(m, b+3872, b+1104, 2218416, b+1088)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
bY:
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o3
	Fn9876(m, b+3872, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	e = ac
	goto bP
aJ:
	if d8 == 0 {
		goto j
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nN
	hs = Fn10003(m, b+1552)
	a = m.M
	if hs != 0 {
		goto e
	}
	goto j
bM:
	if d9 == 0 {
		goto T
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nP
	ht = Fn10003(m, b+1536)
	a = m.M
	if ht != 0 {
		goto e
	}
	goto T
U:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = nV
	hu = Fn10149(m, b+1520, b+1504)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if 1 < uint32(hu) {
		goto e
	}
	goto bN
p:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ej
	goto q
o:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if n6 != 0 {
		goto bZ
	}
	ru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.I32_trunc_sat_f64_u(ru) == 0 {
		goto b0
	}
bZ:
	Fn10117(m)
	a = m.M
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = n8
	Fn9116(m, b+3872, b+1408)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
b0:
	n9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = oc
	Fn10157(m, b+3872, b+1392, 282144, 3243696)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = oe
	hH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if hH == 0 {
		goto b1
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = oi
	Fn9166(m, b+3872, b+1376, 162888, b+1360, 3243768, 1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = om
	co = 0
	rv = *(*float64)(unsafe.Add(a, uint32(l2)))
	on = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if on == 7 {
		goto b2
	}
	Y = co
b3:
	if Y == 0 {
		Z = co
		goto b4
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = hJ
b4:
	if Z == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[40])))
	if int32(uint32(aE)>>16) != Z {
		goto W
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cp = c + hK
	cq = aE & 65535
	cr = cq << 3
	oo = int64(*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = oo
	rw = *(*float64)(unsafe.Add(a, uint32(cp+cr+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rw
b5:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bc
	ef = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ef
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bc
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ef
	Fn9870(m, b+3872, b+1328, b+1312, b+1296)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ou
	cs = 0
	rx = *(*float64)(unsafe.Add(a, uint32(l2)))
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ov == 7 {
		goto b6
	}
	aa = cs
b7:
	if aa == 0 {
		ab = cs
		goto b8
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = hN
b8:
	if ab == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[41])))
	if int32(uint32(aF)>>16) != ab {
		goto X
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	ct = c + hO
	cu = aF & 65535
	cv = cu << 3
	ow = int64(*(*uint8)(unsafe.Add(a, uint32(ct+cu+cv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ow
	ry = *(*float64)(unsafe.Add(a, uint32(ct+cv+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ry
b9:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bf
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = be
	eh = 4681673232070213632
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = be
	oB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eh
	Fn9876(m, l0, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto c
bQ:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = n3
	Fn9207(m, b+3904, b+1440)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	aD = c + base.I32_trunc_sat_f64_u(rt)
	hB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(hB) < 3 {
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(hC) <= 2 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+hD)+16))
	if j == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(j) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = j
t:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if 1 < uint64(ee+-1) {
		goto cb
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) != 1 {
		s = b + 3904
		ac = e
		goto r
	}
	goto o
bR:
	if i&4398046511104 != 0 {
		cl = b + 3872
		*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto q
s:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ed
	goto t
ca:
	if j&4398046511104 != 0 {
		cm = b + 3472
		*(*int64)(unsafe.Add(a, uint32(cm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto t
cb:
	cn = b + 3904
	if ee == 0 {
		s = cn
		ac = e
		goto r
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n5
	hE = Fn10003(m, b+1424)
	a = m.M
	if hE == 0 {
		s = cn
		ac = e
		goto r
	}
	goto o
b1:
	Fn10017(m, 42, 96824)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Y = base.I32_trunc_sat_f64_u(rv)
	goto b3
W:
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = oq
	Fn9162(m, b+3872, b+1344, 268080, 3243840)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto b5
b6:
	aa = base.I32_trunc_sat_f64_u(rx)
	goto b7
X:
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = oy
	Fn9162(m, b+3872, b+1280, 245008, 3243912)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto b9
bT:
	ad = base.I32_trunc_sat_f64_u(rz)
	goto bU
V:
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = oO
	Fn9162(m, b+3872, b+1184, 281464, 3243336)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto bW
bX:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(cB)
	goto bY
k:
	es = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(es+-1) {
		goto cc
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	fh = float64(0)
	if base.F64_gt(fg, fh)|base.F64_lt(fg, fh) == 1 {
		goto f
	}
Y:
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if pd != 1 {
		goto Z
	}
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if pe != 1 {
		goto Z
	}
	rD = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	rE = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if base.F64_ge(rD, rE) == 0 {
		goto f
	}
cd:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pk
	Fn10157(m, b+3872, b+944, 282216, 3243984)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bg
	et = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = et
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = et
	ev = bg & 4294967295
	if ev == 72 {
		goto ce
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pm
	Fn9115(m, b+3872, b+928)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ew
	Fn10116(m, b+912)
	a = m.M
ce:
	rF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	cC = base.I32_trunc_sat_f64_u(rF)
	aH = c + cC
	f = 0
cf:
	if ev != 72 {
		goto cg
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cD <= f {
		goto u
	}
	if uint32(cD) <= uint32(f) {
		goto v
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(h9) <= uint32(f) {
		goto v
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+ia+f<<3)))
	if k == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(k) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = k
w:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eF
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = pZ
	if base.I32_wrap_i64(eF) != 0 {
		goto ci
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(cC)
	eG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eG
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p0
	Fn9424(m, b+3872, b+656, f)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = p2
ci:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = p4
	cO = f + 1
cj:
	p5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = p6
	cP = 0
	rN = *(*float64)(unsafe.Add(a, uint32(l2)))
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p7 == 7 {
		goto ck
	}
	aj = cP
cl:
	if aj == 0 {
		ak = cP
		goto cm
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj)+6)))
	ak = iv
cm:
	if ak == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+3244056+ak<<2&28)))
	if int32(uint32(aL)>>16) != ak {
		goto aa
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c+aj)+12))
	cQ = c + iw
	cR = aL & 65535
	cS = cR << 3
	p8 = int64(*(*uint8)(unsafe.Add(a, uint32(cQ+cR+cS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = p8
	rO = *(*float64)(unsafe.Add(a, uint32(cQ+cS+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rO
cn:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eH
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = qc
	Fn10157(m, b+3872, b+624, 128032, 3244128)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eJ
	Fn10157(m, b+3872, b+608, 128016, 3244200)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eL
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qe
	Fn10157(m, b+3872, b+592, 111736, 3244272)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eN
	Fn10157(m, b+3872, b+576, 368, 3244344)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	rP = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	cT = 2
	Fn9120(m, b+3872, cT)
	a = m.M
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qh
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	p = c + base.I32_trunc_sat_f64_u(rQ)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(qf)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = rP
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = g
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if cU != 0 {
		goto co
	}
	iC = Fn10115(m, 282752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(iC)
	eP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eP
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = qk
	Fn9394(m, b+3872, b+560, 2218488, b+544)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
cp:
	ql = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qo = *(*int64)(unsafe.Add(a, uint32(l2)))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qn
	Fn9876(m, b+3872, b+528, b+512, b+496, b+480)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	f = cO
	goto cf
aK:
	if er == 0 {
		goto k
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pa
	h3 = Fn10003(m, b+1008)
	a = m.M
	if h3 != 0 {
		goto f
	}
	goto k
cc:
	if es == 0 {
		goto Y
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pc
	h4 = Fn10003(m, b+992)
	a = m.M
	if h4 != 0 {
		goto f
	}
	goto Y
Z:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = pi
	h5 = Fn10149(m, b+976, b+960)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if 1 < uint32(h5) {
		goto f
	}
	goto cd
v:
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = eE
	goto w
u:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if ps != 0 {
		goto cq
	}
	rI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.I32_trunc_sat_f64_u(rI) == 0 {
		goto cr
	}
cq:
	Fn10117(m)
	a = m.M
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = pu
	Fn9116(m, b+3872, b+864)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
cr:
	pv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = py
	Fn10157(m, b+3872, b+848, 282168, 3244416)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = pA
	ij = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if ij == 0 {
		goto cs
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pE
	Fn9166(m, b+3872, b+832, 162888, b+816, 3244488, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pI
	cG = 0
	rJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pJ == 7 {
		goto ct
	}
	af = cG
cu:
	if af == 0 {
		ag = cG
		goto cv
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(c+af)+6)))
	ag = il
cv:
	if ag == 0 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+ag<<2&28)+uint32(_consts[43])))
	if int32(uint32(aJ)>>16) != ag {
		goto ab
	}
	im = *(*int32)(unsafe.Add(a, uint32(c+af)+12))
	cH = c + im
	cI = aJ & 65535
	cJ = cI << 3
	pK = int64(*(*uint8)(unsafe.Add(a, uint32(cH+cI+cJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = pK
	rK = *(*float64)(unsafe.Add(a, uint32(cH+cJ+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rK
cw:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bh
	eA = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eA
	eB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eA
	Fn9870(m, b+3872, b+784, b+768, b+752)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pQ
	cK = 0
	rL = *(*float64)(unsafe.Add(a, uint32(l2)))
	pR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pR == 7 {
		goto cx
	}
	ah = cK
cy:
	if ah == 0 {
		ai = cK
		goto cz
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah)+6)))
	ai = ip
cz:
	if ai == 0 {
		goto ac
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[44])))
	if int32(uint32(aK)>>16) != ai {
		goto ac
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c+ah)+12))
	cL = c + iq
	cM = aK & 65535
	cN = cM << 3
	pS = int64(*(*uint8)(unsafe.Add(a, uint32(cL+cM+cN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = pS
	rM = *(*float64)(unsafe.Add(a, uint32(cL+cN+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = rM
cA:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bk
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bj
	eC = 4681674881337655296
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eC
	eD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	pX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eC
	Fn9876(m, l0, b+720, b+704, b+688, b+672)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto c
cg:
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = po
	Fn9207(m, b+3872, b+896)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	rG = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	rH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	aI = c + base.I32_trunc_sat_f64_u(rH)
	ic = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(ic) < 3 {
		goto x
	}
	id = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(id) <= 2 {
		goto x
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+ie)+16))
	if l == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(l) {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = l
y:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(ez+-1) {
		goto cC
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	fj = float64(0)
	if base.F64_gt(fi, fj)|base.F64_lt(fi, fj) != 1 {
		goto z
	}
	goto u
ch:
	if k&4398046511104 != 0 {
		cE = b + 3872
		*(*int64)(unsafe.Add(a, uint32(cE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
x:
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ey
	goto y
cB:
	if l&4398046511104 != 0 {
		cF = b + 3392
		*(*int64)(unsafe.Add(a, uint32(cF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rG
	cO = f
	goto cj
cC:
	if ez == 0 {
		goto z
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = pr
	ig = Fn10003(m, b+880)
	a = m.M
	if ig != 0 {
		goto u
	}
	goto z
cs:
	Fn10017(m, 42, 96824)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	af = base.I32_trunc_sat_f64_u(rJ)
	goto cu
ab:
	pL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pM
	Fn9162(m, b+3872, b+800, 268080, 3244560)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto cw
cx:
	ah = base.I32_trunc_sat_f64_u(rL)
	goto cy
ac:
	pT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pU
	Fn9162(m, b+3872, b+736, 245008, 3244632)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto cA
ck:
	aj = base.I32_trunc_sat_f64_u(rN)
	goto cl
aa:
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qa
	Fn9162(m, b+3872, b+640, 281592, 3244056)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto cn
co:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(cU)
	goto cp
aL:
	al = base.I32_trunc_sat_f64_u(rR)
	goto aM
F:
	qx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qy
	Fn9162(m, b+3872, b+464, 245448, 3244704)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto aO
aP:
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(c1)
	goto aQ
}
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cY, b, cZ, c0, aF, c, f, c1, g, V, c2, aG, aH, aI, c3, c4 int32
	var W, c5, c6, c7, aJ, h, c8, i, X, c9, aK, aL, aM, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, aN, j, dm, k, Y, dn, aO int32
	var aP, aQ, do, dp, dq, dr, ds, dt, du, l, aR, dv, dw, n, dx, o int32
	var Z, dy, aS, aT, aU, dz, dA, dB, dC, dD, p, q, aV, dE, r, aa int32
	var dF, aW, aX, aY, dG, dH, dI, dJ, dK, s, t, aZ, dL, dM, dN, dO int32
	var dP, u, ab, dQ, a0, a1, a2, dR, dS, dT, dU, dV, dW, dX, dY, ac int32
	var a3, dZ, d0, ad, a4, d1, d2, a5, v, d3, w, ae, d4, a6, a7, a8 int32
	var d5, d6, d7, d8, d9, x, y, a9, ea, z, af, eb, ba, bb, bc, ec int32
	var ed, ee, ef, eg, A, B, bd, eh, ei, ej, ek, C, ag, el, be, bf int32
	var bg, em, en, eo, ep, eq, er, es, bh, D, et, E, ah, eu, bi, bj int32
	var bk, ev, ew, ex, ey, ez, F, G, bl, eA, H, ai, eB, bm, bn, bo int32
	var eC, eD, eE, eF, eG, I, J, bp, eH, eI, eJ, eK, K, aj, eL, bq int32
	var br, bs, eM, eN, eO, eP, eQ, bt, L, eR, N, ak, eS, bu, bv, bw int32
	var eT, bx, e, eU, eV, by, eW, eX, eY, eZ, e0, e1 int32
	var d, e2, e3, e4, e5, e6, e7, e8, e9, bz, bA, bB, fa, fb, O, bC int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, al, am, fp int64
	var fq, fr, fs, ft, fu, bD, bE, bF, fv, fw, bG, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bH, bI, fO, fP int64
	var bJ, fQ, fR, fS, fT, fU, fV, fW, fX, bK, bL, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, bM, bN, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, an, ao, bO, bP, gm, gn, bQ, gp, gq, gr, gs int64
	var P, bR, bS, gt, ap, gu, gv, gw, bT, bU, gx, gy, gz, gA, bV, bW int64
	var aq, ar, gB, gC, gD, gE, gF, gG, bX, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, as int64
	var at, bY, bZ, g3, g4, b0, g5, g6, g7, g8, Q, b1, b2, g9, ha, hb int64
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, au, av, b3, b4, hx, hy, b5, hz, hA, hB, hC int64
	var R, b6, hD, aw, hE, hF, hG, b7, b8, hH, hI, hJ, hK, hL, hM, b9 int64
	var ca, hN, hO, hP, hQ, hR, hS, hT, hU, cb, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ax, ay, cc, cd, ii, ij, ce, ik, il, im, in, S, cf, io, ip, iq int64
	var ir, is, it, az, aA, cg, ch, iu, iv, ci, iw, ix, iy, iz, T, cj int64
	var iA, aB, iB, iC, iD, ck, cl, iE, iF, iG, iH, iI, iJ, cm, cn, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, co, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, cp, cq, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, aC, aD int64
	var cr, cs, jc, jd, ct, je, jf, jg, jh, U, cu, ji, jj, jk, jl, jm int64
	var jn, cv, cw, cx, cy, jo, jp, jq, aE, jr, cz, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, cA int64
	var jH, jI, cB, cC, jJ, jK, cD, cE, cF, cG, cH, jL, jM, jN, jO, cI float64
	var cJ, jP, cK, jQ, jR, cL, jS, cM, cN, cO, cP, jT, jU, cQ, cR, jV float64
	var jW, jX, jY, cS, cT, jZ, j0, cU, cV, j1, j2, j3, j4, cW, cX, j5 float64
	var j6, j7, j8, j9 float64
	cY = m.G0
	b = cY - 4608
	m.G0 = b
	if 33030144 <= uint32(b+2560) {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+2560)) < 131073 {
		goto f
	}
	Fn8678(m, b+2560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
f:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e5
	aF = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jH = *(*float64)(unsafe.Add(a, uint32(l1)))
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e6 == 7 {
		goto D
	}
	f = aF
E:
	if f == 0 {
		g = aF
		goto F
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = c1
F:
	if g == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(V)>>16) != g {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aG = c + c2
	aH = V & 65535
	aI = aH << 3
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e7
	jI = *(*float64)(unsafe.Add(a, uint32(aG+aI+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jI
G:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bz
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bB+-1) {
		goto H
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l3)))
	cC = float64(0)
	W = base.F64_gt(cB, cC) | base.F64_lt(cB, cC) ^ 1
h:
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = O
	bC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = O
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fd
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(W)
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fe
	Fn9876(m, b+2464, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if c6 == 0 {
		goto I
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fk
	Fn9166(m, b+2448, b+1888, 111736, b+1872, 3132600, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aJ = 0
	jJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fl == 7 {
		goto J
	}
	h = aJ
K:
	if h == 0 {
		i = aJ
		goto L
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = c8
L:
	if i == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[46])))
	if int32(uint32(X)>>16) != i {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aK = c + c9
	aL = X & 65535
	aM = aL << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fm
	jK = *(*float64)(unsafe.Add(a, uint32(aK+aM+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jK
M:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	Fn10157(m, b+2512, b+1840, 261760, 3132744)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fs
	Fn10157(m, b+2480, b+1824, 111736, 3132816)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fu
	Fn10157(m, b+2320, b+1808, 368, 3132888)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bD
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bF+-1) {
		goto N
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l3)))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) != 1 {
		goto e
	}
O:
	cF = float64(17)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bG
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fz
	Fn10157(m, b+2400, b+1776, 111736, 3132960)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fB
	Fn10157(m, b+2384, b+1760, 128032, 3133032)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fD
	Fn10157(m, b+2368, b+1744, 128016, 3133104)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fN
	Fn9933(m, b+2320, b+1728, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bH
	bI = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bI
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bI
	Fn9906(m, b+2288, b+1648, b+1632)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(bJ+-1) {
		goto Q
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto j
	}
k:
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dt == 0 {
		goto R
	}
	bM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bN
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bM
	Fn9166(m, b+2544, b+1520, 127936, b+1504, 3133320, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
S:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f9
	l = 0
	aR = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aR))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(aR)
	dv = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if dv == l {
		goto T
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gd
	Fn9166(m, b+2320, b+1488, 123848, b+1472, 3133392, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gh
	jN = *(*float64)(unsafe.Add(a, uint32(l1)))
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gi == 7 {
		goto U
	}
	n = 0
V:
	if n == 0 {
		o = l
		goto W
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dx
W:
	if o == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[47])))
	if int32(uint32(Z)>>16) != o {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aS = c + dy
	aT = Z & 65535
	aU = aT << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gj
	jO = *(*float64)(unsafe.Add(a, uint32(aS+aU+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jO
X:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = an
	bO = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bO
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gm
	Fn9870(m, b+2240, b+1440, b+1424, b+1408)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(bQ+-1) {
		goto Y
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto m
	}
c:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(b2+-1) {
		goto Z
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto n
	}
b:
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jj
	bt = 0
	j5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	jk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jk == 7 {
		goto aa
	}
	L = bt
ab:
	if L == 0 {
		N = bt
		goto ac
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eR
ac:
	if N == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[48])))
	if int32(uint32(ak)>>16) != N {
		goto o
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bu = c + eS
	bv = ak & 65535
	bw = bv << 3
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jl
	j6 = *(*float64)(unsafe.Add(a, uint32(bu+bw+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j6
ad:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cv
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cy
	bx = 5
	Fn9120(m, b+2320, bx)
	a = m.M
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jp
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	e = c + base.I32_trunc_sat_f64_u(j7)
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = j8
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aE
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(jq)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aE
	eU = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(eU)
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = j9
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(jr)
	eV = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aE
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if by != 0 {
		goto ae
	}
	eW = Fn10115(m, 277960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(eW)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	js = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ju
	Fn9394(m, b+2320, b+96, 2215752, b+80)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
af:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jy = *(*int64)(unsafe.Add(a, uint32(l1)))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jx
	Fn9870(m, b+2320, b+64, b+48, b+32)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jC
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if eZ == 0 {
		goto ag
	}
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jG
	Fn9166(m, b+2320, b+16, 127048, b, 3134760, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 == 0 {
		cA = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
		*(*int64)(unsafe.Add(a, uint32(l0))) = cA
		m.G0 = b + 4608
		return
	}
a:
	return
D:
	f = base.I32_trunc_sat_f64_u(jH)
	goto E
g:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e9
	Fn9162(m, b+2320, b+1984, 277784, 3132528)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto G
H:
	if base.B2i32(bB == 0) != 0 {
		W = 1
		goto h
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fb
	c4 = Fn10003(m, b+1968)
	a = m.M
	W = base.B2i32(c4 == 0)
	goto h
I:
	Fn10017(m, 42, 96824)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	h = base.I32_trunc_sat_f64_u(jJ)
	goto K
i:
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fo
	Fn9162(m, b+2320, b+1856, 268120, 3132672)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto M
e:
	cF = float64(8201)
	goto P
N:
	if bF == 0 {
		goto e
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fw
	de = Fn10003(m, b+1792)
	a = m.M
	if de != 0 {
		goto O
	}
	goto e
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn10017(m, 42, 96824)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fT
	aN = 0
	jL = *(*float64)(unsafe.Add(a, uint32(l1)))
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fU == 7 {
		goto ah
	}
	j = aN
ai:
	if j == 0 {
		k = aN
		goto aj
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = dm
aj:
	if k == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[50])))
	if int32(uint32(Y)>>16) != k {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aO = c + dn
	aP = Y & 65535
	aQ = aP << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fV
	jM = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jM
ak:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bK
	fY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fZ
	Fn9881(m, b+2320, b+1584, b+1568)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if dq == 0 {
		goto al
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f5
	Fn9166(m, b+2496, b+1552, 127936, b+1536, 3133248, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto S
Q:
	if bJ == 0 {
		goto k
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fR
	dl = Fn10003(m, b+1616)
	a = m.M
	if dl == 0 {
		goto k
	}
	goto j
ah:
	j = base.I32_trunc_sat_f64_u(jL)
	goto ai
p:
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fX
	Fn9162(m, b+2320, b+1600, 277256, 3133176)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ak
al:
	Fn10017(m, 42, 96824)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	n = base.I32_trunc_sat_f64_u(jN)
	goto V
l:
	gk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gl
	Fn9162(m, b+2320, b+1456, 264544, 3133464)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto X
m:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gs
	Fn10157(m, b+2320, b+1376, 123848, 3133608)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = P
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bR
	if P == 0 {
		goto q
	}
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jP = *(*float64)(unsafe.Add(a, uint32(l1)))
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gt == 7 {
		goto am
	}
	p = 0
an:
	q = c + p
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = P
ao:
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	aV = base.I32_trunc_sat_f64_u(jQ)
	if ap != 7 {
		goto ap
	}
	if aV == 0 {
		goto q
	}
ap:
	if p != 0 {
		goto aq
	}
	r = 0
ar:
	if r == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+3133680+r<<2&28)))
	if int32(uint32(aa)>>16) != r {
		goto r
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aW = c + dF
	aX = aa & 65535
	aY = aX << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gu
	jR = *(*float64)(unsafe.Add(a, uint32(aW+aY+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jR
as:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bT
	gx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gy
	Fn9881(m, b+2320, b+1344, b+1328)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gA
	if base.I32_wrap_i64(ap) != 72 {
		goto at
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+aV)+12))
	if dI == 0 {
		goto au
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bV
	Fn10157(m, b+2320, b+1248, 111680, 3133752)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aq
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gE
	Fn9870(m, b+2416, b+1232, b+1216, b+1200)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
av:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gN
aw:
	if 1 < uint64(bS+-1) {
		goto ax
	}
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto c
	}
s:
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gZ
	if p != 0 {
		goto ay
	}
	u = 0
az:
	if u == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3133536+u<<2&28)))
	if int32(uint32(ab)>>16) != u {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = c + dQ
	a1 = ab & 65535
	a2 = a1 << 3
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g0
	jS = *(*float64)(unsafe.Add(a, uint32(a0+a2+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jS
aA:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = as
	bY = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g3
	Fn9870(m, b+2192, b+1104, b+1088, b+1072)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(b0+-1) {
		goto aB
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto c
	}
aC:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g8
	Fn10157(m, b+2320, b+1040, 123848, 3133608)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Q
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b1
	if base.B2i32(Q == 0) == 0 {
		ap = Q
		goto ao
	}
q:
	Fn10017(m, 42, 97192)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if bQ == 0 {
		goto c
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gq
	dB = Fn10003(m, b+1392)
	a = m.M
	if dB == 0 {
		goto c
	}
	goto m
am:
	p = base.I32_trunc_sat_f64_u(jP)
	goto an
aq:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	r = dE
	goto ar
r:
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gw
	Fn9162(m, b+2320, b+1360, 277824, 3133680)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto as
at:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gP
	Fn10157(m, b+2352, b+1312, 111680, 6200808)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gV
	Fn9870(m, b+2432, b+1296, b+1280, b+1264)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aw
au:
	s = Fn10049(m, dD, 72)
	a = m.M
	t = c + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gG
	Fn10109(m, s, aZ, b+1184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(s)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bX
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gJ
	Fn9301(m, b+2320, b+1168, b+1152)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gL
	goto av
ax:
	if bS == 0 {
		goto s
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gX
	dO = Fn10003(m, b+1136)
	a = m.M
	if dO != 0 {
		goto c
	}
	goto s
ay:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	u = dP
	goto az
t:
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g2
	Fn9162(m, b+2320, b+1120, 264544, 3133536)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aA
aB:
	if b0 == 0 {
		goto c
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g6
	dT = Fn10003(m, b+1056)
	a = m.M
	if dT == 0 {
		goto c
	}
	goto aC
n:
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hc
	ac = 0
	a3 = Fn10106(m, ac, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a3))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(a3)
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if dZ == ac {
		goto aD
	}
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hg
	Fn9166(m, b+2320, b+1008, 124256, b+992, 3133824, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hk
	ad = 0
	a4 = Fn10106(m, ad, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a4))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(a4)
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if d1 == ad {
		goto aE
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ho
	Fn9166(m, b+2320, b+976, 145384, b+960, 3133896, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hs
	a5 = 0
	jT = *(*float64)(unsafe.Add(a, uint32(l1)))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ht == 7 {
		goto aF
	}
	v = a5
aG:
	if v == 0 {
		w = a5
		goto aH
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = d3
aH:
	if w == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[52])))
	if int32(uint32(ae)>>16) != w {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	a6 = c + d4
	a7 = ae & 65535
	a8 = a7 << 3
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hu
	jU = *(*float64)(unsafe.Add(a, uint32(a6+a8+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jU
aI:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = au
	b3 = 4638003928749834240
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b3
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = au
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hx
	Fn9870(m, b+2160, b+928, b+912, b+896)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(b5+-1) {
		goto aJ
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto v
	}
d:
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ip
	bh = 0
	jZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	iq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iq == 7 {
		goto aK
	}
	D = bh
aL:
	if D == 0 {
		E = bh
		goto aM
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = et
aM:
	if E == 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[53])))
	if int32(uint32(ah)>>16) != E {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bi = c + eu
	bj = ah & 65535
	bk = bj << 3
	ir = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ir
	j0 = *(*float64)(unsafe.Add(a, uint32(bi+bk+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j0
aN:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = az
	cg = 4637722453773123584
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iu
	Fn9870(m, b+2080, b+512, b+496, b+480)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(ci+-1) {
		goto aO
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		goto b
	}
aP:
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iz
	Fn10157(m, b+2320, b+448, 124256, 3134472)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = T
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cj
	if T == 0 {
		goto x
	}
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	j1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iA == 7 {
		goto aQ
	}
	F = 0
aR:
	G = c + F
	aB = T
aS:
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bl = base.I32_trunc_sat_f64_u(j2)
	if aB != 7 {
		goto aT
	}
	if bl == 0 {
		goto x
	}
aT:
	if F != 0 {
		goto aU
	}
	H = 0
aV:
	if H == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+3134544+H<<2&28)))
	if int32(uint32(ai)>>16) != H {
		goto y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bm = c + eB
	bn = ai & 65535
	bo = bn << 3
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iB
	j3 = *(*float64)(unsafe.Add(a, uint32(bm+bo+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j3
aW:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	iE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iF
	Fn9881(m, b+2320, b+416, b+400)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iH
	if base.I32_wrap_i64(aB) != 72 {
		goto aX
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+bl)+12))
	if eE == 0 {
		goto aY
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iJ
	Fn10157(m, b+2320, b+320, 111680, 3134616)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iN
	Fn9870(m, b+2320, b+304, b+288, b+272)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iP
aZ:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iY
a0:
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i8
	if F != 0 {
		goto a1
	}
	K = 0
a2:
	if K == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+3134400+K<<2&28)))
	if int32(uint32(aj)>>16) != K {
		goto z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bq = c + eL
	br = aj & 65535
	bs = br << 3
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i9
	j4 = *(*float64)(unsafe.Add(a, uint32(bq+bs+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j4
a3:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aC
	cr = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	jc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jc
	Fn9870(m, b+2032, b+192, b+176, b+160)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(ct+-1) {
		goto a4
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		goto b
	}
a5:
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jh
	Fn10157(m, b+2320, b+128, 124256, 3134472)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = U
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cu
	if base.B2i32(U == 0) == 0 {
		aB = U
		goto aS
	}
x:
	Fn10017(m, 42, 97192)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if b2 == 0 {
		goto b
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ha
	dY = Fn10003(m, b+1024)
	a = m.M
	if dY == 0 {
		goto b
	}
	goto n
aE:
	Fn10017(m, 42, 96824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	v = base.I32_trunc_sat_f64_u(jT)
	goto aG
u:
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hw
	Fn9162(m, b+2320, b+944, 267904, 3133968)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aI
v:
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hC
	Fn10157(m, b+2320, b+864, 145384, 3134112)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = R
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b6
	if R == 0 {
		goto A
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	jV = *(*float64)(unsafe.Add(a, uint32(l1)))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hD == 7 {
		goto a6
	}
	x = 0
a7:
	y = c + x
	aw = R
a8:
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a9 = base.I32_trunc_sat_f64_u(jW)
	if aw != 7 {
		goto a9
	}
	if a9 == 0 {
		goto A
	}
a9:
	if x != 0 {
		goto ba
	}
	z = 0
bb:
	if z == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+3134184+z<<2&28)))
	if int32(uint32(af)>>16) != z {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ba = c + eb
	bb = af & 65535
	bc = bb << 3
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hE
	jX = *(*float64)(unsafe.Add(a, uint32(ba+bc+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jX
bc:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	hH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hI
	Fn9881(m, b+2320, b+832, b+816)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hK
	if base.I32_wrap_i64(aw) != 72 {
		goto bd
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+a9)+12))
	if ee == 0 {
		goto be
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hM
	Fn10157(m, b+2320, b+736, 111680, 3134256)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hQ
	Fn9870(m, b+2320, b+720, b+704, b+688)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hS
bf:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h1
bg:
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = id
	if x != 0 {
		goto bh
	}
	C = 0
bi:
	if C == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+3134040+C<<2&28)))
	if int32(uint32(ag)>>16) != C {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(y)+12))
	be = c + el
	bf = ag & 65535
	bg = bf << 3
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ie
	jY = *(*float64)(unsafe.Add(a, uint32(be+bg+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jY
bj:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ax
	cc = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cc
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	ii = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ij = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ii
	Fn9870(m, b+2112, b+608, b+592, b+576)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(ce+-1) {
		goto bk
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto d
	}
bl:
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = in
	Fn10157(m, b+2320, b+544, 145384, 3134112)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = S
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cf
	if base.B2i32(S == 0) == 0 {
		aw = S
		goto a8
	}
A:
	Fn10017(m, 42, 97192)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if b5 == 0 {
		goto d
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hA
	d7 = Fn10003(m, b+880)
	a = m.M
	if d7 == 0 {
		goto d
	}
	goto v
a6:
	x = base.I32_trunc_sat_f64_u(jV)
	goto a7
ba:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	z = ea
	goto bb
B:
	hF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hG
	Fn9162(m, b+2320, b+848, 277824, 3134184)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bc
bd:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h3
	Fn10157(m, b+2336, b+800, 111680, 6200880)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h9
	Fn9870(m, b+2320, b+784, b+768, b+752)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ib
	goto bg
be:
	A = Fn10049(m, d9, 72)
	a = m.M
	B = c + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hU
	Fn10109(m, A, bd, b+672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(A)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hX
	Fn9301(m, b+2320, b+656, b+640)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hZ
	goto bf
bh:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	C = ek
	goto bi
C:
	ig = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ih
	Fn9162(m, b+2320, b+624, 264544, 3134040)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto bj
bk:
	if ce == 0 {
		goto d
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = il
	eo = Fn10003(m, b+560)
	a = m.M
	if eo == 0 {
		goto d
	}
	goto bl
aK:
	D = base.I32_trunc_sat_f64_u(jZ)
	goto aL
w:
	is = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = it
	Fn9162(m, b+2320, b+528, 267904, 3134328)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aN
aO:
	if ci == 0 {
		goto b
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ix
	ex = Fn10003(m, b+464)
	a = m.M
	if ex == 0 {
		goto b
	}
	goto aP
aQ:
	F = base.I32_trunc_sat_f64_u(j1)
	goto aR
aU:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	H = eA
	goto aV
y:
	iC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iD
	Fn9162(m, b+2320, b+432, 277824, 3134544)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto aW
aX:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i0
	Fn10157(m, b+2320, b+384, 111680, 6200952)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i4
	Fn9870(m, b+2320, b+368, b+352, b+336)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i6
	goto a0
aY:
	I = Fn10049(m, ez, 72)
	a = m.M
	J = c + I
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I + 16
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iR
	Fn10109(m, I, bp, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(I)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iU
	Fn9301(m, b+2320, b+240, b+224)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iW
	goto aZ
a1:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	K = eK
	goto a2
z:
	ja = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jb
	Fn9162(m, b+2320, b+208, 264544, 3134400)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto a3
a4:
	if ct == 0 {
		goto b
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jf
	eO = Fn10003(m, b+144)
	a = m.M
	if eO == 0 {
		goto b
	}
	goto a5
aa:
	L = base.I32_trunc_sat_f64_u(j5)
	goto ab
o:
	jm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jn
	Fn9162(m, b+2320, b+112, 277856, 3134688)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto ad
ae:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(by)
	goto af
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, eC, nK int64
	var nL, nM, nN, eD, nO, nP, nQ, nR, nS, eE, nT, nU, nV, nW, nX, nY int64
	var bQ, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od int64
	var oe, eF, eG, of, og, oh, oi, oj, ok, aW, eH, ol, om, on, aX, eI int64
	var oo, op, aY, eJ, oq, or, os, ot, ou, aZ, eK, ov, ow, ox, eL, oy int64
	var oz, oA, oB, oC, eM, oD, oE, eN, oF, oG, oH, oI, eO, eP, eQ, eR int64
	var oJ, a0, oK, oL, oM, oN, eS, eT, eU, oO, bR, oP, oQ, eV, oR, oS int64
	var oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, eW int64
	var eX, o8, o9, pa, pb, pc, pd, pe, pf, a1, eY, pg, ph, pi, pj, pk int64
	var a2, eZ, pl, a3, pm, pn, po, pp, pq, pr, a4, e0, ps, pt, pu, pv int64
	var pw, a5, px, py, e1, e2, pz, pA, pB, pC, pD, pE, e3, e4, pF, pG int64
	var pH, pI, aA, bS, pJ, e5, e6, pK, pL, pM, pN, e7, e8, e9, pO, pP int64
	var pQ, pR, pS, pT, pU, pV, pW, pX, aB, fa, fb, fc, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, p6, p7, a6, p8, p9, qa, qb, qc, qd, fd, fe, qe int64
	var qf, qg, qh, aC, bT, qi, ff, fg, qj, qk, ql, qm, fh, fi, fj, qn int64
	var qo, aD, fk, fl, fm, qp, qq, qr, qs, a7, fn, qt, qu, qv, a8, fo int64
	var qw, qx, qy, a9, fp, qz, ba, fq, qA, qB, qC, bb, fr, qD, qE, qF int64
	var bc, fs, qG, bd, ft, qH, qI, qJ, be, fu, qK, qL, qM, bf, fv, qN int64
	var qO, qP, bg, fw, qQ int64
	var qR, b, c, g, bU, fx, fy, p, fz, qS, fA, fB, qT, fC, fD, bV int32
	var fE, fF, d, bh, qU, fG, qV, qW, fH, fI, fJ, fK, fL, y, fM, bW int32
	var fN, bX, fO, fP, fQ, bY, fR, fS, fT, fU, av, bZ, b0, h, qX, qY int32
	var qZ, fV, fW, fX, fY, fZ, b1, f0, f1, f2, q0, aI, aN, q1, q2, q3 int32
	var b2, q4, f3, b3, bi, q5, q6, f4, q7, q8, q9, ra, b4, f5, b5, rb int32
	var f6, f7, b6, bj, rc, rd, re, f8, rf, aJ, aO, rg, rh, ri, b7, rj int32
	var f9, b8, bk, rk, rl, ga, rm, rn, ro, rp, bl, e, b9, ca, I, rq int32
	var rr, rs, gb, gc, gd, ge, gf, cb, cc, gg, gh, gi, gj, cd, gk, gl int32
	var ce, cf, i, rt, ru, rv, gm, gn, gp, gq, gr, aP, cg, bm, gs, rw int32
	var rx, gt, ry, gu, gv, rz, rA, gw, gx, aw, J, ch, rB, gy, gz, ci int32
	var rC, gA, gB, cj, rD, gC, gD, ck, rE, gE, gF, cl, rF, gG, gH, cm int32
	var rG, gI, gJ, cn, rH, gK, gL, co, rI, gM, gN, gO, rJ, rK, cp, gP int32
	var gQ, rL, cq, gR, gS, gT, z, rM, rN, cr, rO, cs, rP, rQ, rR, gU int32
	var ct, rS, rT, aQ, gV, gW, rU, rV, rW, gX, gY, gZ, g0, g1, rX, g2 int32
	var g3, rY, cu, g4, g5, q, g6, rZ, g7, g8, r0, g9, ha, cv, hb, hc int32
	var j, bn, r1, hd, r2, r3, he, hf, r4, r5, r6, r7, r8, r9, A, hg int32
	var hh, C, hi, sa, hj, hk, sb, hl, hm, hn, ho, k, bo, sc, hp, sd int32
	var se, hq, hr, sf, hs, bp, sg, ht, sh, si, hu, hv, sj, sk, cw, hw int32
	var hx, D, hy, sl, hz, hA, sm, hB, hC, hD, hE, cx, f, bq, sn, hF int32
	var so, sp, hG, hH, hI, hJ, hK, hL, K, hM, hN, sq, sr, ss, br, st int32
	var su, hO, hP, sv, sw, hQ, sx, sy, aE, aF, sz, ax, hR, hS, hT, hU int32
	var cy, hV, hW, sA, sB, sC, aG, aR, hX, hY, E, hZ, sD, h0, h1, sE int32
	var h2, h3, h4, h5, cz, bs, sF, sG, sH, h6, cA, cB, h7, h8, h9, cC int32
	var cD, cE, ia, ib, ic, sI, cF, sJ, sK, sL, id, cG, sM, sN, aS, ie int32
	var ig, sO, sP, sQ, ih, ii, ij, ik, il, sR, im, in, sS, cH, io, ip int32
	var r, iq, sT, ir, is, sU, it, iu, cI, iv, iw, l, bt, sV, ix, sW int32
	var sX, iy, iz, sY, sZ, cJ, ay, aT, bu, iA, iB, s, iC, s0, iD, iE int32
	var s1, iF, iG, cK, iH, iI, t, bv, s2, iJ, s3, s4, iK, iL, s5, s6 int32
	var s7, cL, iM, iN, u, iO, s8, iP, iQ, s9, iR, iS, cM, iT, iU, v int32
	var bw, ta, iV, tb, tc, iW, iX, td, te, tf, tg, th, iY, ti, tj, tk int32
	var tl, iZ, i0, tm, bx, by, cN, i1, i2, i3, i4, cO, tn, to, tp, tq int32
	var cP, tr, ts, tt, i5, tu, cQ, i6, i7, w, i8, tv, i9, ja, tw, jb int32
	var jc, cR, jd, je, n, bz, tx, jf, ty, tz, jg, jh, ji, jj, jk, cS int32
	var tA, tB, tC, tD, cT, az, aU, jl, tE, tF, jm, tG, tH, tI, tJ, jn int32
	var jo, tK, bA, bB, cU, jp, jq, jr, js, cV, tL, tM, tN, cW, tO, tP int32
	var tQ, jt, cX, ju, jv, x, jw, tR, jx, jy, tS, jz, jA, cY, jB, jC int32
	var o, bC, tT, jD, tU, tV, jE, jF, jG, jH, jI, cZ, tW, tX, bD, tY int32
	var tZ, jJ, jK, t0, t1, c0, jL, jM, bE, t2, t3, jN, jO, t4, t5, c1 int32
	var jP, jQ, bF, t6, t7, jR, jS, t8, t9, ua, bG, ub, uc, jT, jU, ud int32
	var ue, c2, jV, jW, bH, uf, ug, jX, jY, uh, ui, c3, jZ, j0, bI, uj int32
	var uk, j1, j2, ul, um, un, bJ, uo, up, j3, j4, uq, ur, c4, j5, j6 int32
	var bK, us, ut, j7, j8, uu, uv, c5, j9, ka, bL, uw, ux, kb, kc, uy int32
	var uz, c6, kd, ke, bM, uA, uB, kf, kg, uC, uD, uE, uF int32
	var uG, kh, c7, L, ki, c8, kj, c9, da, uH, kk, N, kl, db, km, kn float64
	var dc, ko, kp, kq, kr, uI, dd, ks, O, kt, de, ku, kv, df, kw, kx float64
	var ky, uJ, kz, P, kA, dg, kB, kC, dh, kD, uK, kE, Q, kF, di, kG float64
	var kH, dj, kI, kJ, uL, F, kK, dk, kL, uM, aH, dl, kM, kN, aK, kO float64
	var kP, R, uN, uO, aL, uP, uQ, uR, kQ, dm, kR, aV, uS, kS, dn, S float64
	var kT, do, kU, dp, dq, uT, kV, T, kW, dr, kX, kY, kZ, k0, ds, uU float64
	var k1, dt, U, k2, du, k3, dv, dw, uV, k4, V, k5, dx, k6, k7, k8 float64
	var k9, dy, uW, la, W, lb, dz, lc, ld, le, lf, dA, uX, lg, dB, X float64
	var lh, dC, li, dD, dE, uY, lj, Y, lk, dF, ll, lm, bN, ln, dG, lo float64
	var lp, lq, lr, Z, ls, dH, lt, lu, lv, lw, dI, uZ, u0, u1, u2, u3 float64
	var u4, u5, u6, lx, dJ, aa, ly, dK, lz, dL, dM, u7, lA, u8, aM, u9 float64
	var va, vb, lB, dN, lC, vc, lD, dO, ab, lE, dP, lF, dQ, dR, vd, lG float64
	var ac, lH, dS, lI, lJ, lK, lL, dT, ve, lM, dU, ad, lN, dV, lO, dW float64
	var dX, vf, lP, ae, lQ, dY, lR, lS, lT, lU, dZ, vg, lV, d0, af, lW float64
	var d1, lX, d2, d3, vh, lY, ag, lZ, d4, l5, l6, l7, l8, d5, vi, bO float64
	var G, l9, vj, ma, d6, ah, mb, d7, mc, d8, d9, vk, md, ai, me, ea float64
	var mf, mg, eb, mh, vl, vm, bP, H, mi, vn, vo, mj, vp, mk, ec, aj float64
	var ml, ed, mm, ee, ef, vq, mn, ak, mo, eg, mp, mq, eh, mr, ms, al float64
	var mt, ei, mu, mv, mw, mx, ej, my, mz, am, mA, ek, mB, mC, mD, mE float64
	var el, mF, mG, an, mH, em, mI, mJ, mK, mL, en, mM, ao, mN, eo, mO float64
	var mP, mQ, mR, ep, mS, mT, ap, mU, eq, mV, mW, mX, mY, er, mZ, m0 float64
	var aq, m1, es, m2, m3, m4, m5, et, m6, ar, m7, eu, m8, m9, na, nb float64
	var ev, nc, nd, as, ne, ew, nf, ng, nh, ni, ex, nj, nk, at, nl, ey float64
	var nm, nn, no, np, ez, nq, nr, au, ns, eA, nt, nu, nv, nw, eB float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qS, qU, qX, q2, q7, ra, rh, rm, rp, rq, rt, rZ, r1, sa, sc, sg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sl, sn, su, sD, sT, sV, s0, s2, s8, ta, tv, tx, tR, tT, tZ, t3
	_, _, _, _, _, _, _, _ = t7, uc, ug, uk, up, ut, ux, uB
	B = 0
	qR = m.G0
	b = qR - 1744
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = B
	nx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ny
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c + l2
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if l3 <= bU {
		d = bU
		goto f
	}
	uG = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	fx = base.I32_trunc_sat_f64_u(uG)
	fy = c + fx
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1688)))
	p = bU
bQ:
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if nz != 195 {
		goto bR
	}
	if -1 < p {
		goto bS
	}
bR:
	c7 = base.F64_convert_i32_s(fz)
bT:
	L = base.F64_convert_i32_s(p)
	qS = base.B2i32(p < 0)
	if p < 0 {
		goto Y
	}
	if base.F64_gt(c7, L) == 0 {
		goto Y
	}
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) != 0 {
		c9 = L
		goto Z
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		fA = 0
		goto bU
	}
	ki = float64(4.294967296e+09)
	c8 = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), ki)), L)
	if base.F64_lt(c8, float64(0)) != 0 {
		goto bV
	}
	kj = c8
bW:
	fA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kj))
bU:
	c9 = base.F64_convert_i32_s(fA)
Z:
	fB = c + base.I32_trunc_sat_f64_u(base.F64_add(c9, base.F64_convert_i32_u(fx)))
bX:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+4)))
	bV = qT
bY:
	if 32 < bV {
		d = p
		goto f
	}
	fE = bV + -9
	if 23 < uint32(fE) {
		d = p
		goto f
	}
	if int32(1)<<(uint(fE)%32)&8388627 == 0 {
		d = p
		goto f
	}
	fF = p + 1
	if l3 != fF {
		p = fF
		goto bQ
	}
bZ:
	Fn10017(m, 44, 53672)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l3 <= d {
		goto bZ
	}
	uH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = base.I32_trunc_sat_f64_u(uH)
	qU = base.B2i32(d < 0)
	if d < 0 {
		goto s
	}
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if nA != 195 {
		goto s
	}
	fG = c + bh
	qV = *(*int32)(unsafe.Add(a, uint32(fG)))
	if qV <= d {
		goto s
	}
	fK = fG + d
b0:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(fL)
	y = fL
b1:
	if 109 < y {
		goto b2
	}
	if y == 34 {
		goto b3
	}
	if y == 91 {
		goto b4
	}
	if y != 102 {
		goto aa
	}
	fM = d + 5
	if l3 < fM {
		goto e
	}
	bW = d + 1
	kp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -1 {
		goto b5
	}
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if nB == 195 {
		goto b6
	}
b5:
	bJ = base.I32_trunc_sat_f64_u(kp)
b7:
	uo = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	m6 = base.F64_convert_i32_s(uo)
	ar = base.F64_convert_i32_s(bW)
	up = base.B2i32(d < -1)
	if d < -1 {
		goto ab
	}
	if base.F64_lt(ar, m6) == 0 {
		goto ab
	}
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) != 0 {
		m9 = ar
		goto b8
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		j3 = 0
		goto b9
	}
	m7 = float64(4.294967296e+09)
	eu = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), m7)), ar)
	if base.F64_lt(eu, float64(0)) != 0 {
		goto ca
	}
	m8 = eu
cb:
	j3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m8))
b9:
	m9 = base.F64_convert_i32_s(j3)
b8:
	nb = base.F64_add(m9, base.F64_convert_i32_u(bJ))
cc:
	j4 = c + base.I32_trunc_sat_f64_u(nb)
cd:
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+4)))
	ev = base.F64_convert_i32_u(uq)
ac:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	ft = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bd
	qH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ft
	ur = Fn10151(m, b+528, b+512)
	a = m.M
	switch ur {
	case 0, 2:
		goto e
	default:
	}
	c4 = d + 2
	nc = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -2 {
		goto ce
	}
	qI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qI == 195 {
		goto cf
	}
ce:
	bK = base.I32_trunc_sat_f64_u(nc)
cg:
	us = *(*int32)(unsafe.Add(a, uint32(c+bK)))
	nd = base.F64_convert_i32_s(us)
	as = base.F64_convert_i32_s(c4)
	ut = base.B2i32(d < -2)
	if d < -2 {
		goto ad
	}
	if base.F64_lt(as, nd) == 0 {
		goto ad
	}
	if base.F64_lt(base.F64_abs(as), float64(9.223372036854776e+18)) != 0 {
		ng = as
		goto ch
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		j7 = 0
		goto ci
	}
	ne = float64(4.294967296e+09)
	ew = base.F64_copysign(base.F64_sub(as, base.F64_mul(base.F64_trunc(base.F64_mul(as, float64(2.3283064365386963e-10))), ne)), as)
	if base.F64_lt(ew, float64(0)) != 0 {
		goto cj
	}
	nf = ew
ck:
	j7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nf))
ci:
	ng = base.F64_convert_i32_s(j7)
ch:
	ni = base.F64_add(ng, base.F64_convert_i32_u(bK))
cl:
	j8 = c + base.I32_trunc_sat_f64_u(ni)
cm:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+4)))
	ex = base.F64_convert_i32_u(uu)
ae:
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	fu = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = be
	qK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fu
	uv = Fn10151(m, b+496, b+480)
	a = m.M
	switch uv {
	case 0, 2:
		goto e
	default:
	}
	c5 = d + 3
	nj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -3 {
		goto cn
	}
	qL = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qL == 195 {
		goto co
	}
cn:
	bL = base.I32_trunc_sat_f64_u(nj)
cp:
	uw = *(*int32)(unsafe.Add(a, uint32(c+bL)))
	nk = base.F64_convert_i32_s(uw)
	at = base.F64_convert_i32_s(c5)
	ux = base.B2i32(d < -3)
	if d < -3 {
		goto af
	}
	if base.F64_lt(at, nk) == 0 {
		goto af
	}
	if base.F64_lt(base.F64_abs(at), float64(9.223372036854776e+18)) != 0 {
		nn = at
		goto cq
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(at)&9223372036854775807 {
		kb = 0
		goto cr
	}
	nl = float64(4.294967296e+09)
	ey = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), nl)), at)
	if base.F64_lt(ey, float64(0)) != 0 {
		goto cs
	}
	nm = ey
ct:
	kb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nm))
cr:
	nn = base.F64_convert_i32_s(kb)
cq:
	np = base.F64_add(nn, base.F64_convert_i32_u(bL))
cu:
	kc = c + base.I32_trunc_sat_f64_u(np)
cv:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+4)))
	ez = base.F64_convert_i32_u(uy)
ag:
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	fv = 4637792822517301248
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bf
	qN = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fv
	uz = Fn10151(m, b+464, b+448)
	a = m.M
	switch uz {
	case 0, 2:
		goto e
	default:
	}
	c6 = d + 4
	nq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -4 {
		goto cw
	}
	qO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qO == 195 {
		goto cx
	}
cw:
	bM = base.I32_trunc_sat_f64_u(nq)
cy:
	uA = *(*int32)(unsafe.Add(a, uint32(c+bM)))
	nr = base.F64_convert_i32_s(uA)
	au = base.F64_convert_i32_s(c6)
	uB = base.B2i32(d < -4)
	if d < -4 {
		goto ah
	}
	if base.F64_lt(au, nr) == 0 {
		goto ah
	}
	if base.F64_lt(base.F64_abs(au), float64(9.223372036854776e+18)) != 0 {
		nu = au
		goto cz
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		kf = 0
		goto cA
	}
	ns = float64(4.294967296e+09)
	eA = base.F64_copysign(base.F64_sub(au, base.F64_mul(base.F64_trunc(base.F64_mul(au, float64(2.3283064365386963e-10))), ns)), au)
	if base.F64_lt(eA, float64(0)) != 0 {
		goto cB
	}
	nt = eA
cC:
	kf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nt))
cA:
	nu = base.F64_convert_i32_s(kf)
cz:
	nw = base.F64_add(nu, base.F64_convert_i32_u(bM))
cD:
	kg = c + base.I32_trunc_sat_f64_u(nw)
cE:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+4)))
	eB = base.F64_convert_i32_u(uC)
ai:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	fw = 4636807660098813952
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bg
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fw
	uD = Fn10151(m, b+432, b+416)
	a = m.M
	switch uD {
	case 0, 2:
		goto e
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = fM
b:
	m.G0 = b + 1744
	return
aj:
	da = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(da, float64(0)) != 0 {
		goto cF
	}
	fC = 2147483647
cG:
	if base.F64_ne(da, da) != 0 {
		goto cH
	}
	fD = fC
cI:
	bV = fD
	goto bY
bS:
	kh = base.F64_convert_i32_s(fz)
	if base.F64_lt(base.F64_convert_i32_u(p), kh) == 0 {
		c7 = kh
		goto bT
	}
	fB = fy + p
	goto bX
Y:
	if p < 0 {
		goto aj
	}
	if base.F64_le(c7, L) != 0 {
		goto aj
	}
	c9 = L
	goto Z
bV:
	kj = base.F64_add(c8, ki)
	goto bW
cF:
	fC = -2147483648
	goto cG
cH:
	fD = 0
	goto cI
s:
	qW = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	kk = base.F64_convert_i32_s(qW)
	N = base.F64_convert_i32_s(d)
	if d < 0 {
		goto ak
	}
	if base.F64_lt(N, kk) == 0 {
		goto ak
	}
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) != 0 {
		kn = N
		goto cJ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		fH = 0
		goto cK
	}
	kl = float64(4.294967296e+09)
	db = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), kl)), N)
	if base.F64_lt(db, float64(0)) != 0 {
		goto cL
	}
	km = db
cM:
	fH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(km))
cK:
	kn = base.F64_convert_i32_s(fH)
cJ:
	ko = base.F64_add(kn, base.F64_convert_i32_u(bh))
cN:
	fK = c + base.I32_trunc_sat_f64_u(ko)
	goto b0
ak:
	if d < 0 {
		goto cO
	}
	if base.F64_ge(N, kk) == 0 {
		goto cP
	}
cO:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	dc = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dc, float64(0)) != 0 {
		goto cQ
	}
	fI = 2147483647
cR:
	if base.F64_ne(dc, dc) != 0 {
		goto cS
	}
	fJ = fI
cT:
	y = fJ
	goto b1
cL:
	km = base.F64_add(db, kl)
	goto cM
cP:
	ko = base.F64_add(N, base.F64_convert_i32_u(bh))
	goto cN
cQ:
	fI = -2147483648
	goto cR
cS:
	fJ = 0
	goto cT
e:
	Fn10017(m, 44, 53704)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	goto b
g:
	Fn10017(m, 44, 53704)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	fq = 4637933560005656576
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ba
	qA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fq
	ue = Fn10151(m, b+304, b+288)
	a = m.M
	switch ue {
	case 0, 2:
		goto g
	default:
	}
	c2 = d + 2
	mS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -2 {
		goto cV
	}
	qB = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qB == 195 {
		goto cW
	}
cV:
	bH = base.I32_trunc_sat_f64_u(mS)
cX:
	uf = *(*int32)(unsafe.Add(a, uint32(c+bH)))
	mT = base.F64_convert_i32_s(uf)
	ap = base.F64_convert_i32_s(c2)
	ug = base.B2i32(d < -2)
	if d < -2 {
		goto al
	}
	if base.F64_lt(ap, mT) == 0 {
		goto al
	}
	if base.F64_lt(base.F64_abs(ap), float64(9.223372036854776e+18)) != 0 {
		mW = ap
		goto cY
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ap)&9223372036854775807 {
		jX = 0
		goto cZ
	}
	mU = float64(4.294967296e+09)
	eq = base.F64_copysign(base.F64_sub(ap, base.F64_mul(base.F64_trunc(base.F64_mul(ap, float64(2.3283064365386963e-10))), mU)), ap)
	if base.F64_lt(eq, float64(0)) != 0 {
		goto c0
	}
	mV = eq
c1:
	jX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mV))
cZ:
	mW = base.F64_convert_i32_s(jX)
cY:
	mY = base.F64_add(mW, base.F64_convert_i32_u(bH))
c2:
	jY = c + base.I32_trunc_sat_f64_u(mY)
c3:
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+4)))
	er = base.F64_convert_i32_u(uh)
am:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	fr = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	qD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fr
	ui = Fn10151(m, b+272, b+256)
	a = m.M
	switch ui {
	case 0, 2:
		goto g
	default:
	}
	c3 = d + 3
	mZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -3 {
		goto c4
	}
	qE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qE == 195 {
		goto c5
	}
c4:
	bI = base.I32_trunc_sat_f64_u(mZ)
c6:
	uj = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	m0 = base.F64_convert_i32_s(uj)
	aq = base.F64_convert_i32_s(c3)
	uk = base.B2i32(d < -3)
	if d < -3 {
		goto an
	}
	if base.F64_lt(aq, m0) == 0 {
		goto an
	}
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) != 0 {
		m3 = aq
		goto c7
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		j1 = 0
		goto c8
	}
	m1 = float64(4.294967296e+09)
	es = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), m1)), aq)
	if base.F64_lt(es, float64(0)) != 0 {
		goto c9
	}
	m2 = es
da:
	j1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m2))
c8:
	m3 = base.F64_convert_i32_s(j1)
c7:
	m5 = base.F64_add(m3, base.F64_convert_i32_u(bI))
db:
	j2 = c + base.I32_trunc_sat_f64_u(m5)
dc:
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+4)))
	et = base.F64_convert_i32_u(ul)
ao:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	fs = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bc
	qG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fs
	um = Fn10151(m, b+240, b+224)
	a = m.M
	switch um {
	case 0, 2:
		goto g
	default:
		goto cU
	}
ap:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+4)))
	ep = base.F64_convert_i32_u(ud)
	goto t
aq:
	ub = *(*int32)(unsafe.Add(a, uint32(c+bG)))
	mM = base.F64_convert_i32_s(ub)
	ao = base.F64_convert_i32_s(bX)
	uc = base.B2i32(d < -1)
	if d < -1 {
		goto ar
	}
	if base.F64_lt(ao, mM) == 0 {
		goto ar
	}
	if base.F64_lt(base.F64_abs(ao), float64(9.223372036854776e+18)) != 0 {
		mP = ao
		goto dd
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ao)&9223372036854775807 {
		jT = 0
		goto de
	}
	mN = float64(4.294967296e+09)
	eo = base.F64_copysign(base.F64_sub(ao, base.F64_mul(base.F64_trunc(base.F64_mul(ao, float64(2.3283064365386963e-10))), mN)), ao)
	if base.F64_lt(eo, float64(0)) != 0 {
		goto df
	}
	mO = eo
dg:
	jT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mO))
de:
	mP = base.F64_convert_i32_s(jT)
dd:
	mR = base.F64_add(mP, base.F64_convert_i32_u(bG))
dh:
	jU = c + base.I32_trunc_sat_f64_u(mR)
	goto ap
h:
	Fn10017(m, 44, 53704)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	fn = 4637722453773123584
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a7
	qt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fn
	t1 = Fn10151(m, b+400, b+384)
	a = m.M
	switch t1 {
	case 0, 2:
		goto h
	default:
	}
	c0 = d + 2
	my = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -2 {
		goto di
	}
	qu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qu == 195 {
		goto dj
	}
di:
	bE = base.I32_trunc_sat_f64_u(my)
dk:
	t2 = *(*int32)(unsafe.Add(a, uint32(c+bE)))
	mz = base.F64_convert_i32_s(t2)
	am = base.F64_convert_i32_s(c0)
	t3 = base.B2i32(d < -2)
	if d < -2 {
		goto as
	}
	if base.F64_lt(am, mz) == 0 {
		goto as
	}
	if base.F64_lt(base.F64_abs(am), float64(9.223372036854776e+18)) != 0 {
		mC = am
		goto dl
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(am)&9223372036854775807 {
		jN = 0
		goto dm
	}
	mA = float64(4.294967296e+09)
	ek = base.F64_copysign(base.F64_sub(am, base.F64_mul(base.F64_trunc(base.F64_mul(am, float64(2.3283064365386963e-10))), mA)), am)
	if base.F64_lt(ek, float64(0)) != 0 {
		goto dn
	}
	mB = ek
do:
	jN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mB))
dm:
	mC = base.F64_convert_i32_s(jN)
dl:
	mE = base.F64_add(mC, base.F64_convert_i32_u(bE))
dp:
	jO = c + base.I32_trunc_sat_f64_u(mE)
dq:
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+4)))
	el = base.F64_convert_i32_u(t4)
at:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	fo = 4637933560005656576
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a8
	qw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fo
	t5 = Fn10151(m, b+368, b+352)
	a = m.M
	switch t5 {
	case 0, 2:
		goto h
	default:
	}
	c1 = d + 3
	mF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -3 {
		goto dr
	}
	qx = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qx == 195 {
		goto ds
	}
dr:
	bF = base.I32_trunc_sat_f64_u(mF)
dt:
	t6 = *(*int32)(unsafe.Add(a, uint32(c+bF)))
	mG = base.F64_convert_i32_s(t6)
	an = base.F64_convert_i32_s(c1)
	t7 = base.B2i32(d < -3)
	if d < -3 {
		goto au
	}
	if base.F64_lt(an, mG) == 0 {
		goto au
	}
	if base.F64_lt(base.F64_abs(an), float64(9.223372036854776e+18)) != 0 {
		mJ = an
		goto du
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(an)&9223372036854775807 {
		jR = 0
		goto dv
	}
	mH = float64(4.294967296e+09)
	em = base.F64_copysign(base.F64_sub(an, base.F64_mul(base.F64_trunc(base.F64_mul(an, float64(2.3283064365386963e-10))), mH)), an)
	if base.F64_lt(em, float64(0)) != 0 {
		goto dw
	}
	mI = em
dx:
	jR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mI))
dv:
	mJ = base.F64_convert_i32_s(jR)
du:
	mL = base.F64_add(mJ, base.F64_convert_i32_u(bF))
dy:
	jS = c + base.I32_trunc_sat_f64_u(mL)
dz:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+4)))
	en = base.F64_convert_i32_u(t8)
av:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	fp = 4636807660098813952
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a9
	qz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fp
	t9 = Fn10151(m, b+336, b+320)
	a = m.M
	switch t9 {
	case 0, 2:
		goto h
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(g))) = fQ
	goto b
aw:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+4)))
	ej = base.F64_convert_i32_u(t0)
	goto u
ax:
	tY = *(*int32)(unsafe.Add(a, uint32(c+bD)))
	ms = base.F64_convert_i32_s(tY)
	al = base.F64_convert_i32_s(bY)
	tZ = base.B2i32(d < -1)
	if d < -1 {
		goto ay
	}
	if base.F64_lt(al, ms) == 0 {
		goto ay
	}
	if base.F64_lt(base.F64_abs(al), float64(9.223372036854776e+18)) != 0 {
		mv = al
		goto dA
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(al)&9223372036854775807 {
		jJ = 0
		goto dB
	}
	mt = float64(4.294967296e+09)
	ei = base.F64_copysign(base.F64_sub(al, base.F64_mul(base.F64_trunc(base.F64_mul(al, float64(2.3283064365386963e-10))), mt)), al)
	if base.F64_lt(ei, float64(0)) != 0 {
		goto dC
	}
	mu = ei
dD:
	jJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mu))
dB:
	mv = base.F64_convert_i32_s(jJ)
dA:
	mx = base.F64_add(mv, base.F64_convert_i32_u(bD))
dE:
	jK = c + base.I32_trunc_sat_f64_u(mx)
	goto aw
v:
	az = c + cr
	aU = base.I32_wrap_i64(bQ)
	jl = cT
dF:
	*(*int32)(unsafe.Add(a, uint32(g))) = jl
	if base.B2i32(bQ != 0)|base.B2i32(cr != 0) != 0 {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = aV
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a6
	p8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	Fn8825(m, b+1664, b+736, l2, l3, b+720)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	qa = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qb
	vl = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	Fn10120(m, b+1728, base.I32_trunc_sat_f64_u(vl), b+704)
	a = m.M
dH:
	qp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qq
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if l3 <= cX {
		o = cX
		goto i
	}
	vp = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ju = base.I32_trunc_sat_f64_u(vp)
	jv = c + ju
	qr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1688)))
	x = cX
dI:
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	if qr != 195 {
		goto dJ
	}
	if -1 < x {
		goto dK
	}
dJ:
	ec = base.F64_convert_i32_s(jw)
dL:
	aj = base.F64_convert_i32_s(x)
	tR = base.B2i32(x < 0)
	if x < 0 {
		goto az
	}
	if base.F64_gt(ec, aj) == 0 {
		goto az
	}
	if base.F64_lt(base.F64_abs(aj), float64(9.223372036854776e+18)) != 0 {
		ee = aj
		goto aA
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(aj)&9223372036854775807 {
		jx = 0
		goto dM
	}
	ml = float64(4.294967296e+09)
	ed = base.F64_copysign(base.F64_sub(aj, base.F64_mul(base.F64_trunc(base.F64_mul(aj, float64(2.3283064365386963e-10))), ml)), aj)
	if base.F64_lt(ed, float64(0)) != 0 {
		goto dN
	}
	mm = ed
dO:
	jx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mm))
dM:
	ee = base.F64_convert_i32_s(jx)
aA:
	jy = c + base.I32_trunc_sat_f64_u(base.F64_add(ee, base.F64_convert_i32_u(ju)))
dP:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+4)))
	cY = tS
dQ:
	if 32 < cY {
		o = x
		goto i
	}
	jB = cY + -9
	if 23 < uint32(jB) {
		o = x
		goto i
	}
	if int32(1)<<(uint(jB)%32)&8388627 == 0 {
		o = x
		goto i
	}
	jC = x + 1
	if l3 != jC {
		x = jC
		goto dI
	}
dR:
	Fn10017(m, 44, 53936)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	cA = Fn10049(m, h6, 7)
	a = m.M
	cB = c + cA
	*(*int64)(unsafe.Add(a, uint32(cB))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = 0
	h7 = cA + 16
	h8 = 2147483647
	if uint32(h7) < uint32(h8) {
		goto dT
	}
	h9 = h8
dU:
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = h9
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(cA)
	eU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eU
	oO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oO
	u7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cC = base.I32_trunc_sat_f64_u(u7)
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bR != 0 {
		goto dV
	}
	if cC == 0 {
		goto j
	}
dV:
	oP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 0
	cD = Fn10049(m, h6, 7)
	a = m.M
	cE = c + cD
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cE))) = 281474976841728
	ia = cD + 16
	ib = 2147483647
	if uint32(ia) < uint32(ib) {
		goto dW
	}
	ic = ib
dX:
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = ic
	lA = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = lA
	eV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eV
	oR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = oT
	Fn9306(m, b+1712, b+1376, b+1360)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = lA
	cF = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cF == 72 {
		goto dY
	}
	if cF == 81 {
		goto dZ
	}
	if cF != 0 {
		goto d0
	}
	Fn10017(m, 42, 66080)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	r9 = base.B2i32(y == 45)
	if y == 45 {
		goto d1
	}
	if uint32(y+-58) < 4294967286 {
		goto d2
	}
d1:
	A = d + r9
	if l3 <= A {
		goto w
	}
	uU = *(*float64)(unsafe.Add(a, uint32(l1)))
	hg = base.I32_trunc_sat_f64_u(uU)
	hh = c + hg
	om = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	C = A
d3:
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if om != 195 {
		goto d4
	}
	if -1 < C {
		goto d5
	}
d4:
	dt = base.F64_convert_i32_s(hi)
d6:
	U = base.F64_convert_i32_s(C)
	sa = base.B2i32(C < 0)
	if C < 0 {
		goto aB
	}
	if base.F64_gt(dt, U) == 0 {
		goto aB
	}
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) != 0 {
		dv = U
		goto aC
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		hj = 0
		goto d7
	}
	k2 = float64(4.294967296e+09)
	du = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), k2)), U)
	if base.F64_lt(du, float64(0)) != 0 {
		goto d8
	}
	k3 = du
d9:
	hj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k3))
d7:
	dv = base.F64_convert_i32_s(hj)
aC:
	hk = c + base.I32_trunc_sat_f64_u(base.F64_add(dv, base.F64_convert_i32_u(hg)))
ea:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+4)))
	hn = sb
eb:
	if uint32(hn+-58) < 4294967286 {
		k = C
		goto ec
	}
	ho = C + 1
	if l3 != ho {
		C = ho
		goto d3
	}
	k = l3
ec:
	if k == A {
		goto w
	}
	uV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = base.I32_trunc_sat_f64_u(uV)
	sc = base.B2i32(A < 0)
	if A < 0 {
		goto x
	}
	on = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if on != 195 {
		goto x
	}
	hp = c + bo
	sd = *(*int32)(unsafe.Add(a, uint32(hp)))
	if sd <= A {
		goto x
	}
	hr = hp + A
ed:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+4)))
	dy = base.F64_convert_i32_u(sf)
aD:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	eI = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aX
	oo = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eI
	hs = Fn10151(m, b+208, b+192)
	a = m.M
	if hs == 2 {
		goto aE
	}
	if hs == 0 {
		goto aE
	}
	if A+1 < k {
		goto w
	}
aE:
	if l3 <= k {
		f = k
		goto aF
	}
	uW = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = base.I32_trunc_sat_f64_u(uW)
	sg = base.B2i32(k < 0)
	if k < 0 {
		goto y
	}
	op = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if op != 195 {
		goto y
	}
	ht = c + bp
	sh = *(*int32)(unsafe.Add(a, uint32(ht)))
	if sh <= k {
		goto y
	}
	hv = ht + k
ee:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+4)))
	dA = base.F64_convert_i32_u(sj)
aG:
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	eJ = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aY
	oq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eJ
	sk = Fn10151(m, b+176, b+160)
	a = m.M
	switch sk {
	case 0, 2:
		f = k
		goto aF
	default:
	}
	cw = k + 1
	if l3 <= cw {
		goto aH
	}
	uX = *(*float64)(unsafe.Add(a, uint32(l1)))
	hw = base.I32_trunc_sat_f64_u(uX)
	hx = c + hw
	or = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	D = cw
ef:
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	if or != 195 {
		goto eg
	}
	if -1 < D {
		goto eh
	}
eg:
	dB = base.F64_convert_i32_s(hy)
ei:
	X = base.F64_convert_i32_s(D)
	sl = base.B2i32(D < 0)
	if D < 0 {
		goto aI
	}
	if base.F64_gt(dB, X) == 0 {
		goto aI
	}
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) != 0 {
		dD = X
		goto aJ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		hz = 0
		goto ej
	}
	lh = float64(4.294967296e+09)
	dC = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), lh)), X)
	if base.F64_lt(dC, float64(0)) != 0 {
		goto ek
	}
	li = dC
el:
	hz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(li))
ej:
	dD = base.F64_convert_i32_s(hz)
aJ:
	hA = c + base.I32_trunc_sat_f64_u(base.F64_add(dD, base.F64_convert_i32_u(hw)))
em:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+4)))
	hD = sm
en:
	if uint32(hD+-58) < 4294967286 {
		cx = D
		goto eo
	}
	hE = D + 1
	if l3 != hE {
		D = hE
		goto ef
	}
	cx = l3
eo:
	if cx == cw {
		goto aH
	}
	f = cx
aF:
	if l3 <= f {
		bs = f
		goto aK
	}
	uY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = base.I32_trunc_sat_f64_u(uY)
	sn = base.B2i32(f < 0)
	if f < 0 {
		goto z
	}
	os = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if os != 195 {
		goto z
	}
	hF = c + bq
	so = *(*int32)(unsafe.Add(a, uint32(hF)))
	if so <= f {
		goto z
	}
	hI = hF + f
ep:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(hJ)
	hK = hJ
eq:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	hL = hK | 32
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_s(hL)
	if hL != 101 {
		bs = f
		goto aK
	}
	K = f + 1
	if l3 <= K {
		aR = K
		goto aL
	}
	lq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if f < -1 {
		goto er
	}
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ot == 195 {
		goto es
	}
er:
	br = base.I32_trunc_sat_f64_u(lq)
et:
	st = *(*int32)(unsafe.Add(a, uint32(c+br)))
	lr = base.F64_convert_i32_s(st)
	Z = base.F64_convert_i32_s(K)
	su = base.B2i32(f < -1)
	if f < -1 {
		goto aM
	}
	if base.F64_lt(Z, lr) == 0 {
		goto aM
	}
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) != 0 {
		lu = Z
		goto eu
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		hO = 0
		goto ev
	}
	ls = float64(4.294967296e+09)
	dH = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), ls)), Z)
	if base.F64_lt(dH, float64(0)) != 0 {
		goto ew
	}
	lt = dH
ex:
	hO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lt))
ev:
	lu = base.F64_convert_i32_s(hO)
eu:
	lw = base.F64_add(lu, base.F64_convert_i32_u(br))
ey:
	hP = c + base.I32_trunc_sat_f64_u(lw)
ez:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+4)))
	dI = base.F64_convert_i32_u(sv)
aN:
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	eK = 4631248529308778496
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aZ
	ov = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eK
	sw = Fn10151(m, b+144, b+128)
	a = m.M
	switch sw {
	case 0, 2:
		goto eA
	default:
	}
eB:
	aR = f + 2
aL:
	if l3 <= aR {
		goto aO
	}
	u6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	hX = base.I32_trunc_sat_f64_u(u6)
	hY = c + hX
	oJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	E = aR
eC:
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if oJ != 195 {
		goto eD
	}
	if -1 < E {
		goto eE
	}
eD:
	dJ = base.F64_convert_i32_s(hZ)
eF:
	aa = base.F64_convert_i32_s(E)
	sD = base.B2i32(E < 0)
	if E < 0 {
		goto aP
	}
	if base.F64_gt(dJ, aa) == 0 {
		goto aP
	}
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) != 0 {
		dL = aa
		goto aQ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		h0 = 0
		goto eG
	}
	ly = float64(4.294967296e+09)
	dK = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), ly)), aa)
	if base.F64_lt(dK, float64(0)) != 0 {
		goto eH
	}
	lz = dK
eI:
	h0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lz))
eG:
	dL = base.F64_convert_i32_s(h0)
aQ:
	h1 = c + base.I32_trunc_sat_f64_u(base.F64_add(dL, base.F64_convert_i32_u(hX)))
eJ:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+4)))
	h4 = sE
eK:
	if uint32(h4+-58) < 4294967286 {
		cz = E
		goto eL
	}
	h5 = E + 1
	if l3 != h5 {
		E = h5
		goto eC
	}
	cz = l3
eL:
	if cz == aR {
		goto aO
	}
	bs = cz
aK:
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_s(bs)
	oK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	oL = *(*int64)(unsafe.Add(a, uint32(l1)))
	oM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	oN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oK
	Fn9528(m, b+1728, b+48, b+32, b+16)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eT
	*(*int64)(unsafe.Add(a, uint32(b))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	Fn9638(m, l0, b)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto b
eM:
	Fn10017(m, 44, 53752)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	Fn10017(m, 44, 53728)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	Fn10017(m, 44, 53752)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	rN = Fn10106(m, 0, 4)
	a = m.M
	uN = *(*float64)(unsafe.Add(a, uint32(l4)))
	cr = base.I32_trunc_sat_f64_u(uN)
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bQ != 0 {
		goto eP
	}
	if cr == 0 {
		goto k
	}
eP:
	nZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = n0
	rO = Fn10106(m, 0, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(rO)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cs == 72 {
		goto eQ
	}
	if cs == 81 {
		goto eR
	}
	if cs != 0 {
		goto eS
	}
	Fn10017(m, 42, 66080)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	av = d + 1
	if l3 <= av {
		goto aR
	}
	uI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = base.I32_trunc_sat_f64_u(uI)
	b0 = c + bZ
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	h = av
	dd = float64(0)
eT:
	qX = base.B2i32(h < 0)
	if h < 0 {
		goto A
	}
	if nH != 195 {
		goto A
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if qY <= h {
		goto A
	}
	fY = b0 + h
eU:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(fZ)
	b1 = fZ
eV:
	if b1 == 92 {
		goto eW
	}
	if b1 != 34 {
		b4 = h
		kx = dd
		goto aS
	}
	f0 = h - av
	f1 = f0 + 6
	if uint32(f1) < 8193 {
		goto eX
	}
	f2 = 195
	q0 = m.G0
	aI = q0 - 32
	m.G0 = aI
	aN = f1
aT:
	q1 = *(*int32)(unsafe.Add(a, _consts[55]))
	if q1 != 0 {
		goto eY
	}
	Fn10023(m)
	a = m.M
	goto aT
b6:
	fT = base.I32_trunc_sat_f64_u(kp)
	fU = c + fT
	nG = int64(*(*int32)(unsafe.Add(a, uint32(fU))))
	if nG <= base.I64_extend_i32_u(bW) {
		bJ = fT
		goto b7
	}
	j4 = fU + bW
	goto cd
b2:
	if y == 123 {
		goto dS
	}
	if y == 116 {
		goto eZ
	}
	if y != 110 {
		goto aa
	}
	fN = d + 4
	if l3 < fN {
		goto g
	}
	bX = d + 1
	kq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -1 {
		goto e0
	}
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if nC == 195 {
		goto e1
	}
e0:
	bG = base.I32_trunc_sat_f64_u(kq)
	goto aq
eZ:
	fQ = d + 4
	if l3 < fQ {
		goto h
	}
	bY = d + 1
	kr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d < -1 {
		goto e2
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if nE == 195 {
		goto e3
	}
e2:
	bD = base.I32_trunc_sat_f64_u(kr)
	goto ax
e1:
	fO = base.I32_trunc_sat_f64_u(kq)
	fP = c + fO
	nD = int64(*(*int32)(unsafe.Add(a, uint32(fP))))
	if nD <= base.I64_extend_i32_u(bX) {
		bG = fO
		goto aq
	}
	jU = fP + bX
	goto ap
e3:
	fR = base.I32_trunc_sat_f64_u(kr)
	fS = c + fR
	nF = int64(*(*int32)(unsafe.Add(a, uint32(fS))))
	if nF <= base.I64_extend_i32_u(bY) {
		bD = fR
		goto ax
	}
	jK = fS + bY
	goto aw
B:
	e = c + bl
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ky = base.F64_convert_i32_u(bl)
	if base.F64_ne(dd, float64(0)) != 0 {
		goto e4
	}
	if h <= av {
		cd = av
		goto e5
	}
	uJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	b9 = base.I32_trunc_sat_f64_u(uJ)
	ca = c + b9
	nQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	I = av
e6:
	rq = base.B2i32(I < 0)
	if I < 0 {
		goto C
	}
	if nQ != 195 {
		goto C
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ca)))
	if rr <= I {
		goto C
	}
	ge = ca + I
e7:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(gf)
	cb = gf
e8:
	if uint32(cb) <= 31 {
		goto eM
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+cc)+4)) = uint8(cb)
	gg = -1
	if gg < cc {
		goto e9
	}
	gh = gg
fa:
	gi = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = gh + gi
	gj = I + gi
	if h != gj {
		I = gj
		goto e6
	}
	cd = h
e5:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = ky
	gk = cd + 1
	if gk < cd {
		goto fb
	}
	gl = gk
fc:
	*(*int32)(unsafe.Add(a, uint32(g))) = gl
	goto b
eX:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f0+13)>>3))+uint32(_consts[56]))))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[57]))))
	b6 = f6 * 12
	bj = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	rc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[59])))
	if uint32(rc) <= uint32(bj) {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58]))) = bj + f7
	rd = *(*int32)(unsafe.Add(a, _consts[60]))
	re = 195
	*(*uint8)(unsafe.Add(a, uint32(rd+int32(uint32(bj)>>4)))) = uint8(re)
	bl = bj
	goto B
aR:
	Fn10017(m, 44, 53728)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	goto aR
A:
	qZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	ks = base.F64_convert_i32_s(qZ)
	O = base.F64_convert_i32_s(h)
	if h < 0 {
		goto aU
	}
	if base.F64_lt(O, ks) == 0 {
		goto aU
	}
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) != 0 {
		kv = O
		goto ff
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		fV = 0
		goto fg
	}
	kt = float64(4.294967296e+09)
	de = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), kt)), O)
	if base.F64_lt(de, float64(0)) != 0 {
		goto fh
	}
	ku = de
fi:
	fV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ku))
fg:
	kv = base.F64_convert_i32_s(fV)
ff:
	kw = base.F64_add(kv, base.F64_convert_i32_u(bZ))
fj:
	fY = c + base.I32_trunc_sat_f64_u(kw)
	goto eU
aU:
	if h < 0 {
		goto fk
	}
	if base.F64_ge(O, ks) == 0 {
		goto fl
	}
fk:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	df = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(df, float64(0)) != 0 {
		goto fm
	}
	fW = 2147483647
fn:
	if base.F64_ne(df, df) != 0 {
		goto fo
	}
	fX = fW
fp:
	b1 = fX
	goto eV
fh:
	ku = base.F64_add(de, kt)
	goto fi
fl:
	kw = base.F64_add(O, base.F64_convert_i32_u(bZ))
	goto fj
fm:
	fW = -2147483648
	goto fn
fo:
	fX = 0
	goto fp
aS:
	f5 = b4 + 1
	if f5 < b4 {
		goto fq
	}
	b5 = f5
fr:
	if b5 < l3 {
		h = b5
		dd = kx
		goto eT
	}
	goto fe
eW:
	b4 = h + 1
	kx = float64(1)
	goto aS
fs:
	bl = f4
	goto B
ft:
	q7 = 0
	q8 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aI+16))) = q8
	*(*int32)(unsafe.Add(a, uint32(aI))) = aN
	nL = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = int64(uint64(nL) >> 20)
	q9 = *(*int32)(unsafe.Add(a, _consts[63]))
	ra = Fn9991(m, q9, 33555012, aI)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = aI + 32
	goto fs
fu:
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58]))) = bi + f3
	q6 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(q6+int32(uint32(bi)>>4)))) = uint8(f2)
	f4 = bi
	goto aV
eY:
	q2 = 0
	nI = *(*int64)(unsafe.Add(a, _consts[64]))
	nJ = *(*int64)(unsafe.Add(a, _consts[65]))
	eC = nI + nJ
	nK = Fn10050(m)
	a = m.M
	if eC < nK {
		goto fv
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn10051(m, eC)
	a = m.M
fv:
	if !(uint32(aN) < 8193) {
		q3 = Fn10052(m, aN, f2)
		a = m.M
		f4 = q3
		goto aV
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN+7)>>3))+uint32(_consts[56]))))
	q4 = Fn10048(m, b2)
	a = m.M
	if q4 == 0 {
		goto ft
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[57]))))
	b3 = b2 * 12
	bi = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[59])))
	if uint32(q5) <= uint32(bi) {
		aN = f3
		goto aT
	}
	goto fu
fq:
	b5 = 2147483647
	goto fr
a:
	return
fd:
	f8 = 195
	rf = m.G0
	aJ = rf - 32
	m.G0 = aJ
	aO = f7
aW:
	rg = *(*int32)(unsafe.Add(a, _consts[55]))
	if rg != 0 {
		goto fw
	}
	Fn10023(m)
	a = m.M
	goto aW
fx:
	bl = ga
	goto B
fy:
	rm = 0
	rn = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aJ+16))) = rn
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO
	nP = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = int64(uint64(nP) >> 20)
	ro = *(*int32)(unsafe.Add(a, _consts[63]))
	rp = Fn9991(m, ro, 33555012, aJ)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = aJ + 32
	goto fx
fz:
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58]))) = bk + f9
	rl = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(rl+int32(uint32(bk)>>4)))) = uint8(f8)
	ga = bk
	goto aX
fw:
	rh = 0
	nM = *(*int64)(unsafe.Add(a, _consts[64]))
	nN = *(*int64)(unsafe.Add(a, _consts[65]))
	eD = nM + nN
	nO = Fn10050(m)
	a = m.M
	if eD < nO {
		goto fA
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn10051(m, eD)
	a = m.M
fA:
	if !(uint32(aO) < 8193) {
		ri = Fn10052(m, aO, f8)
		a = m.M
		ga = ri
		goto aX
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO+7)>>3))+uint32(_consts[56]))))
	rj = Fn10048(m, b7)
	a = m.M
	if rj == 0 {
		goto fy
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[57]))))
	b8 = b7 * 12
	bk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	rk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[59])))
	if uint32(rk) <= uint32(bk) {
		aO = f9
		goto aW
	}
	goto fz
e4:
	uK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = base.I32_trunc_sat_f64_u(uK)
	cf = c + ce
	nR = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	i = av
fB:
	rt = base.B2i32(i < 0)
	if i < 0 {
		goto D
	}
	if nR != 195 {
		goto D
	}
	ru = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ru <= i {
		goto D
	}
	gq = cf + i
fC:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(gr)
	aP = gr
fD:
	if aP == 92 {
		goto fE
	}
	if aP != 34 {
		goto fF
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = ky
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
	goto b
C:
	rs = *(*int32)(unsafe.Add(a, uint32(ca)))
	kz = base.F64_convert_i32_s(rs)
	P = base.F64_convert_i32_s(I)
	if I < 0 {
		goto aY
	}
	if base.F64_lt(P, kz) == 0 {
		goto aY
	}
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) != 0 {
		kC = P
		goto fG
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		gb = 0
		goto fH
	}
	kA = float64(4.294967296e+09)
	dg = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), kA)), P)
	if base.F64_lt(dg, float64(0)) != 0 {
		goto fI
	}
	kB = dg
fJ:
	gb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kB))
fH:
	kC = base.F64_convert_i32_s(gb)
fG:
	kD = base.F64_add(kC, base.F64_convert_i32_u(b9))
fK:
	ge = c + base.I32_trunc_sat_f64_u(kD)
	goto e7
aY:
	if I < 0 {
		goto fL
	}
	if base.F64_ge(P, kz) == 0 {
		goto fM
	}
fL:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	dh = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dh, float64(0)) != 0 {
		goto fN
	}
	gc = 2147483647
fO:
	if base.F64_ne(dh, dh) != 0 {
		goto fP
	}
	gd = gc
fQ:
	cb = gd
	goto e8
fI:
	kB = base.F64_add(dg, kA)
	goto fJ
fM:
	kD = base.F64_add(P, base.F64_convert_i32_u(b9))
	goto fK
fN:
	gc = -2147483648
	goto fO
fP:
	gd = 0
	goto fQ
e9:
	gh = cc
	goto fa
fb:
	gl = 2147483647
	goto fc
fR:
	Fn10017(m, 44, 53728)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rv = *(*int32)(unsafe.Add(a, uint32(cf)))
	kE = base.F64_convert_i32_s(rv)
	Q = base.F64_convert_i32_s(i)
	if i < 0 {
		goto aZ
	}
	if base.F64_lt(Q, kE) == 0 {
		goto aZ
	}
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) != 0 {
		kH = Q
		goto fS
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		gm = 0
		goto fT
	}
	kF = float64(4.294967296e+09)
	di = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), kF)), Q)
	if base.F64_lt(di, float64(0)) != 0 {
		goto fU
	}
	kG = di
fV:
	gm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kG))
fT:
	kH = base.F64_convert_i32_s(gm)
fS:
	kI = base.F64_add(kH, base.F64_convert_i32_u(ce))
fW:
	gq = c + base.I32_trunc_sat_f64_u(kI)
	goto fC
aZ:
	if i < 0 {
		goto fX
	}
	if base.F64_ge(Q, kE) == 0 {
		goto fY
	}
fX:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	dj = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dj, float64(0)) != 0 {
		goto fZ
	}
	gn = 2147483647
f0:
	if base.F64_ne(dj, dj) != 0 {
		goto f1
	}
	gp = gn
f2:
	aP = gp
	goto fD
fU:
	kG = base.F64_add(di, kF)
	goto fV
fY:
	kI = base.F64_add(Q, base.F64_convert_i32_u(ce))
	goto fW
fZ:
	gn = -2147483648
	goto f0
f1:
	gp = 0
	goto f2
c:
	if z < l3 {
		i = z
		goto fB
	}
	goto fR
fF:
	if uint32(aP) <= 31 {
		goto eO
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+cq)+4)) = uint8(aP)
	gR = -1
	if gR < cq {
		goto f3
	}
	gS = gR
f4:
	gT = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = gS + gT
	z = i + gT
	goto c
fE:
	cg = i + 1
	if l3 <= cg {
		goto eN
	}
	nS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eE
	kJ = base.F64_convert_i32_s(cg)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = kJ
	uL = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bm = base.I32_trunc_sat_f64_u(uL)
	if i < -1 {
		goto E
	}
	if eE&4294967295 != 195 {
		goto E
	}
	gs = c + bm
	rw = *(*int32)(unsafe.Add(a, uint32(gs)))
	if base.F64_lt(kJ, base.F64_convert_i32_s(rw)) == 0 {
		goto E
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(gs+cg)+4)))
	R = base.F64_convert_i32_u(rx)
F:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto a0
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto a0
	}
	aw = base.I32_trunc_sat_f64_s(R)
f5:
	J = i + 2
	if 109 < aw {
		goto f6
	}
	if 97 < aw {
		goto f7
	}
	if aw == 34 {
		goto f8
	}
	if aw == 47 {
		goto f9
	}
	if aw != 92 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	rB = 92
	*(*uint8)(unsafe.Add(a, uint32(e+ch)+4)) = uint8(rB)
	gy = -1
	if gy < ch {
		goto ga
	}
	gz = gy
gb:
	*(*int32)(unsafe.Add(a, uint32(e))) = gz + 1
	z = J
	goto c
E:
	gt = *(*int32)(unsafe.Add(a, uint32(c+bm)))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if ry != 1 {
		goto gc
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.F64_ge(F, float64(0)) == 0 {
		aH = F
		goto H
	}
	if base.F64_lt(F, base.F64_convert_i32_s(gt)) == 0 {
		aH = F
		goto H
	}
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto gd
	}
	gv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
ge:
	kP = base.F64_add(base.F64_convert_i32_u(bm), base.F64_convert_i32_s(gv))
gf:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kP))+4)))
	R = base.F64_convert_i32_u(rA)
	goto F
H:
	dl = float64(0)
	if base.F64_gt(aH, dl)|base.F64_lt(aH, dl) != 1 {
		aK = dl
		goto I
	}
	if base.F64_ne(base.F64_abs(aH), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto gg
	}
	aK = aH
I:
	kO = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(aK, float64(0)) != 0 {
		R = kO
		goto F
	}
	if base.F64_ge(aK, base.F64_convert_i32_s(gt)) != 0 {
		R = kO
		goto F
	}
	kP = base.F64_add(aK, base.F64_convert_i32_u(bm))
	goto gf
gc:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nU
	Fn9062(m, b+1728, b+576)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	uM = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	aH = uM
	goto H
gd:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		gu = 0
		goto gh
	}
	kK = float64(4.294967296e+09)
	dk = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), kK)), F)
	if base.F64_lt(dk, float64(0)) != 0 {
		goto gi
	}
	kL = dk
gj:
	gu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kL))
gh:
	gv = gu
	goto ge
gi:
	kL = base.F64_add(dk, kK)
	goto gj
gg:
	kM = float64(0)
	kN = base.F64_trunc(aH)
	if base.F64_eq(kN, kM) != 0 {
		aK = kM
		goto I
	}
	aK = kN
	goto I
a0:
	if base.F64_lt(R, float64(0)) != 0 {
		goto gk
	}
	gw = 2147483647
gl:
	if base.F64_ne(R, R) != 0 {
		goto gm
	}
	gx = gw
gn:
	aw = gx
	goto f5
gk:
	gw = -2147483648
	goto gl
gm:
	gx = 0
	goto gn
G:
	Fn10017(m, 44, 53904)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	nV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nW
	gO = Fn8913(m, b+560, J, l3)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if gO < 256 {
		goto gq
	}
	nX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nY
	Fn8915(m, l0, b+544, av, l2, l3, h)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	goto b
gr:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	rI = 9
	*(*uint8)(unsafe.Add(a, uint32(e+co)+4)) = uint8(rI)
	gM = -1
	if gM < co {
		goto gs
	}
	gN = gM
gt:
	*(*int32)(unsafe.Add(a, uint32(e))) = gN + 1
	z = J
	goto c
gu:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	rH = 13
	*(*uint8)(unsafe.Add(a, uint32(e+cn)+4)) = uint8(rH)
	gK = -1
	if gK < cn {
		goto gv
	}
	gL = gK
gw:
	*(*int32)(unsafe.Add(a, uint32(e))) = gL + 1
	z = J
	goto c
gx:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	rG = 10
	*(*uint8)(unsafe.Add(a, uint32(e+cm)+4)) = uint8(rG)
	gI = -1
	if gI < cm {
		goto gy
	}
	gJ = gI
gz:
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ + 1
	z = J
	goto c
gA:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	rF = 12
	*(*uint8)(unsafe.Add(a, uint32(e+cl)+4)) = uint8(rF)
	gG = -1
	if gG < cl {
		goto gB
	}
	gH = gG
gC:
	*(*int32)(unsafe.Add(a, uint32(e))) = gH + 1
	z = J
	goto c
gD:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	rE = 8
	*(*uint8)(unsafe.Add(a, uint32(e+ck)+4)) = uint8(rE)
	gE = -1
	if gE < ck {
		goto gE
	}
	gF = gE
gF:
	*(*int32)(unsafe.Add(a, uint32(e))) = gF + 1
	z = J
	goto c
f9:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	rD = 47
	*(*uint8)(unsafe.Add(a, uint32(e+cj)+4)) = uint8(rD)
	gC = -1
	if gC < cj {
		goto gG
	}
	gD = gC
gH:
	*(*int32)(unsafe.Add(a, uint32(e))) = gD + 1
	z = J
	goto c
f8:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	rC = 34
	*(*uint8)(unsafe.Add(a, uint32(e+ci)+4)) = uint8(rC)
	gA = -1
	if gA < ci {
		goto gI
	}
	gB = gA
gJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = gB + 1
	z = J
	goto c
f6:
	switch aw + -110 {
	case 0:
		goto gx
	default:
		goto G
	case 4:
		goto gu
	case 6:
		goto gr
	case 7:
		goto gp
	}
f7:
	switch aw + -98 {
	case 0:
		goto gD
	default:
		goto G
	case 4:
		goto gA
	}
ga:
	gz = ch
	goto gb
gI:
	gB = ci
	goto gJ
gG:
	gD = cj
	goto gH
gE:
	gF = ck
	goto gF
gB:
	gH = cl
	goto gC
gy:
	gJ = cm
	goto gz
gv:
	gL = cn
	goto gw
gs:
	gN = co
	goto gt
gq:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+cp)+4)) = uint8(gO)
	gP = -1
	if gP < cp {
		goto gK
	}
	gQ = gP
gL:
	*(*int32)(unsafe.Add(a, uint32(e))) = gQ + 1
	z = i + 6
	goto c
gK:
	gQ = cp
	goto gL
f3:
	gS = cq
	goto f4
k:
	aV = base.F64_convert_i32_u(rN)
	cu = d + 1
	if l3 <= cu {
		j = cu
		goto l
	}
	uS = *(*float64)(unsafe.Add(a, uint32(l1)))
	g4 = base.I32_trunc_sat_f64_u(uS)
	g5 = c + g4
	oj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	q = cu
gM:
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if oj != 195 {
		goto gN
	}
	if -1 < q {
		goto gO
	}
gN:
	dn = base.F64_convert_i32_s(g6)
gP:
	S = base.F64_convert_i32_s(q)
	rZ = base.B2i32(q < 0)
	if q < 0 {
		goto a1
	}
	if base.F64_gt(dn, S) == 0 {
		goto a1
	}
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) != 0 {
		dp = S
		goto a2
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		g7 = 0
		goto gQ
	}
	kT = float64(4.294967296e+09)
	do = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), kT)), S)
	if base.F64_lt(do, float64(0)) != 0 {
		goto gR
	}
	kU = do
gS:
	g7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kU))
gQ:
	dp = base.F64_convert_i32_s(g7)
a2:
	g8 = c + base.I32_trunc_sat_f64_u(base.F64_add(dp, base.F64_convert_i32_u(g4)))
gT:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+4)))
	cv = r0
gU:
	if 32 < cv {
		j = q
		goto l
	}
	hb = cv + -9
	if 23 < uint32(hb) {
		j = q
		goto l
	}
	if int32(1)<<(uint(hb)%32)&8388627 == 0 {
		j = q
		goto l
	}
	hc = q + 1
	if l3 != hc {
		q = hc
		goto gM
	}
	cT = l3
	goto v
eS:
	eF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eF
	eG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eG
	of = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eF
	oh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oi
	Fn9292(m, b+1648, b+816, b+800, b+784)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	goto k
eR:
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if rQ != 1 {
		goto gV
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = n6
gW:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	uP = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	gU = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(uP))))
	if gU != -1 {
		g1 = gU
		goto gX
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = oa
	ct = b + 848
	rS = 0
	rT = m.G0
	aQ = rT - 16
	m.G0 = aQ
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	uQ = *(*float64)(unsafe.Add(a, uint32(ct)))
	gW = gV + base.I32_trunc_sat_f64_u(uQ)
	rU = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	rV = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	rW = *(*int32)(unsafe.Add(a, uint32(rU-rV+gV)))
	if rW&2147483647 == 2147483646 {
		g0 = rS
		goto gY
	}
	ob = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = oc
	gX = Fn9061(m, aQ)
	a = m.M
	gY = 0
	if gY < gX {
		goto gZ
	}
	gZ = gY
g0:
	g0 = gZ
gY:
	m.G0 = aQ + 16
	g1 = g0
gX:
	if uint32(g1) < 2 {
		goto g1
	}
	uR = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	rX = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(uR))+4))
	if base.F64_lt(base.F64_abs(aL), float64(9.223372036854776e+18)) == 0 {
		goto g2
	}
	g3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
g3:
	*(*uint8)(unsafe.Add(a, uint32(c+rX+5))) = uint8(g3)
g1:
	od = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oe
	goto k
eQ:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n2
	uO = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	Fn10112(m, base.I32_trunc_sat_f64_u(uO), 1, b+832)
	a = m.M
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n4
	goto k
gV:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n8
	Fn9062(m, b+1728, b+864)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto gW
gZ:
	gZ = gX
	goto g0
g2:
	if 9218868437227405311 < base.I64_reinterpret_f64(aL)&9223372036854775807 {
		g2 = 0
		goto g4
	}
	kQ = float64(4.294967296e+09)
	dm = base.F64_copysign(base.F64_sub(aL, base.F64_mul(base.F64_trunc(base.F64_mul(aL, float64(2.3283064365386963e-10))), kQ)), aL)
	if base.F64_lt(dm, float64(0)) != 0 {
		goto g5
	}
	kR = dm
g6:
	g2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kR))
g4:
	g3 = g2
	goto g3
g5:
	kR = base.F64_add(dm, kQ)
	goto g6
l:
	if l3 <= j {
		cT = j
		goto v
	}
	uT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = base.I32_trunc_sat_f64_u(uT)
	r1 = base.B2i32(j < 0)
	if j < 0 {
		goto J
	}
	ok = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ok != 195 {
		goto J
	}
	hd = c + bn
	r2 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if r2 <= j {
		goto J
	}
	hf = hd + j
g7:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+4)))
	ds = base.F64_convert_i32_u(r4)
a3:
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	eH = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aW
	ol = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eH
	r5 = Fn10151(m, b+768, b+752)
	a = m.M
	switch r5 {
	case 0, 2:
		cT = j
		goto v
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	goto b
a4:
	dq = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dq, float64(0)) != 0 {
		goto g8
	}
	g9 = 2147483647
g9:
	if base.F64_ne(dq, dq) != 0 {
		goto ha
	}
	ha = g9
hb:
	cv = ha
	goto gU
gO:
	kS = base.F64_convert_i32_s(g6)
	if base.F64_lt(base.F64_convert_i32_u(q), kS) == 0 {
		dn = kS
		goto gP
	}
	g8 = g5 + q
	goto gT
a1:
	if q < 0 {
		goto a4
	}
	if base.F64_le(dn, S) != 0 {
		goto a4
	}
	dp = S
	goto a2
gR:
	kU = base.F64_add(do, kT)
	goto gS
g8:
	g9 = -2147483648
	goto g9
ha:
	ha = 0
	goto hb
J:
	r3 = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	kV = base.F64_convert_i32_s(r3)
	T = base.F64_convert_i32_s(j)
	if j < 0 {
		goto a5
	}
	if base.F64_lt(T, kV) == 0 {
		goto a5
	}
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) != 0 {
		kY = T
		goto hc
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		he = 0
		goto hd
	}
	kW = float64(4.294967296e+09)
	dr = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), kW)), T)
	if base.F64_lt(dr, float64(0)) != 0 {
		goto he
	}
	kX = dr
hf:
	he = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kX))
hd:
	kY = base.F64_convert_i32_s(he)
hc:
	k0 = base.F64_add(kY, base.F64_convert_i32_u(bn))
hg:
	hf = c + base.I32_trunc_sat_f64_u(k0)
	goto g7
a5:
	kZ = math.Float64frombits(uint64(0x7ff8000000000000))
	if j < 0 {
		ds = kZ
		goto a3
	}
	if base.F64_ge(T, kV) != 0 {
		ds = kZ
		goto a3
	}
	k0 = base.F64_add(T, base.F64_convert_i32_u(bn))
	goto hg
he:
	kX = base.F64_add(dr, kW)
	goto hf
aO:
	Fn10017(m, 44, 54072)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	Fn10017(m, 44, 53704)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 44, 54072)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	dw = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dw, float64(0)) != 0 {
		goto hh
	}
	hl = 2147483647
hi:
	if base.F64_ne(dw, dw) != 0 {
		goto hj
	}
	hm = hl
hk:
	hn = hm
	goto eb
d5:
	k1 = base.F64_convert_i32_s(hi)
	if base.F64_lt(base.F64_convert_i32_u(C), k1) == 0 {
		dt = k1
		goto d6
	}
	hk = hh + C
	goto ea
aB:
	if C < 0 {
		goto a6
	}
	if base.F64_le(dt, U) != 0 {
		goto a6
	}
	dv = U
	goto aC
d8:
	k3 = base.F64_add(du, k2)
	goto d9
hh:
	hl = -2147483648
	goto hi
hj:
	hm = 0
	goto hk
x:
	se = *(*int32)(unsafe.Add(a, uint32(c+bo)))
	k4 = base.F64_convert_i32_s(se)
	V = base.F64_convert_i32_s(A)
	if A < 0 {
		goto a7
	}
	if base.F64_lt(V, k4) == 0 {
		goto a7
	}
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) != 0 {
		k7 = V
		goto hl
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		hq = 0
		goto hm
	}
	k5 = float64(4.294967296e+09)
	dx = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), k5)), V)
	if base.F64_lt(dx, float64(0)) != 0 {
		goto hn
	}
	k6 = dx
ho:
	hq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k6))
hm:
	k7 = base.F64_convert_i32_s(hq)
hl:
	k9 = base.F64_add(k7, base.F64_convert_i32_u(bo))
hp:
	hr = c + base.I32_trunc_sat_f64_u(k9)
	goto ed
a7:
	k8 = math.Float64frombits(uint64(0x7ff8000000000000))
	if A < 0 {
		dy = k8
		goto aD
	}
	if base.F64_ge(V, k4) != 0 {
		dy = k8
		goto aD
	}
	k9 = base.F64_add(V, base.F64_convert_i32_u(bo))
	goto hp
hn:
	k6 = base.F64_add(dx, k5)
	goto ho
aH:
	Fn10017(m, 44, 54072)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	si = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	la = base.F64_convert_i32_s(si)
	W = base.F64_convert_i32_s(k)
	if k < 0 {
		goto a8
	}
	if base.F64_lt(W, la) == 0 {
		goto a8
	}
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) != 0 {
		ld = W
		goto hq
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		hu = 0
		goto hr
	}
	lb = float64(4.294967296e+09)
	dz = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), lb)), W)
	if base.F64_lt(dz, float64(0)) != 0 {
		goto hs
	}
	lc = dz
ht:
	hu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lc))
hr:
	ld = base.F64_convert_i32_s(hu)
hq:
	lf = base.F64_add(ld, base.F64_convert_i32_u(bp))
hu:
	hv = c + base.I32_trunc_sat_f64_u(lf)
	goto ee
a8:
	le = math.Float64frombits(uint64(0x7ff8000000000000))
	if k < 0 {
		dA = le
		goto aG
	}
	if base.F64_ge(W, la) != 0 {
		dA = le
		goto aG
	}
	lf = base.F64_add(W, base.F64_convert_i32_u(bp))
	goto hu
hs:
	lc = base.F64_add(dz, lb)
	goto ht
a9:
	dE = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dE, float64(0)) != 0 {
		goto hv
	}
	hB = 2147483647
hw:
	if base.F64_ne(dE, dE) != 0 {
		goto hx
	}
	hC = hB
hy:
	hD = hC
	goto en
eh:
	lg = base.F64_convert_i32_s(hy)
	if base.F64_lt(base.F64_convert_i32_u(D), lg) == 0 {
		dB = lg
		goto ei
	}
	hA = hx + D
	goto em
aI:
	if D < 0 {
		goto a9
	}
	if base.F64_le(dB, X) != 0 {
		goto a9
	}
	dD = X
	goto aJ
ek:
	li = base.F64_add(dC, lh)
	goto el
hv:
	hB = -2147483648
	goto hw
hx:
	hC = 0
	goto hy
z:
	sp = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	lj = base.F64_convert_i32_s(sp)
	Y = base.F64_convert_i32_s(f)
	if f < 0 {
		goto ba
	}
	if base.F64_lt(Y, lj) == 0 {
		goto ba
	}
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) != 0 {
		lm = Y
		goto hz
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		hG = 0
		goto hA
	}
	lk = float64(4.294967296e+09)
	dF = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), lk)), Y)
	if base.F64_lt(dF, float64(0)) != 0 {
		goto hB
	}
	ll = dF
hC:
	hG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ll))
hA:
	lm = base.F64_convert_i32_s(hG)
hz:
	lp = base.F64_add(lm, base.F64_convert_i32_u(bq))
hD:
	hI = c + base.I32_trunc_sat_f64_u(lp)
	goto ep
ba:
	if f < 0 {
		goto hE
	}
	if base.F64_ge(Y, lj) == 0 {
		goto hF
	}
hE:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	bN = math.Float64frombits(uint64(0x7ff8000000000000))
	if 9218868437227405311 < base.I64_reinterpret_f64(bN)&9223372036854775807 {
		hH = 0
		goto hG
	}
	ln = float64(4.294967296e+09)
	dG = base.F64_copysign(base.F64_sub(bN, base.F64_mul(base.F64_trunc(base.F64_mul(bN, float64(2.3283064365386963e-10))), ln)), bN)
	if base.F64_lt(dG, float64(0)) != 0 {
		goto hH
	}
	lo = dG
hI:
	hH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lo))
hG:
	hK = hH
	goto eq
hB:
	ll = base.F64_add(dF, lk)
	goto hC
hF:
	lp = base.F64_add(Y, base.F64_convert_i32_u(bq))
	goto hD
hH:
	lo = base.F64_add(dG, ln)
	goto hI
es:
	hM = base.I32_trunc_sat_f64_u(lq)
	hN = c + hM
	ou = int64(*(*int32)(unsafe.Add(a, uint32(hN))))
	if ou <= base.I64_extend_i32_u(K) {
		br = hM
		goto et
	}
	hP = hN + K
	goto ez
aM:
	lv = math.Float64frombits(uint64(0x7ff8000000000000))
	if f < -1 {
		dI = lv
		goto aN
	}
	if base.F64_ge(Z, lr) != 0 {
		dI = lv
		goto aN
	}
	lw = base.F64_add(Z, base.F64_convert_i32_u(br))
	goto ey
ew:
	lt = base.F64_add(dH, ls)
	goto ex
eA:
	if f < -1 {
		goto K
	}
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ow != 195 {
		goto K
	}
	uZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	hQ = c + base.I32_trunc_sat_f64_u(uZ)
	ox = int64(*(*int32)(unsafe.Add(a, uint32(hQ))))
	if ox <= base.I64_extend_i32_u(K) {
		goto K
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+K)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(sx)
hJ:
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eM
	oD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oE
	eN = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	aE = b + 80
	aF = b + 64
	sz = m.G0
	ax = sz - 32
	m.G0 = ax
	oF = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = oI
	hR = Fn10151(m, ax+16, ax)
	a = m.M
	if hR != 2 {
		aG = hR
		goto d
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(aE)+8)))
	if eO != 2 {
		eP = eO
		goto hK
	}
	u0 = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(u0))
	eP = 1
hK:
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(aF)+8)))
	if eQ != 2 {
		eR = eQ
		goto hL
	}
	u1 = *(*float64)(unsafe.Add(a, uint32(aF)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(u1))
	eR = 1
hL:
	hS = base.I32_wrap_i64(eR)
	hT = base.I32_wrap_i64(eP)
	if hT&-129 != 67 {
		goto bb
	}
	if hS != 1 {
		goto bb
	}
	u2 = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_eq(u2, float64(0)) != 0 {
		goto hM
	}
	aG = 0
d:
	m.G0 = ax + 32
	if aG == 0 {
		aR = K
		goto aL
	}
	goto eB
K:
	eL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eL
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_s(K)
	oy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	oz = *(*int64)(unsafe.Add(a, uint32(l1)))
	oA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oy
	Fn8876(m, b+1728, b+112, b+96)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oC
	goto hJ
bc:
	aG = 1
	goto d
bd:
	sA = 0
	sB = *(*int32)(unsafe.Add(a, _consts[1]))
	sC = *(*int32)(unsafe.Add(a, uint32(sB+hW)))
	aG = base.B2i32(sC == sA)
	goto d
bb:
	cy = 0
	if hT != 1 {
		aG = cy
		goto d
	}
	if hS&-129 != 67 {
		aG = cy
		goto d
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_ne(u4, float64(0)) != 0 {
		aG = cy
		goto d
	}
	u5 = *(*float64)(unsafe.Add(a, uint32(aF)))
	hV = base.I32_trunc_sat_f64_u(u5)
	if hV == 0 {
		goto bc
	}
	hW = hV
	goto bd
hM:
	u3 = *(*float64)(unsafe.Add(a, uint32(aE)))
	hU = base.I32_trunc_sat_f64_u(u3)
	if hU != 0 {
		hW = hU
		goto bd
	}
	goto bc
be:
	dM = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dM, float64(0)) != 0 {
		goto hN
	}
	h2 = 2147483647
hO:
	if base.F64_ne(dM, dM) != 0 {
		goto hP
	}
	h3 = h2
hQ:
	h4 = h3
	goto eK
eE:
	lx = base.F64_convert_i32_s(hZ)
	if base.F64_lt(base.F64_convert_i32_u(E), lx) == 0 {
		dJ = lx
		goto eF
	}
	h1 = hY + E
	goto eJ
aP:
	if E < 0 {
		goto be
	}
	if base.F64_le(dJ, aa) != 0 {
		goto be
	}
	dL = aa
	goto aQ
eH:
	lz = base.F64_add(dK, ly)
	goto eI
hN:
	h2 = -2147483648
	goto hO
hP:
	h3 = 0
	goto hQ
dT:
	h9 = h7
	goto dU
j:
	cH = d + 1
	if l3 <= cH {
		l = cH
		goto m
	}
	vc = *(*float64)(unsafe.Add(a, uint32(l1)))
	io = base.I32_trunc_sat_f64_u(vc)
	ip = c + io
	pe = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	r = cH
hR:
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	if pe != 195 {
		goto hS
	}
	if -1 < r {
		goto hT
	}
hS:
	dO = base.F64_convert_i32_s(iq)
hU:
	ab = base.F64_convert_i32_s(r)
	sT = base.B2i32(r < 0)
	if r < 0 {
		goto bf
	}
	if base.F64_gt(dO, ab) == 0 {
		goto bf
	}
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) != 0 {
		dQ = ab
		goto bg
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		ir = 0
		goto hV
	}
	lE = float64(4.294967296e+09)
	dP = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), lE)), ab)
	if base.F64_lt(dP, float64(0)) != 0 {
		goto hW
	}
	lF = dP
hX:
	ir = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lF))
hV:
	dQ = base.F64_convert_i32_s(ir)
bg:
	is = c + base.I32_trunc_sat_f64_u(base.F64_add(dQ, base.F64_convert_i32_u(io)))
hY:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(is)+4)))
	cI = sU
hZ:
	if 32 < cI {
		l = r
		goto m
	}
	iv = cI + -9
	if 23 < uint32(iv) {
		l = r
		goto m
	}
	if int32(1)<<(uint(iv)%32)&8388627 == 0 {
		l = r
		goto m
	}
	iw = r + 1
	if l3 != iw {
		r = iw
		goto hR
	}
	cJ = l3
bh:
	ay = c + cC
	aT = base.I32_wrap_i64(bR)
	bu = cJ
h0:
	if l3 <= bu {
		t = bu
		goto n
	}
	ve = *(*float64)(unsafe.Add(a, uint32(l1)))
	iA = base.I32_trunc_sat_f64_u(ve)
	iB = c + iA
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	s = bu
h1:
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	if pj != 195 {
		goto h2
	}
	if -1 < s {
		goto h3
	}
h2:
	dU = base.F64_convert_i32_s(iC)
h4:
	ad = base.F64_convert_i32_s(s)
	s0 = base.B2i32(s < 0)
	if s < 0 {
		goto bi
	}
	if base.F64_gt(dU, ad) == 0 {
		goto bi
	}
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) != 0 {
		dW = ad
		goto bj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		iD = 0
		goto h5
	}
	lN = float64(4.294967296e+09)
	dV = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), lN)), ad)
	if base.F64_lt(dV, float64(0)) != 0 {
		goto h6
	}
	lO = dV
h7:
	iD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lO))
h5:
	dW = base.F64_convert_i32_s(iD)
bj:
	iE = c + base.I32_trunc_sat_f64_u(base.F64_add(dW, base.F64_convert_i32_u(iA)))
h8:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+4)))
	cK = s1
h9:
	if 32 < cK {
		t = s
		goto n
	}
	iH = cK + -9
	if 23 < uint32(iH) {
		t = s
		goto n
	}
	if int32(1)<<(uint(iH)%32)&8388627 == 0 {
		t = s
		goto n
	}
	iI = s + 1
	if l3 != iI {
		s = iI
		goto h1
	}
bk:
	Fn10017(m, 44, 53984)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	ic = ia
	goto dX
d0:
	eW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eW
	eX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eX
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eX
	pa = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pb
	Fn9292(m, b+1728, b+1296, b+1280, b+1264)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = pd
	goto j
dZ:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if sK != 1 {
		goto ia
	}
	oY = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oZ
ib:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	u9 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	id = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(u9))))
	if id != -1 {
		il = id
		goto ic
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o3
	cG = b + 1328
	sM = 0
	sN = m.G0
	aS = sN - 16
	m.G0 = aS
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	va = *(*float64)(unsafe.Add(a, uint32(cG)))
	ig = ie + base.I32_trunc_sat_f64_u(va)
	sO = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(sO-sP+ie)))
	if sQ&2147483647 == 2147483646 {
		ik = sM
		goto id
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = o5
	ih = Fn9061(m, aS)
	a = m.M
	ii = 0
	if ii < ih {
		goto ie
	}
	ij = ii
ig:
	ik = ij
id:
	m.G0 = aS + 16
	il = ik
ic:
	if uint32(il) < 2 {
		goto ih
	}
	vb = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	sR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(vb))+4))
	if base.F64_lt(base.F64_abs(aM), float64(9.223372036854776e+18)) == 0 {
		goto ii
	}
	in = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
ij:
	*(*uint8)(unsafe.Add(a, uint32(c+sR+5))) = uint8(in)
ih:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = o7
	goto j
dY:
	oU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oV
	u8 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	Fn10112(m, base.I32_trunc_sat_f64_u(u8), 1, b+1312)
	a = m.M
	oW = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oX
	goto j
ia:
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o1
	Fn9062(m, b+1728, b+1344)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	goto ib
ie:
	ij = ih
	goto ig
ii:
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		im = 0
		goto ik
	}
	lB = float64(4.294967296e+09)
	dN = base.F64_copysign(base.F64_sub(aM, base.F64_mul(base.F64_trunc(base.F64_mul(aM, float64(2.3283064365386963e-10))), lB)), aM)
	if base.F64_lt(dN, float64(0)) != 0 {
		goto il
	}
	lC = dN
im:
	im = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lC))
ik:
	in = im
	goto ij
il:
	lC = base.F64_add(dN, lB)
	goto im
m:
	if l3 <= l {
		cJ = l
		goto bh
	}
	vd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = base.I32_trunc_sat_f64_u(vd)
	sV = base.B2i32(l < 0)
	if l < 0 {
		goto L
	}
	pf = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if pf != 195 {
		goto L
	}
	ix = c + bt
	sW = *(*int32)(unsafe.Add(a, uint32(ix)))
	if sW <= l {
		goto L
	}
	iz = ix + l
in:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+4)))
	dT = base.F64_convert_i32_u(sY)
bl:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a1
	eY = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a1
	pg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eY
	sZ = Fn10151(m, b+1248, b+1232)
	a = m.M
	switch sZ {
	case 0, 2:
		cJ = l
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	ph = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pi
	goto b
bm:
	dR = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dR, float64(0)) != 0 {
		goto io
	}
	it = 2147483647
ip:
	if base.F64_ne(dR, dR) != 0 {
		goto iq
	}
	iu = it
ir:
	cI = iu
	goto hZ
hT:
	lD = base.F64_convert_i32_s(iq)
	if base.F64_lt(base.F64_convert_i32_u(r), lD) == 0 {
		dO = lD
		goto hU
	}
	is = ip + r
	goto hY
bf:
	if r < 0 {
		goto bm
	}
	if base.F64_le(dO, ab) != 0 {
		goto bm
	}
	dQ = ab
	goto bg
hW:
	lF = base.F64_add(dP, lE)
	goto hX
io:
	it = -2147483648
	goto ip
iq:
	iu = 0
	goto ir
L:
	sX = *(*int32)(unsafe.Add(a, uint32(c+bt)))
	lG = base.F64_convert_i32_s(sX)
	ac = base.F64_convert_i32_s(l)
	if l < 0 {
		goto bn
	}
	if base.F64_lt(ac, lG) == 0 {
		goto bn
	}
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) != 0 {
		lJ = ac
		goto is
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		iy = 0
		goto it
	}
	lH = float64(4.294967296e+09)
	dS = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), lH)), ac)
	if base.F64_lt(dS, float64(0)) != 0 {
		goto iu
	}
	lI = dS
iv:
	iy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lI))
it:
	lJ = base.F64_convert_i32_s(iy)
is:
	lL = base.F64_add(lJ, base.F64_convert_i32_u(bt))
iw:
	iz = c + base.I32_trunc_sat_f64_u(lL)
	goto in
bn:
	lK = math.Float64frombits(uint64(0x7ff8000000000000))
	if l < 0 {
		dT = lK
		goto bl
	}
	if base.F64_ge(ac, lG) != 0 {
		dT = lK
		goto bl
	}
	lL = base.F64_add(ac, base.F64_convert_i32_u(bt))
	goto iw
iu:
	lI = base.F64_add(dS, lH)
	goto iv
M:
	Fn10017(m, 44, 54008)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn10017(m, 44, 54024)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	Fn10017(m, 44, 54048)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l3 <= t {
		goto bk
	}
	vf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = base.I32_trunc_sat_f64_u(vf)
	s2 = base.B2i32(t < 0)
	if t < 0 {
		goto N
	}
	pk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if pk != 195 {
		goto N
	}
	iJ = c + bv
	s3 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if s3 <= t {
		goto N
	}
	iL = iJ + t
iy:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+4)))
	dZ = base.F64_convert_i32_u(s5)
bp:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a2
	eZ = 4629981891913580544
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a2
	pl = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eZ
	s6 = Fn10151(m, b+1216, b+1200)
	a = m.M
	switch s6 {
	case 0, 2:
		goto bk
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a3
	pm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	Fn8825(m, b+1600, b+1184, l2, l3, b+1168)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	po = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pp
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if l3 <= cL {
		v = cL
		goto o
	}
	vg = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	iM = base.I32_trunc_sat_f64_u(vg)
	iN = c + iM
	pq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1688)))
	u = cL
iz:
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	if pq != 195 {
		goto iA
	}
	if -1 < u {
		goto iB
	}
iA:
	d0 = base.F64_convert_i32_s(iO)
iC:
	af = base.F64_convert_i32_s(u)
	s8 = base.B2i32(u < 0)
	if u < 0 {
		goto bq
	}
	if base.F64_gt(d0, af) == 0 {
		goto bq
	}
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) != 0 {
		d2 = af
		goto br
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		iP = 0
		goto iD
	}
	lW = float64(4.294967296e+09)
	d1 = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), lW)), af)
	if base.F64_lt(d1, float64(0)) != 0 {
		goto iE
	}
	lX = d1
iF:
	iP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lX))
iD:
	d2 = base.F64_convert_i32_s(iP)
br:
	iQ = c + base.I32_trunc_sat_f64_u(base.F64_add(d2, base.F64_convert_i32_u(iM)))
iG:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+4)))
	cM = s9
iH:
	if 32 < cM {
		v = u
		goto o
	}
	iT = cM + -9
	if 23 < uint32(iT) {
		v = u
		goto o
	}
	if int32(1)<<(uint(iT)%32)&8388627 == 0 {
		v = u
		goto o
	}
	iU = u + 1
	if l3 != iU {
		u = iU
		goto iz
	}
	goto M
bs:
	dX = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(dX, float64(0)) != 0 {
		goto iI
	}
	iF = 2147483647
iJ:
	if base.F64_ne(dX, dX) != 0 {
		goto iK
	}
	iG = iF
iL:
	cK = iG
	goto h9
h3:
	lM = base.F64_convert_i32_s(iC)
	if base.F64_lt(base.F64_convert_i32_u(s), lM) == 0 {
		dU = lM
		goto h4
	}
	iE = iB + s
	goto h8
bi:
	if s < 0 {
		goto bs
	}
	if base.F64_le(dU, ad) != 0 {
		goto bs
	}
	dW = ad
	goto bj
h6:
	lO = base.F64_add(dV, lN)
	goto h7
iI:
	iF = -2147483648
	goto iJ
iK:
	iG = 0
	goto iL
N:
	s4 = *(*int32)(unsafe.Add(a, uint32(c+bv)))
	lP = base.F64_convert_i32_s(s4)
	ae = base.F64_convert_i32_s(t)
	if t < 0 {
		goto bt
	}
	if base.F64_lt(ae, lP) == 0 {
		goto bt
	}
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) != 0 {
		lS = ae
		goto iM
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		iK = 0
		goto iN
	}
	lQ = float64(4.294967296e+09)
	dY = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), lQ)), ae)
	if base.F64_lt(dY, float64(0)) != 0 {
		goto iO
	}
	lR = dY
iP:
	iK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lR))
iN:
	lS = base.F64_convert_i32_s(iK)
iM:
	lU = base.F64_add(lS, base.F64_convert_i32_u(bv))
iQ:
	iL = c + base.I32_trunc_sat_f64_u(lU)
	goto iy
bt:
	lT = math.Float64frombits(uint64(0x7ff8000000000000))
	if t < 0 {
		dZ = lT
		goto bp
	}
	if base.F64_ge(ae, lP) != 0 {
		dZ = lT
		goto bp
	}
	lU = base.F64_add(ae, base.F64_convert_i32_u(bv))
	goto iQ
iO:
	lR = base.F64_add(dY, lQ)
	goto iP
o:
	if l3 <= v {
		goto M
	}
	vh = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = base.I32_trunc_sat_f64_u(vh)
	ta = base.B2i32(v < 0)
	if v < 0 {
		goto O
	}
	pr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if pr != 195 {
		goto O
	}
	iV = c + bw
	tb = *(*int32)(unsafe.Add(a, uint32(iV)))
	if tb <= v {
		goto O
	}
	iX = iV + v
iR:
	td = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+4)))
	d5 = base.F64_convert_i32_u(td)
bu:
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a4
	e0 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a4
	ps = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e0
	te = Fn10151(m, b+1152, b+1136)
	a = m.M
	switch te {
	case 0, 2:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	if base.B2i32(bR != 0)|base.B2i32(cC != 0) != 0 {
		goto iS
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = pw
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a5
	px = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = py
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a5
	Fn8825(m, b+1728, b+1120, l2, l3, b+1104)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e2
	pz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e1
	Fn9136(m, b+1728, b+1088, b+1072, b+1056, 14)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
iT:
	p2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = p3
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if l3 <= cQ {
		n = cQ
		goto p
	}
	vj = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	i6 = base.I32_trunc_sat_f64_u(vj)
	i7 = c + i6
	p4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1688)))
	w = cQ
iU:
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if p4 != 195 {
		goto iV
	}
	if -1 < w {
		goto iW
	}
iV:
	d6 = base.F64_convert_i32_s(i8)
iX:
	ah = base.F64_convert_i32_s(w)
	tv = base.B2i32(w < 0)
	if w < 0 {
		goto bv
	}
	if base.F64_gt(d6, ah) == 0 {
		goto bv
	}
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) != 0 {
		d8 = ah
		goto bw
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		i9 = 0
		goto iY
	}
	mb = float64(4.294967296e+09)
	d7 = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), mb)), ah)
	if base.F64_lt(d7, float64(0)) != 0 {
		goto iZ
	}
	mc = d7
i0:
	i9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mc))
iY:
	d8 = base.F64_convert_i32_s(i9)
bw:
	ja = c + base.I32_trunc_sat_f64_u(base.F64_add(d8, base.F64_convert_i32_u(i6)))
i1:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+4)))
	cR = tw
i2:
	if 32 < cR {
		n = w
		goto p
	}
	jd = cR + -9
	if 23 < uint32(jd) {
		n = w
		goto p
	}
	if int32(1)<<(uint(jd)%32)&8388627 == 0 {
		n = w
		goto p
	}
	je = w + 1
	if l3 != je {
		w = je
		goto iU
	}
	goto bo
bx:
	d3 = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(d3, float64(0)) != 0 {
		goto i3
	}
	iR = 2147483647
i4:
	if base.F64_ne(d3, d3) != 0 {
		goto i5
	}
	iS = iR
i6:
	cM = iS
	goto iH
iB:
	lV = base.F64_convert_i32_s(iO)
	if base.F64_lt(base.F64_convert_i32_u(u), lV) == 0 {
		d0 = lV
		goto iC
	}
	iQ = iN + u
	goto iG
bq:
	if u < 0 {
		goto bx
	}
	if base.F64_le(d0, af) != 0 {
		goto bx
	}
	d2 = af
	goto br
iE:
	lX = base.F64_add(d1, lW)
	goto iF
i3:
	iR = -2147483648
	goto i4
i5:
	iS = 0
	goto i6
O:
	tc = *(*int32)(unsafe.Add(a, uint32(c+bw)))
	lY = base.F64_convert_i32_s(tc)
	ag = base.F64_convert_i32_s(v)
	if v < 0 {
		goto by
	}
	if base.F64_lt(ag, lY) == 0 {
		goto by
	}
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) != 0 {
		l6 = ag
		goto i7
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		iW = 0
		goto i8
	}
	lZ = float64(4.294967296e+09)
	d4 = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), lZ)), ag)
	if base.F64_lt(d4, float64(0)) != 0 {
		goto i9
	}
	l5 = d4
ja:
	iW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l5))
i8:
	l6 = base.F64_convert_i32_s(iW)
i7:
	l8 = base.F64_add(l6, base.F64_convert_i32_u(bw))
jb:
	iX = c + base.I32_trunc_sat_f64_u(l8)
	goto iR
by:
	l7 = math.Float64frombits(uint64(0x7ff8000000000000))
	if v < 0 {
		d5 = l7
		goto bu
	}
	if base.F64_ge(ag, lY) != 0 {
		d5 = l7
		goto bu
	}
	l8 = base.F64_add(ag, base.F64_convert_i32_u(bw))
	goto jb
i9:
	l5 = base.F64_add(d4, lZ)
	goto ja
iS:
	pD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pE
	Fn9153(m, b+1728, b+1040, l2, l3)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 72
	vi = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	iY = base.I32_trunc_sat_f64_u(vi)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(iY)
	if 80 < aT {
		goto jc
	}
	if aT == 67 {
		goto bz
	}
	if base.B2i32(aT == 72) == 0 {
		goto bA
	}
	ti = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(ti) < 2 {
		goto bB
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if 1 < uint32(tj) {
		goto jd
	}
bB:
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e7
P:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e8
Q:
	pO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pT
	Fn9136(m, b+1728, b+960, b+944, b+928, 14)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = pX
	cP = c + iY
	tr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if tr == 0 {
		goto R
	}
	ts = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if ts == 0 {
		goto R
	}
	tt = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(c+tt)))
	if aB == 0 {
		goto R
	}
	if 18444492273895866367 < uint64(aB) {
		goto je
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aB
S:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fc
	pY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fb
	Fn9136(m, b+1728, b+912, b+896, b+880, 14)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	goto iT
bA:
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e5
	e6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e6
	pK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = pK
	Fn9290(m, b+1728, b+992, b+976)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pN
	goto Q
jf:
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if i0 != -1 {
		cO = i0
		goto bC
	}
	bO = float64(0)
	tm = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c+(tm-bx)+-4)))
	if by < 0 {
		G = bO
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if -1 < cN {
		goto jg
	}
	if by < bx {
		G = bO
		goto q
	}
	i1 = by - bx
	if 0 <= i1 {
		i2 = i1
		goto bD
	}
	G = bO
q:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto bE
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto bE
	}
	cO = base.I32_trunc_sat_f64_s(G)
bC:
	if 2 <= uint32(cO) {
		goto jh
	}
	bS = 0
	l9 = float64(0)
ji:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bS
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pJ
	goto Q
jd:
	tl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(c+tl)+8))
	if aA == 0 {
		goto bB
	}
	if 18444492273895866367 < uint64(aA) {
		goto jj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aA
	goto P
bz:
	e3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e3
	e4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e4
	pF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pF
	Fn9060(m, b+1728, b+1024, b+1008)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pI
	goto Q
jc:
	if aT == 81 {
		goto jf
	}
	if base.B2i32(aT == 195) == 0 {
		goto bA
	}
	goto bz
jj:
	if aA&4398046511104 != 0 {
		iZ = b + 1728
		*(*int64)(unsafe.Add(a, uint32(iZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(iZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aA)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = int64(uint64(aA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(base.I32_wrap_i64(aA))
	goto P
bD:
	G = base.F64_convert_i32_u(i2)
	goto q
jg:
	if by < cN+bx {
		G = bO
		goto q
	}
	i2 = cN
	goto bD
bE:
	if base.F64_lt(G, float64(0)) != 0 {
		goto jk
	}
	i3 = 2147483647
jl:
	if base.F64_ne(G, G) != 0 {
		goto jm
	}
	i4 = i3
jn:
	cO = i4
	goto bC
jk:
	i3 = -2147483648
	goto jl
jm:
	i4 = 0
	goto jn
jh:
	tn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(c+tn)+5)))
	bS = 1
	l9 = base.F64_convert_i32_u(to)
	goto ji
R:
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fa
	goto S
je:
	if aB&4398046511104 != 0 {
		i5 = b + 1728
		*(*int64)(unsafe.Add(a, uint32(i5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = int64(uint64(aB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(base.I32_wrap_i64(aB))
	goto S
p:
	if l3 <= n {
		goto bo
	}
	vk = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = base.I32_trunc_sat_f64_u(vk)
	tx = base.B2i32(n < 0)
	if n < 0 {
		goto T
	}
	p5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if p5 != 195 {
		goto T
	}
	jf = c + bz
	ty = *(*int32)(unsafe.Add(a, uint32(jf)))
	if ty <= n {
		goto T
	}
	jj = jf + n
jo:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(jk)
	cS = jk
jp:
	if cS == 44 {
		goto jq
	}
	if cS != 125 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p7
	goto b
bF:
	d9 = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(d9, float64(0)) != 0 {
		goto jr
	}
	jb = 2147483647
js:
	if base.F64_ne(d9, d9) != 0 {
		goto jt
	}
	jc = jb
ju:
	cR = jc
	goto i2
iW:
	ma = base.F64_convert_i32_s(i8)
	if base.F64_lt(base.F64_convert_i32_u(w), ma) == 0 {
		d6 = ma
		goto iX
	}
	ja = i7 + w
	goto i1
bv:
	if w < 0 {
		goto bF
	}
	if base.F64_le(d6, ah) != 0 {
		goto bF
	}
	d8 = ah
	goto bw
iZ:
	mc = base.F64_add(d7, mb)
	goto i0
jr:
	jb = -2147483648
	goto js
jt:
	jc = 0
	goto ju
T:
	tz = *(*int32)(unsafe.Add(a, uint32(c+bz)))
	md = base.F64_convert_i32_s(tz)
	ai = base.F64_convert_i32_s(n)
	if n < 0 {
		goto bG
	}
	if base.F64_lt(ai, md) == 0 {
		goto bG
	}
	if base.F64_lt(base.F64_abs(ai), float64(9.223372036854776e+18)) != 0 {
		mg = ai
		goto jv
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ai)&9223372036854775807 {
		jg = 0
		goto jw
	}
	me = float64(4.294967296e+09)
	ea = base.F64_copysign(base.F64_sub(ai, base.F64_mul(base.F64_trunc(base.F64_mul(ai, float64(2.3283064365386963e-10))), me)), ai)
	if base.F64_lt(ea, float64(0)) != 0 {
		goto jx
	}
	mf = ea
jy:
	jg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mf))
jw:
	mg = base.F64_convert_i32_s(jg)
jv:
	mh = base.F64_add(mg, base.F64_convert_i32_u(bz))
jz:
	jj = c + base.I32_trunc_sat_f64_u(mh)
	goto jo
bG:
	if n < 0 {
		goto jA
	}
	if base.F64_ge(ai, md) == 0 {
		goto jB
	}
jA:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	eb = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(eb, float64(0)) != 0 {
		goto jC
	}
	jh = 2147483647
jD:
	if base.F64_ne(eb, eb) != 0 {
		goto jE
	}
	ji = jh
jF:
	cS = ji
	goto jp
jx:
	mf = base.F64_add(ea, me)
	goto jy
jB:
	mh = base.F64_add(ai, base.F64_convert_i32_u(bz))
	goto jz
jC:
	jh = -2147483648
	goto jD
jE:
	ji = 0
	goto jF
jq:
	bu = n + 1
	goto h0
jG:
	if cZ != 93 {
		goto jH
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	goto b
dG:
	qc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qd
	Fn9153(m, b+1728, b+688, l2, l3)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 72
	vm = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	jm = base.I32_trunc_sat_f64_u(vm)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(jm)
	if 80 < aU {
		goto jI
	}
	if aU == 67 {
		goto bH
	}
	if base.B2i32(aU == 72) == 0 {
		goto bI
	}
	tG = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(tG) < 2 {
		goto bJ
	}
	tH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 < uint32(tH) {
		goto jJ
	}
bJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fh
U:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fi
V:
	qn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qo
	vn = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	Fn10120(m, b+1728, base.I32_trunc_sat_f64_u(vn), b+608)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = aV
	cW = c + jm
	tO = *(*int32)(unsafe.Add(a, uint32(cW)))
	if tO == 0 {
		goto W
	}
	tP = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if tP == 0 {
		goto W
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(c+tQ)))
	if aD == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(aD) {
		goto jK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aD
bK:
	mj = aV
jL:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fl
	Fn10120(m, b+1728, base.I32_trunc_sat_f64_u(mj), b+592)
	a = m.M
	goto dH
bI:
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ff
	fg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	qj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	qk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = qj
	Fn9290(m, b+1728, b+640, b+624)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qm
	goto V
jM:
	jo = *(*int32)(unsafe.Add(a, uint32(az)))
	if jo != -1 {
		cV = jo
		goto bL
	}
	bP = float64(0)
	tK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c+(tK-bA)+-4)))
	if bB < 0 {
		H = bP
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if -1 < cU {
		goto jN
	}
	if bB < bA {
		H = bP
		goto r
	}
	jp = bB - bA
	if 0 <= jp {
		jq = jp
		goto bM
	}
	H = bP
r:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto bN
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto bN
	}
	cV = base.I32_trunc_sat_f64_s(H)
bL:
	if 2 <= uint32(cV) {
		goto jO
	}
	bT = 0
	mi = float64(0)
jP:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bT
	qi = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qi
	goto V
jJ:
	tJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(c+tJ)+8))
	if aC == 0 {
		goto bJ
	}
	if 18444492273895866367 < uint64(aC) {
		goto jQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aC
	goto U
bH:
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fd
	fe = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fe
	qe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qe
	Fn9060(m, b+1728, b+672, b+656)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qh
	goto V
jI:
	if aU == 81 {
		goto jM
	}
	if base.B2i32(aU == 195) == 0 {
		goto bI
	}
	goto bH
jQ:
	if aC&4398046511104 != 0 {
		jn = b + 1728
		*(*int64)(unsafe.Add(a, uint32(jn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto U
bM:
	H = base.F64_convert_i32_u(jq)
	goto r
jN:
	if bB < cU+bA {
		H = bP
		goto r
	}
	jq = cU
	goto bM
bN:
	if base.F64_lt(H, float64(0)) != 0 {
		goto jR
	}
	jr = 2147483647
jS:
	if base.F64_ne(H, H) != 0 {
		goto jT
	}
	js = jr
jU:
	cV = js
	goto bL
jR:
	jr = -2147483648
	goto jS
jT:
	js = 0
	goto jU
jO:
	tL = *(*int32)(unsafe.Add(a, uint32(az)+4))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(c+tL)+5)))
	bT = 1
	mi = base.F64_convert_i32_u(tM)
	goto jP
W:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fk
	goto bK
jK:
	if aD&4398046511104 != 0 {
		jt = b + 1728
		*(*int64)(unsafe.Add(a, uint32(jt)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jt))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
		vo = *(*float64)(unsafe.Add(a, uint32(b)+1680))
		mj = vo
		goto jL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = int64(uint64(aD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(base.I32_wrap_i64(aD))
	goto bK
i:
	if l3 <= o {
		goto dR
	}
	vq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = base.I32_trunc_sat_f64_u(vq)
	tT = base.B2i32(o < 0)
	if o < 0 {
		goto X
	}
	qs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if qs != 195 {
		goto X
	}
	jD = c + bC
	tU = *(*int32)(unsafe.Add(a, uint32(jD)))
	if tU <= o {
		goto X
	}
	jH = jD + o
jV:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(jI)
	cZ = jI
jW:
	if cZ != 44 {
		goto jG
	}
	jl = o + 1
	goto dF
bO:
	ef = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ef, float64(0)) != 0 {
		goto jX
	}
	jz = 2147483647
jY:
	if base.F64_ne(ef, ef) != 0 {
		goto jZ
	}
	jA = jz
j0:
	cY = jA
	goto dQ
dK:
	mk = base.F64_convert_i32_s(jw)
	if base.F64_lt(base.F64_convert_i32_u(x), mk) == 0 {
		ec = mk
		goto dL
	}
	jy = jv + x
	goto dP
az:
	if x < 0 {
		goto bO
	}
	if base.F64_le(ec, aj) != 0 {
		goto bO
	}
	ee = aj
	goto aA
dN:
	mm = base.F64_add(ed, ml)
	goto dO
jX:
	jz = -2147483648
	goto jY
jZ:
	jA = 0
	goto j0
X:
	tV = *(*int32)(unsafe.Add(a, uint32(c+bC)))
	mn = base.F64_convert_i32_s(tV)
	ak = base.F64_convert_i32_s(o)
	if o < 0 {
		goto bP
	}
	if base.F64_lt(ak, mn) == 0 {
		goto bP
	}
	if base.F64_lt(base.F64_abs(ak), float64(9.223372036854776e+18)) != 0 {
		mq = ak
		goto j1
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(ak)&9223372036854775807 {
		jE = 0
		goto j2
	}
	mo = float64(4.294967296e+09)
	eg = base.F64_copysign(base.F64_sub(ak, base.F64_mul(base.F64_trunc(base.F64_mul(ak, float64(2.3283064365386963e-10))), mo)), ak)
	if base.F64_lt(eg, float64(0)) != 0 {
		goto j3
	}
	mp = eg
j4:
	jE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mp))
j2:
	mq = base.F64_convert_i32_s(jE)
j1:
	mr = base.F64_add(mq, base.F64_convert_i32_u(bC))
j5:
	jH = c + base.I32_trunc_sat_f64_u(mr)
	goto jV
bP:
	if o < 0 {
		goto j6
	}
	if base.F64_ge(ak, mn) == 0 {
		goto j7
	}
j6:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 9221120237041090560
	eh = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(eh, float64(0)) != 0 {
		goto j8
	}
	jF = 2147483647
j9:
	if base.F64_ne(eh, eh) != 0 {
		goto ka
	}
	jG = jF
kb:
	cZ = jG
	goto jW
j3:
	mp = base.F64_add(eg, mo)
	goto j4
j7:
	mr = base.F64_add(ak, base.F64_convert_i32_u(bC))
	goto j5
j8:
	jF = -2147483648
	goto j9
ka:
	jG = 0
	goto kb
jH:
	Fn10017(m, 44, 53960)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	mw = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -1 {
		ej = mw
		goto u
	}
	if base.F64_ge(al, ms) != 0 {
		ej = mw
		goto u
	}
	mx = base.F64_add(al, base.F64_convert_i32_u(bD))
	goto dE
dC:
	mu = base.F64_add(ei, mt)
	goto dD
dj:
	jL = base.I32_trunc_sat_f64_u(my)
	jM = c + jL
	qv = int64(*(*int32)(unsafe.Add(a, uint32(jM))))
	if qv <= base.I64_extend_i32_u(c0) {
		bE = jL
		goto dk
	}
	jO = jM + c0
	goto dq
as:
	mD = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -2 {
		el = mD
		goto at
	}
	if base.F64_ge(am, mz) != 0 {
		el = mD
		goto at
	}
	mE = base.F64_add(am, base.F64_convert_i32_u(bE))
	goto dp
dn:
	mB = base.F64_add(ek, mA)
	goto do
ds:
	jP = base.I32_trunc_sat_f64_u(mF)
	jQ = c + jP
	qy = int64(*(*int32)(unsafe.Add(a, uint32(jQ))))
	if qy <= base.I64_extend_i32_u(c1) {
		bF = jP
		goto dt
	}
	jS = jQ + c1
	goto dz
au:
	mK = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -3 {
		en = mK
		goto av
	}
	if base.F64_ge(an, mG) != 0 {
		en = mK
		goto av
	}
	mL = base.F64_add(an, base.F64_convert_i32_u(bF))
	goto dy
dw:
	mI = base.F64_add(em, mH)
	goto dx
ar:
	mQ = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -1 {
		ep = mQ
		goto t
	}
	if base.F64_ge(ao, mM) != 0 {
		ep = mQ
		goto t
	}
	mR = base.F64_add(ao, base.F64_convert_i32_u(bG))
	goto dh
df:
	mO = base.F64_add(eo, mN)
	goto dg
cW:
	jV = base.I32_trunc_sat_f64_u(mS)
	jW = c + jV
	qC = int64(*(*int32)(unsafe.Add(a, uint32(jW))))
	if qC <= base.I64_extend_i32_u(c2) {
		bH = jV
		goto cX
	}
	jY = jW + c2
	goto c3
al:
	mX = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -2 {
		er = mX
		goto am
	}
	if base.F64_ge(ap, mT) != 0 {
		er = mX
		goto am
	}
	mY = base.F64_add(ap, base.F64_convert_i32_u(bH))
	goto c2
c0:
	mV = base.F64_add(eq, mU)
	goto c1
c5:
	jZ = base.I32_trunc_sat_f64_u(mZ)
	j0 = c + jZ
	qF = int64(*(*int32)(unsafe.Add(a, uint32(j0))))
	if qF <= base.I64_extend_i32_u(c3) {
		bI = jZ
		goto c6
	}
	j2 = j0 + c3
	goto dc
an:
	m4 = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -3 {
		et = m4
		goto ao
	}
	if base.F64_ge(aq, m0) != 0 {
		et = m4
		goto ao
	}
	m5 = base.F64_add(aq, base.F64_convert_i32_u(bI))
	goto db
c9:
	m2 = base.F64_add(es, m1)
	goto da
ab:
	na = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -1 {
		ev = na
		goto ac
	}
	if base.F64_ge(ar, m6) != 0 {
		ev = na
		goto ac
	}
	nb = base.F64_add(ar, base.F64_convert_i32_u(bJ))
	goto cc
ca:
	m8 = base.F64_add(eu, m7)
	goto cb
cf:
	j5 = base.I32_trunc_sat_f64_u(nc)
	j6 = c + j5
	qJ = int64(*(*int32)(unsafe.Add(a, uint32(j6))))
	if qJ <= base.I64_extend_i32_u(c4) {
		bK = j5
		goto cg
	}
	j8 = j6 + c4
	goto cm
ad:
	nh = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -2 {
		ex = nh
		goto ae
	}
	if base.F64_ge(as, nd) != 0 {
		ex = nh
		goto ae
	}
	ni = base.F64_add(as, base.F64_convert_i32_u(bK))
	goto cl
cj:
	nf = base.F64_add(ew, ne)
	goto ck
co:
	j9 = base.I32_trunc_sat_f64_u(nj)
	ka = c + j9
	qM = int64(*(*int32)(unsafe.Add(a, uint32(ka))))
	if qM <= base.I64_extend_i32_u(c5) {
		bL = j9
		goto cp
	}
	kc = ka + c5
	goto cv
af:
	no = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -3 {
		ez = no
		goto ag
	}
	if base.F64_ge(at, nk) != 0 {
		ez = no
		goto ag
	}
	np = base.F64_add(at, base.F64_convert_i32_u(bL))
	goto cu
cs:
	nm = base.F64_add(ey, nl)
	goto ct
cx:
	kd = base.I32_trunc_sat_f64_u(nq)
	ke = c + kd
	qP = int64(*(*int32)(unsafe.Add(a, uint32(ke))))
	if qP <= base.I64_extend_i32_u(c6) {
		bM = kd
		goto cy
	}
	kg = ke + c6
	goto cE
ah:
	nv = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < -4 {
		eB = nv
		goto ai
	}
	if base.F64_ge(au, nr) != 0 {
		eB = nv
		goto ai
	}
	nw = base.F64_add(au, base.F64_convert_i32_u(bM))
	goto cD
cB:
	nt = base.F64_add(eA, ns)
	goto cC
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, X, Y, Z, aa, ab, ac, ad, ae, af, e, ag, f, ah, ai, n int64
	var aj, ak, al, am, an, ao int64
	var ap, b, j, p, q, D, E, c, F, aq, G, H, ar, I, J, r int32
	var K, L, g, as, k, l, o, s, t, u, N, O, at, au, v, av int32
	var P, w, aw, ax, ay, Q, x, R, az, aA int32
	var aB, S, y, d, T, z, U, A, B, V, C, aC, W, h, aD float64
	_ = aq
	i = 0
	ap = m.G0
	b = ap - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	p = j + l2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if l3 <= q {
		g = q
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(aB)
	E = j + D
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	c = q
i:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if X != 195 {
		goto j
	}
	if -1 < c {
		goto k
	}
j:
	y = base.F64_convert_i32_s(F)
l:
	d = base.F64_convert_i32_s(c)
	aq = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	if base.F64_gt(y, d) == 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		A = d
		goto d
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		G = 0
		goto m
	}
	T = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), T)), d)
	if base.F64_lt(z, float64(0)) != 0 {
		goto n
	}
	U = z
o:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
m:
	A = base.F64_convert_i32_s(G)
d:
	H = j + base.I32_trunc_sat_f64_u(base.F64_add(A, base.F64_convert_i32_u(D)))
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	r = ar
q:
	if 32 < r {
		g = c
		goto b
	}
	K = r + -9
	if 23 < uint32(K) {
		g = c
		goto b
	}
	if int32(1)<<(uint(K)%32)&8388627 == 0 {
		g = c
		goto b
	}
	L = c + 1
	if l3 != L {
		c = L
		goto i
	}
	g = l3
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	as = 0
	k = 2
	l = Fn10106(m, as, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	V = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = V
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	s = o + l
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(t) <= uint32(k) {
		v = o
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(u) <= uint32(k) {
		v = o
		goto e
	}
	if uint32(t) < uint32(u) {
		goto r
	}
	N = u
s:
	O = (N - k) << 3
	if O == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryFill(m, o+at+16, int32(0), O)
t:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	v = au
e:
	*(*int32)(unsafe.Add(a, uint32(v+l))) = k
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn8825(m, b+176, b+96, l2, l3, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	P = 0
	Fn10112(m, l, P, b+64)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	C = float64(0)
	w = j + l
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if aw == P {
		f = i
		h = C
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ax == 0 {
		f = i
		h = C
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ay)))
	if e == 0 {
		f = i
		h = C
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	f = 1
	h = base.F64_reinterpret_i64(e)
a:
	x = base.I32_wrap_i64(f)
	if x&-129 == 67 {
		goto g
	}
	if x < 6 {
		goto g
	}
	R = 0
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == R) == R {
		goto v
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(g)
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(az)
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn9528(m, b+160, b+48, b+32, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	aD = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Fn10112(m, base.I32_trunc_sat_f64_u(aD), 1, b)
	a = m.M
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 208
	return
h:
	B = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(B, float64(0)) != 0 {
		goto w
	}
	I = 2147483647
x:
	if base.F64_ne(B, B) != 0 {
		goto y
	}
	J = I
z:
	r = J
	goto q
k:
	S = base.F64_convert_i32_s(F)
	if base.F64_lt(base.F64_convert_i32_u(c), S) == 0 {
		y = S
		goto l
	}
	H = E + c
	goto p
c:
	if c < 0 {
		goto h
	}
	if base.F64_le(y, d) != 0 {
		goto h
	}
	A = d
	goto d
n:
	U = base.F64_add(z, T)
	goto o
w:
	I = -2147483648
	goto x
y:
	J = 0
	goto z
r:
	N = t
	goto s
f:
	return
u:
	if e&4398046511104 != 0 {
		Q = b + 144
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
		aC = *(*float64)(unsafe.Add(a, uint32(b)+144))
		f = ag
		h = aC
		goto a
	}
	W = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = W
	f = int64(uint64(e)>>43) & 255
	h = W
	goto a
}
func Fn9838(m *base.Module) int32 {
	return 35128696
}
