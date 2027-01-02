package p76

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p75"
	"unsafe"
)

func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g1, b, g2, g3, b3, c, j, g4, k, aR, g5, b4, b5, b6, g6, g7 int32
	var g8, b7, l, g9, n, aS, ha, b8, b9, ca, hb, hc, hd, he, cb, o int32
	var hf, p, aT, hg, cc, cd, ce, hh, hi, cf, q, hj, r, aU, hk, cg int32
	var ch, ci, hl, hm, cj, s, hn, t, aV, ho, ck, cl, cm, hp, hq, cn int32
	var co, cp, cq, i, u, hr, e, cr, hs, ht, hu, hv, hw, hx, hy, cs int32
	var hz, hA, ct, v, hB, w, aW, hC, cu, cv, cw, hD, hE, hF, hG, hH int32
	var hI, cx, x, hJ, y, aX, hK, cy, cz, cA, hL, hM, hN, hO, cB, z int32
	var hP, A, aY, hQ, cC, cD, cE, hR, hS, cF, B, hT, C, aZ, hU, cG int32
	var cH, cI, hV, hW, hX, hY, cJ, D, hZ, E, a0, h0, cK, cL, cM, h1 int32
	var cN, F, h2, G, a1, h3, cO, cP, cQ, h4, h5, h6, h7, cR, H, h8 int32
	var I, a2, h9, cS, cT, cU, ia, cV, J, ib, K, a3, ic, cW, cX, cY int32
	var id, ie, ig, L, N, cZ, ih, c0, O, ii, P, a4, ij, c1, c2, c3 int32
	var ik, il, im, in, io, c4, Q, ip, R, a5, iq, c5, c6, c7, ir, c8 int32
	var S, is, T, a6, it, c9, da, db, iu, iv, iw, dc, U, ix, V, a7 int32
	var iy, dd, de, df, iz, dg, W, iA, X, a8, iB, dh, di, dj, iC, iD int32
	var Y, Z, dk, iE, iF, dl, aa, iG, ab, a9, iH, dm, dn, do, iI, iJ int32
	var dp, ac, iK, ad, ba, iL, dq, dr, ds, iM, iN, dt, ae, iO, af, bb int32
	var iP, du, dv, dw, iQ, iR, dx, ag, iS, ah, bc, iT, dy, dz, dA, iU int32
	var iV, iW, dB, ai, iX, aj, bd, iY, dC, dD, dE, iZ, i0, i1, dF, ak int32
	var i2, al, be, i3, dG, dH, dI, i4, i5, i6, dJ, am, i7, an, bf, i8 int32
	var dK, dL, dM, i9, ja, dN, ao, jb, ap, bg, jc, dO, dP, dQ, jd, je int32
	var jf, dR, aq, jg, ar, bh, jh, dS, dT, dU, ji, jj, jk, dV, as, jl int32
	var at, bi, jm, dW, dX, dY, jn, jo, jp, dZ, au, jq, av, bj, jr, d0 int32
	var d1, d2, js, jt, ju, jv, d3, aw, jw, ax, bk, jx, d4, d5, d6, jy int32
	var d7, ay, jz, az, bl, jA, d8, d9, ea, jB, jC, jD, jE, eb, aA, jF int32
	var aB, bm, jG, ec, ed, ee, jH, jI, jJ, ef, aC, jK, aD, bn, jL, eg int32
	var eh, ei, jM, jN, ej, aE, jO, aF, bo, jP, ek, el, em, jQ, jR, en int32
	var aG, jS, aH, bp, jT, eo, ep, eq, jU, jV, er, bq, es, et, aI, jW int32
	var aJ, br, jX, eu, ev, ew, jY, jZ, j0, j1, ex, aK, j2, aL, bs, j3 int32
	var ey, ez, eA, j4, j5, eB, aM, j6, aN, bt, j7, eC, eD, eE, j8, j9 int32
	var ka, kb, eF, kc, eG, aO, kd, aP, bu, ke, eH, eI, eJ, kf, kg, kh int32
	var ki int32
	var d, kj, kk, kl, km, eK, eL, eM, kn, ko, kp, kq, kr, ks, kt, ku int64
	var bv, bw, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, eN, eO int64
	var eP, eQ, kH, kI, kJ, kK, eR, kL, eS, eT, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, eU, eV, eW, eX, eY, kU, kV, kW, kX, kY, eZ, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, e0, e1, k9, la, aQ, e2, e3, lb, lc int64
	var e4, ld, le, lf, lg, lh, li, lj, lk, e5, e6, ll, lm, e7, ln, lo int64
	var lp, lq, lr, e8, e9, ls, lt, lu, lv, lw, lx, fa, fb, ly, lz, fc int64
	var lA, lB, lC, lD, lE, lF, fd, fe, ff, fg, fh, fi, lG, lH, fj, lI int64
	var lJ, lK, lL, lM, lN, fk, fl, fm, fn, lO, lP, lQ, lR, fo, fp, lS int64
	var fq, fr, lT, fs, ft, fu, fv, lU, lV, lW, lX, lY, lZ, fw, fx, l4 int64
	var l5, l6, l7, fy, fz, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, fA, fB, mw int64
	var mx, my, mz, fC, fD, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK int64
	var mL, fE, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, bx, by, fF int64
	var fG, mX, mY, fH, mZ, m0, m1, m2, fI, fJ, fK, fL, m3, m4, m5, m6 int64
	var m7, m8, fM, fN, m9, na, nb, nc, nd, ne, fO, fP, fQ, fR, nf, ng int64
	var nh, ni, nj, nk, fS, fT, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw, fU, fV, nx, ny, nz, nA, nB, nC, fW, fX, fY, fZ, nD, nE int64
	var nF, nG, nH, nI, nJ, nK, nL, nM, f0, nN, nO, nP, nQ, nR, nS, nT int64
	var nU, nV, f1, f2, f3, f4, nW, nX, nY, nZ, n0, n1, bz, bA, f5, f6 int64
	var n2, n3, n4, n5, n6, n7, f7, n8, n9, oa, ob, oc, od, oe, of, og int64
	var oh, oi, oj, ok, bB, bC, ol, om, on, oo, f8, op, oq, or, os, ot int64
	var ou, ov, ow, bD, bE, ox, oy, oz, oA, f9, oB, oC, oD, oE, oF, oG int64
	var oH, oI, bF, bG, oJ, oK, oL, oM, bH, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, bI, bJ, oW, oX, oY, oZ, o0, o1, o2, o3, ga, gb, gc, gd int64
	var o4, o5, o6, o7, o8, o9, ge, gf, gg, gh, pa, pb, pc, pd, pe, pf int64
	var bK, bL, gi, gj, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int64
	var gk, gl, gm, gn, ps, pt, pu, pv, pw, px, py, pz, gp, gq, pA, pB int64
	var pC, pD, gr, gs, gt, gu, pE, pF, pG, pH, gv, pI, pJ, pK, pL, pM int64
	var pN, pO, pP, bM, bN, pQ, pR, pS, pT, gw, pU, pV, pW, pX, pY, pZ int64
	var p0, p1, bO, bP, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, bQ, bR int64
	var gx, gy, qc, qd, qe, qf, qg, qh, qi, qj, bS, bT, gz, gA, qk, ql int64
	var qm, qn, qo, qp, qq, qr, qs, qt, bU, bV, qu, qv, qw, qx, qy, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, bW, bX, gB, gC, qI, qJ, qK, qL int64
	var qM, qN, qO, qP, qQ, qR, bY, bZ, qS, qT, qU, qV, qW, qX, gD, g int64
	var gE, gF, qY, gG, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, b0 int64
	var b1, ra, rb, rc, rd, re, rf int64
	var rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, gH, gI, f, gJ float64
	var gK, b2, rs, rt, ru, gL, gM, rv, rw, h, gN, gO, rx, ry, rz, rA float64
	var rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, gP, gQ, rM, rN, rO float64
	var rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, gR, gS float64
	var r3, r4, gT, gU, r5, r6, gV, gW, r7, r8, r9, sa, sb, sc, sd, se float64
	var sf, sg, sh, si, sj, sk, gX, gY, sl, sm, gZ, g0, sn, so, sp, sq float64
	var sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB float64
	g1 = m.G0
	b = g1 - 5792
	m.G0 = b
	if 33030144 <= uint32(b+3744) {
		goto j
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g2-(b+3744)) < 131073 {
		goto j
	}
	Fn8678(m, b+3744)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = d
	b3 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	rg = *(*float64)(unsafe.Add(a, uint32(l2)))
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kj == 7 {
		goto ai
	}
	j = b3
aj:
	if j == 0 {
		k = b3
		goto ak
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = g4
ak:
	if k == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(aR)>>16) != k {
		goto k
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	b4 = c + g5
	b5 = aR & 65535
	b6 = b5 << 3
	kk = int64(*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kk
	rh = *(*float64)(unsafe.Add(a, uint32(b4+b6+aR&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rh
al:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eK
	Fn10157(m, b+3696, b+2984, 262944, 3329664)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = eM
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kq
	Fn9907(m, b+3376, b+2968)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	b7 = 0
	ri = *(*float64)(unsafe.Add(a, uint32(l2)))
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kr == 7 {
		goto am
	}
	l = b7
an:
	if l == 0 {
		n = b7
		goto ao
	}
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = g9
ao:
	if n == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[3])))
	if int32(uint32(aS)>>16) != n {
		goto l
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	b8 = c + ha
	b9 = aS & 65535
	ca = b9 << 3
	ks = int64(*(*uint8)(unsafe.Add(a, uint32(b8+b9+ca&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ks
	rj = *(*float64)(unsafe.Add(a, uint32(b8+ca+aS&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rj
ap:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bv
	Fn10157(m, b+3664, b+2936, 214544, 3329808)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kw
	Fn1049(m, b+3632, l1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kC
	Fn9870(m, b+3376, b+2920, b+2904, b+2888)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cb = 0
	rk = *(*float64)(unsafe.Add(a, uint32(l2)))
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kD == 7 {
		goto aq
	}
	o = cb
ar:
	if o == 0 {
		p = cb
		goto as
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = hf
as:
	if p == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(aT)>>16) != p {
		goto m
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	cc = c + hg
	cd = aT & 65535
	ce = cd << 3
	kE = int64(*(*uint8)(unsafe.Add(a, uint32(cc+cd+ce&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kE
	rl = *(*float64)(unsafe.Add(a, uint32(cc+ce+aT&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rl
at:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eN
	Fn10157(m, b+3376, b+2856, 263368, 3330024)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eP
	cf = 0
	rm = *(*float64)(unsafe.Add(a, uint32(l2)))
	kH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kH == 7 {
		goto au
	}
	q = cf
av:
	if q == 0 {
		r = cf
		goto aw
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = hj
aw:
	if r == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[5])))
	if int32(uint32(aU)>>16) != r {
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	cg = c + hk
	ch = aU & 65535
	ci = ch << 3
	kI = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ch+ci&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kI
	rn = *(*float64)(unsafe.Add(a, uint32(cg+ci+aU&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rn
ax:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eR
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = kL
	if base.I32_wrap_i64(eR) == 0 {
		goto ay
	}
	eS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eS
	eT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eT
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eT
	Fn9166(m, b+3376, b+2824, 263368, b+2808, 3330168, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kP
	cj = 0
	ro = *(*float64)(unsafe.Add(a, uint32(l2)))
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kQ == 7 {
		goto az
	}
	s = cj
aA:
	if s == 0 {
		t = cj
		goto aB
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = hn
aB:
	if t == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[6])))
	if int32(uint32(aV)>>16) != t {
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ck = c + ho
	cl = aV & 65535
	cm = cl << 3
	kR = int64(*(*uint8)(unsafe.Add(a, uint32(ck+cl+cm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kR
	rp = *(*float64)(unsafe.Add(a, uint32(ck+cm+aV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rp
aC:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = eU
	Fn10157(m, b+3376, b+2776, 262944, 3330312)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eW
	cn = 0
	co = Fn10106(m, cn, 2)
	a = m.M
	cp = c + co
	*(*int32)(unsafe.Add(a, uint32(cp))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(l1)
	cq = c + l1
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+1072)))
	rq = *(*float64)(unsafe.Add(a, uint32(cq)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(co)
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eY
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kU
	i = b + 3344
	u = b + 2760
	hr = m.G0
	e = hr - 48
	m.G0 = e
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if cr == 6 {
		goto aD
	}
	if cr != 33 {
		goto aE
	}
	kV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = kW
	Fn8721(m, e+32, e+16)
	a = m.M
	kX = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = kY
	Fn8779(m, i, e)
	a = m.M
p:
	m.G0 = e + 48
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(eZ+-1) {
		goto aF
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	gI = float64(0)
	if base.F64_gt(gH, gI)|base.F64_lt(gH, gI) == 1 {
		goto q
	}
r:
	Fn10017(m, 42, 243456)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ai:
	j = base.I32_trunc_sat_f64_u(rg)
	goto aj
k:
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = km
	Fn9162(m, b+3376, b+3000, 245536, 3329592)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto al
am:
	l = base.I32_trunc_sat_f64_u(ri)
	goto an
l:
	kt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ku
	Fn9162(m, b+3376, b+2952, 268152, 3329736)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto ap
aq:
	o = base.I32_trunc_sat_f64_u(rk)
	goto ar
m:
	kF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = kG
	Fn9162(m, b+3376, b+2872, 245536, 3329952)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto at
au:
	q = base.I32_trunc_sat_f64_u(rm)
	goto av
n:
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kK
	Fn9162(m, b+3376, b+2840, 245536, 3330096)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto ax
c:
	dl = 0
	rV = *(*float64)(unsafe.Add(a, uint32(l2)))
	nS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nS == 7 {
		goto aG
	}
	aa = dl
aH:
	if aa == 0 {
		ab = dl
		goto aI
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = iG
aI:
	if ab == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[7])))
	if int32(uint32(a9)>>16) != ab {
		goto s
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	dm = c + iH
	dn = a9 & 65535
	do = dn << 3
	nT = int64(*(*uint8)(unsafe.Add(a, uint32(dm+dn+do&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nT
	rW = *(*float64)(unsafe.Add(a, uint32(dm+do+a9&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rW
aJ:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f1
	Fn10157(m, b+3376, b+1816, 245768, 3331968)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = f3
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = nX
	dp = 0
	rX = *(*float64)(unsafe.Add(a, uint32(l2)))
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nY == 7 {
		goto aK
	}
	ac = dp
aL:
	if ac == 0 {
		ad = dp
		goto aM
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = iK
aM:
	if ad == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[8])))
	if int32(uint32(ba)>>16) != ad {
		goto t
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	dq = c + iL
	dr = ba & 65535
	ds = dr << 3
	nZ = int64(*(*uint8)(unsafe.Add(a, uint32(dq+dr+ds&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nZ
	rY = *(*float64)(unsafe.Add(a, uint32(dq+ds+ba&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rY
aN:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bz
	f5 = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = f5
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bA
	n2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f5
	Fn9870(m, b+3376, b+1784, b+1768, b+1752)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	dt = 0
	rZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n4 == 7 {
		goto aO
	}
	ae = dt
aP:
	if ae == 0 {
		af = dt
		goto aQ
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = iO
aQ:
	if af == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[9])))
	if int32(uint32(bb)>>16) != af {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	du = c + iP
	dv = bb & 65535
	dw = dv << 3
	n5 = int64(*(*uint8)(unsafe.Add(a, uint32(du+dv+dw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = n5
	r0 = *(*float64)(unsafe.Add(a, uint32(du+dw+bb&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = r0
aR:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = f7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = n8
	if base.I32_wrap_i64(f7) == 0 {
		goto aS
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oc
	Fn9166(m, b+3376, b+1720, 263368, b+1704, 3332184, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = og
	dx = 0
	r1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	oh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oh == 7 {
		goto aT
	}
	ag = dx
aU:
	if ag == 0 {
		ah = dx
		goto aV
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = iS
aV:
	if ah == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[10])))
	if int32(uint32(bc)>>16) != ah {
		goto v
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	dy = c + iT
	dz = bc & 65535
	dA = dz << 3
	oi = int64(*(*uint8)(unsafe.Add(a, uint32(dy+dz+dA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = oi
	r2 = *(*float64)(unsafe.Add(a, uint32(dy+dA+bc&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = r2
aW:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bB
	ol = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oo
	Fn9870(m, b+3392, b+1672, b+1656, b+1640)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(f8+-1) {
		goto aX
	}
	gR = *(*float64)(unsafe.Add(a, uint32(l3)))
	gS = float64(0)
	if base.F64_gt(gR, gS)|base.F64_lt(gR, gS) == 1 {
		goto w
	}
b:
	dZ = 0
	sf = *(*float64)(unsafe.Add(a, uint32(l2)))
	po = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if po == 7 {
		goto aY
	}
	au = dZ
aZ:
	if au == 0 {
		av = dZ
		goto a0
	}
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(c+au)+6)))
	av = jq
a0:
	if av == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+av<<2&28)+uint32(_consts[11])))
	if int32(uint32(bj)>>16) != av {
		goto x
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c+au)+12))
	d0 = c + jr
	d1 = bj & 65535
	d2 = d1 << 3
	pp = int64(*(*uint8)(unsafe.Add(a, uint32(d0+d1+d2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pp
	sg = *(*float64)(unsafe.Add(a, uint32(d0+d2+bj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sg
a1:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gk
	Fn10157(m, b+3376, b+1144, 214584, 3332976)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gm
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pt
	Fn9881(m, b+3376, b+1128, b+1112)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cp)))
	if jv != 0 {
		goto a2
	}
	pu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = pv
	d3 = 0
	sh = *(*float64)(unsafe.Add(a, uint32(l2)))
	pw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pw == 7 {
		goto a3
	}
	aw = d3
a4:
	if aw == 0 {
		ax = d3
		goto a5
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(c+aw)+6)))
	ax = jw
a5:
	if ax == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+ax<<2&28)+uint32(_consts[12])))
	if int32(uint32(bk)>>16) != ax {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c+aw)+12))
	d4 = c + jx
	d5 = bk & 65535
	d6 = d5 << 3
	px = int64(*(*uint8)(unsafe.Add(a, uint32(d4+d5+d6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = px
	si = *(*float64)(unsafe.Add(a, uint32(d4+d6+bk&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = si
a6:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = gp
	d7 = 0
	sj = *(*float64)(unsafe.Add(a, uint32(l2)))
	pA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pA == 7 {
		goto a7
	}
	ay = d7
a8:
	if ay == 0 {
		az = d7
		goto a9
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay)+6)))
	az = jz
a9:
	if az == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+az<<2&28)+uint32(_consts[13])))
	if int32(uint32(bl)>>16) != az {
		goto z
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c+ay)+12))
	d8 = c + jA
	d9 = bl & 65535
	ea = d9 << 3
	pB = int64(*(*uint8)(unsafe.Add(a, uint32(d8+d9+ea&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pB
	sk = *(*float64)(unsafe.Add(a, uint32(d8+ea+bl&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sk
ba:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gr
	Fn10157(m, b+3376, b+1064, 245552, 3333192)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gu
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	pH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pG
	Fn9870(m, b+3376, b+1048, b+1032, b+1016)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
a2:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(gv+-1) {
		goto bb
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	gY = float64(0)
	if base.F64_gt(gX, gY)|base.F64_lt(gX, gY) == 1 {
		goto A
	}
f:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(gw+-1) {
		goto bc
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	g0 = float64(0)
	if base.F64_gt(gZ, g0)|base.F64_lt(gZ, g0) == 1 {
		goto B
	}
g:
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = p7
	ej = 0
	sp = *(*float64)(unsafe.Add(a, uint32(l2)))
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p8 == 7 {
		goto bd
	}
	aE = ej
be:
	if aE == 0 {
		aF = ej
		goto bf
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(c+aE)+6)))
	aF = jO
bf:
	if aF == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+aF<<2&28)+uint32(_consts[14])))
	if int32(uint32(bo)>>16) != aF {
		goto C
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c+aE)+12))
	ek = c + jP
	el = bo & 65535
	em = el << 3
	p9 = int64(*(*uint8)(unsafe.Add(a, uint32(ek+el+em&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = p9
	sq = *(*float64)(unsafe.Add(a, uint32(ek+em+bo&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sq
bg:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bQ
	gx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gx
	gy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	qc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gy
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qf
	Fn9876(m, b+3376, b+824, b+808, b+792, b+776)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	en = 0
	sr = *(*float64)(unsafe.Add(a, uint32(l2)))
	qg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qg == 7 {
		goto bh
	}
	aG = en
bi:
	if aG == 0 {
		aH = en
		goto bj
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c+aG)+6)))
	aH = jS
bj:
	if aH == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+aH<<2&28)+uint32(_consts[15])))
	if int32(uint32(bp)>>16) != aH {
		goto D
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+aG)+12))
	eo = c + jT
	ep = bp & 65535
	eq = ep << 3
	qh = int64(*(*uint8)(unsafe.Add(a, uint32(eo+ep+eq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = qh
	ss = *(*float64)(unsafe.Add(a, uint32(eo+eq+bp&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ss
bk:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bS
	gz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gz
	gA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gA
	qm = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qn
	Fn9876(m, b+3376, b+744, b+728, b+712, b+696)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	st = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	er = base.I32_trunc_sat_f64_u(st)
	bq = c + er
	es = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(es) < 2 {
		goto bl
	}
	qo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = qp
	et = 0
	su = *(*float64)(unsafe.Add(a, uint32(l2)))
	qq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qq == 7 {
		goto bm
	}
	aI = et
bn:
	if aI == 0 {
		aJ = et
		goto bo
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(c+aI)+6)))
	aJ = jW
bo:
	if aJ == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+aJ<<2&28)+uint32(_consts[16])))
	if int32(uint32(br)>>16) != aJ {
		goto E
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c+aI)+12))
	eu = c + jX
	ev = br & 65535
	ew = ev << 3
	qr = int64(*(*uint8)(unsafe.Add(a, uint32(eu+ev+ew&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = qr
	sv = *(*float64)(unsafe.Add(a, uint32(eu+ew+br&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sv
bp:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bU
	qu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qx
	Fn9870(m, b+3680, b+648, b+632, b+616)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if j0 == 0 {
		goto bq
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qB
	Fn9166(m, b+3712, b+600, 127112, b+584, 3333624, 1)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = qD
	ex = 0
	sw = *(*float64)(unsafe.Add(a, uint32(l2)))
	qE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qE == 7 {
		goto br
	}
	aK = ex
bs:
	if aK == 0 {
		aL = ex
		goto bt
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aK)+6)))
	aL = j2
bt:
	if aL == 0 {
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+aL<<2&28)+uint32(_consts[17])))
	if int32(uint32(bs)>>16) != aL {
		goto F
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c+aK)+12))
	ey = c + j3
	ez = bs & 65535
	eA = ez << 3
	qF = int64(*(*uint8)(unsafe.Add(a, uint32(ey+ez+eA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = qF
	sx = *(*float64)(unsafe.Add(a, uint32(ey+eA+bs&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sx
bu:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bW
	gB = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gB
	gC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	qI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gC
	qK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qL
	Fn9876(m, b+3376, b+552, b+536, b+520, b+504)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = qN
	eB = 0
	sy = *(*float64)(unsafe.Add(a, uint32(l2)))
	qO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qO == 7 {
		goto bv
	}
	aM = eB
bw:
	if aM == 0 {
		aN = eB
		goto bx
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aM)+6)))
	aN = j6
bx:
	if aN == 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+aN<<2&28)+uint32(_consts[18])))
	if int32(uint32(bt)>>16) != aN {
		goto G
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c+aM)+12))
	eC = c + j7
	eD = bt & 65535
	eE = eD << 3
	qP = int64(*(*uint8)(unsafe.Add(a, uint32(eC+eD+eE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = qP
	sz = *(*float64)(unsafe.Add(a, uint32(eC+eE+bt&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sz
by:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	qS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qX
	Fn9876(m, b+3376, b+472, b+456, b+440, b+424)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
bz:
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = q5
	eG = 0
	sA = *(*float64)(unsafe.Add(a, uint32(l2)))
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q6 == 7 {
		goto bA
	}
	aO = eG
bB:
	if aO == 0 {
		aP = eG
		goto bC
	}
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(c+aO)+6)))
	aP = kd
bC:
	if aP == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+aP<<2&28)+uint32(_consts[19])))
	if int32(uint32(bu)>>16) != aP {
		goto H
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c+aO)+12))
	eH = c + ke
	eI = bu & 65535
	eJ = eI << 3
	q7 = int64(*(*uint8)(unsafe.Add(a, uint32(eH+eI+eJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = q7
	sB = *(*float64)(unsafe.Add(a, uint32(eH+eJ+bu&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sB
I:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	ra = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rf
	Fn9876(m, l0, b+392, b+376, b+360, b+344)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
bD:
	m.G0 = b + 5792
	return
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	s = base.I32_trunc_sat_f64_u(ro)
	goto aA
o:
	kS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kT
	Fn9162(m, b+3376, b+2792, 245536, 3330240)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	rr = *(*float64)(unsafe.Add(a, uint32(u)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+base.I32_trunc_sat_f64_u(rr))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(hu)>>4) & 1)
	goto p
aE:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto p
q:
	Fn9120(m, b+3376, 8)
	a = m.M
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k4
	Fn10157(m, b+3648, b+2728, 376, 3330384)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = k8
	Fn9306(m, b+3376, b+2712, b+2696)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = -2251799813685248
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e1
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = e1
	Fn9895(m, b+3568, b+2680, b+2664, b+2648, 0, b+3336)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aQ
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	f = float64(1)
d:
	e2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = e2
	e3 = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e3
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e2
	Fn9906(m, b+3320, b+2632, b+2616)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	if 1 < uint64(e4+-1) {
		goto bE
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+3320))
	gK = float64(0)
	if base.F64_gt(gJ, gK)|base.F64_lt(gJ, gK) != 1 {
		goto h
	}
	goto c
aF:
	if eZ == 0 {
		goto r
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k0
	hv = Fn10003(m, b+2744)
	a = m.M
	if hv == 0 {
		goto r
	}
	goto q
h:
	b2 = float64(0)
	if base.F64_gt(f, b2)|base.F64_lt(f, b2) != 0 {
		h = b2
		goto i
	}
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = lg
	ct = 0
	rs = *(*float64)(unsafe.Add(a, uint32(l2)))
	lh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lh == 7 {
		goto bF
	}
	v = ct
bG:
	if v == 0 {
		w = ct
		goto bH
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = hB
bH:
	if w == 0 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+3330456+w<<2&28)))
	if int32(uint32(aW)>>16) != w {
		goto J
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	cu = c + hC
	cv = aW & 65535
	cw = cv << 3
	li = int64(*(*uint8)(unsafe.Add(a, uint32(cu+cv+cw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = li
	rt = *(*float64)(unsafe.Add(a, uint32(cu+cw+aW&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rt
bI:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = e5
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = lm
	Fn10157(m, b+3376, b+2568, 268768, 3330528)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = e7
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ln
	if base.I32_wrap_i64(e7) != 7 {
		goto K
	}
	ru = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.I32_trunc_sat_f64_u(ru) != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = 0
bJ:
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = e8
	e9 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e9
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e8
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = lu
	Fn9876(m, b+3376, b+2536, b+2520, b+2504, b+2488)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	fa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fa
	fb = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fb
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fb
	Fn9906(m, b+3272, b+2472, b+2456)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	if 1 < uint64(fc+-1) {
		goto bK
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+3272))
	gM = float64(0)
	if base.F64_gt(gL, gM)|base.F64_lt(gL, gM) == 1 {
		goto L
	}
	h = f
i:
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fh
	fi = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fi
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fh
	Fn9906(m, b+3240, b+2392, b+2376)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	if 1 < uint64(fj+-1) {
		goto bL
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+3240))
	gO = float64(0)
	if base.F64_gt(gN, gO)|base.F64_lt(gN, gO) == 1 {
		goto M
	}
N:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = m2
	rM = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	in = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rM))+12))
	if in == 0 {
		goto bM
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fI
	Fn10157(m, b+3376, b+328, 111680, 3331536)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fK
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = m4
	c4 = 0
	rN = *(*float64)(unsafe.Add(a, uint32(l2)))
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m5 == 7 {
		goto bN
	}
	Q = c4
bO:
	if Q == 0 {
		R = c4
		goto bP
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = ip
bP:
	if R == 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+3331608+R<<2&28)))
	if int32(uint32(a5)>>16) != R {
		goto O
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	c5 = c + iq
	c6 = a5 & 65535
	c7 = c6 << 3
	m6 = int64(*(*uint8)(unsafe.Add(a, uint32(c5+c6+c7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = m6
	rO = *(*float64)(unsafe.Add(a, uint32(c5+c7+a5&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rO
bQ:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = fM
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = na
	c8 = 0
	rP = *(*float64)(unsafe.Add(a, uint32(l2)))
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nb == 7 {
		goto bR
	}
	S = c8
bS:
	if S == 0 {
		T = c8
		goto bT
	}
	is = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = is
bT:
	if T == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+3331680+T<<2&28)))
	if int32(uint32(a6)>>16) != T {
		goto P
	}
	it = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	c9 = c + it
	da = a6 & 65535
	db = da << 3
	nc = int64(*(*uint8)(unsafe.Add(a, uint32(c9+da+db&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nc
	rQ = *(*float64)(unsafe.Add(a, uint32(c9+db+a6&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rQ
bU:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = fP
	fQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fQ
	fR = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fR
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ni = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nh
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fP
	Fn9933(m, b+3376, b+280, b+264, b+248, b+232, b+216)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = fT
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	Fn9870(m, b+3376, b+200, b+184, b+168)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = nq
	f = h
	goto d
bE:
	if e4 == 0 {
		goto h
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = le
	hA = Fn10003(m, b+2600)
	a = m.M
	if hA != 0 {
		goto c
	}
	goto h
bF:
	v = base.I32_trunc_sat_f64_u(rs)
	goto bG
J:
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = lk
	Fn9162(m, b+3376, b+2584, 268080, 3330456)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto bI
K:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = lp
	Fn10157(m, b+3520, b+2552, 268768, 3330600)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lr
	goto bJ
L:
	cx = 0
	rv = *(*float64)(unsafe.Add(a, uint32(l2)))
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lC == 7 {
		goto bV
	}
	x = cx
bW:
	if x == 0 {
		y = cx
		goto bX
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = hJ
bX:
	if y == 0 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[22])))
	if int32(uint32(aX)>>16) != y {
		goto Q
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	cy = c + hK
	cz = aX & 65535
	cA = cz << 3
	lD = int64(*(*uint8)(unsafe.Add(a, uint32(cy+cz+cA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lD
	rw = *(*float64)(unsafe.Add(a, uint32(cy+cA+aX&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rw
bY:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fd
	Fn10157(m, b+3376, b+2408, 262944, 3330744)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ff
	goto c
bK:
	if base.B2i32(fc == 0) != 0 {
		h = f
		goto i
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = lB
	hI = Fn10003(m, b+2440)
	a = m.M
	if hI == 0 {
		h = f
		goto i
	}
	goto L
bV:
	x = base.I32_trunc_sat_f64_u(rv)
	goto bW
Q:
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = lF
	Fn9162(m, b+3376, b+2424, 245536, 3330672)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto bY
M:
	cB = 0
	rx = *(*float64)(unsafe.Add(a, uint32(l2)))
	lK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lK == 7 {
		goto bZ
	}
	z = cB
b0:
	if z == 0 {
		A = cB
		goto b1
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = hP
b1:
	if A == 0 {
		goto R
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+3330816+A<<2&28)))
	if int32(uint32(aY)>>16) != A {
		goto R
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	cC = c + hQ
	cD = aY & 65535
	cE = cD << 3
	lL = int64(*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lL
	ry = *(*float64)(unsafe.Add(a, uint32(cC+cE+aY&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ry
b2:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fk
	Fn10157(m, b+3376, b+2328, 262944, 3330888)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = fm
	cF = 0
	rz = *(*float64)(unsafe.Add(a, uint32(l2)))
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lO == 7 {
		goto b3
	}
	B = cF
b4:
	if B == 0 {
		C = cF
		goto b5
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = hT
b5:
	if C == 0 {
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+3330960+C<<2&28)))
	if int32(uint32(aZ)>>16) != C {
		goto S
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	cG = c + hU
	cH = aZ & 65535
	cI = cH << 3
	lP = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lP
	rA = *(*float64)(unsafe.Add(a, uint32(cG+cI+aZ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rA
b6:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fo
	Fn10157(m, b+3376, b+2296, 262944, 3331032)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = lS
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = fr
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = fq
	rB = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	hX = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rB))+12))
	if hX == 0 {
		goto b7
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fs
	Fn10157(m, b+3376, b+2280, 111680, 3331104)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fu
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lV
	cJ = 0
	rC = *(*float64)(unsafe.Add(a, uint32(l2)))
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lW == 7 {
		goto b8
	}
	D = cJ
b9:
	if D == 0 {
		E = cJ
		goto ca
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = hZ
ca:
	if E == 0 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+3331176+E<<2&28)))
	if int32(uint32(a0)>>16) != E {
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	cK = c + h0
	cL = a0 & 65535
	cM = cL << 3
	lX = int64(*(*uint8)(unsafe.Add(a, uint32(cK+cL+cM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lX
	rD = *(*float64)(unsafe.Add(a, uint32(cK+cM+a0&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rD
cb:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = fw
	cN = 0
	rE = *(*float64)(unsafe.Add(a, uint32(l2)))
	l4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l4 == 7 {
		goto cc
	}
	F = cN
cd:
	if F == 0 {
		G = cN
		goto ce
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = h2
ce:
	if G == 0 {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+3331248+G<<2&28)))
	if int32(uint32(a1)>>16) != G {
		goto U
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	cO = c + h3
	cP = a1 & 65535
	cQ = cP << 3
	l5 = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = l5
	rF = *(*float64)(unsafe.Add(a, uint32(cO+cQ+a1&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rF
cf:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fy
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = l9
	Fn9881(m, b+3440, b+2232, b+2216)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	me = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mc
	Fn9876(m, b+3424, b+2200, b+2184, b+2168, b+2152)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mn
	Fn9870(m, b+3376, b+2136, b+2120, b+2104)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = mp
cg:
	mR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mS
	c0 = 0
	rK = *(*float64)(unsafe.Add(a, uint32(l2)))
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mT == 7 {
		goto ch
	}
	O = c0
ci:
	if O == 0 {
		P = c0
		goto cj
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = ii
cj:
	if P == 0 {
		goto V
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+3331464+P<<2&28)))
	if int32(uint32(a4)>>16) != P {
		goto V
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	c1 = c + ij
	c2 = a4 & 65535
	c3 = c2 << 3
	mU = int64(*(*uint8)(unsafe.Add(a, uint32(c1+c2+c3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mU
	rL = *(*float64)(unsafe.Add(a, uint32(c1+c3+a4&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rL
ck:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bx
	fF = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fF
	fG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bx
	mX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mX
	Fn9870(m, b+3192, b+1896, b+1880, b+1864)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	if 1 < uint64(fH+-1) {
		goto cl
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+3192))
	gQ = float64(0)
	if base.F64_gt(gP, gQ)|base.F64_lt(gP, gQ) == 1 {
		f = h
		goto d
	}
	goto c
bL:
	if fj == 0 {
		goto N
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lJ
	hO = Fn10003(m, b+2360)
	a = m.M
	if hO == 0 {
		goto N
	}
	goto M
bZ:
	z = base.I32_trunc_sat_f64_u(rx)
	goto b0
R:
	lM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lN
	Fn9162(m, b+3376, b+2344, 245536, 3330816)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto b2
b3:
	B = base.I32_trunc_sat_f64_u(rz)
	goto b4
S:
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lR
	Fn9162(m, b+3376, b+2312, 245536, 3330960)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto b6
b7:
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mr
	cR = 0
	rG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ms = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ms == 7 {
		goto cm
	}
	H = cR
cn:
	if H == 0 {
		I = cR
		goto co
	}
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = h8
co:
	if I == 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+3331320+I<<2&28)))
	if int32(uint32(a2)>>16) != I {
		goto W
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	cS = c + h9
	cT = a2 & 65535
	cU = cT << 3
	mt = int64(*(*uint8)(unsafe.Add(a, uint32(cS+cT+cU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mt
	rH = *(*float64)(unsafe.Add(a, uint32(cS+cU+a2&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rH
cp:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fA
	cV = 0
	rI = *(*float64)(unsafe.Add(a, uint32(l2)))
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mw == 7 {
		goto cq
	}
	J = cV
cr:
	if J == 0 {
		K = cV
		goto cs
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ib
cs:
	if K == 0 {
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+3331392+K<<2&28)))
	if int32(uint32(a3)>>16) != K {
		goto X
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	cW = c + ic
	cX = a3 & 65535
	cY = cX << 3
	mx = int64(*(*uint8)(unsafe.Add(a, uint32(cW+cX+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mx
	rJ = *(*float64)(unsafe.Add(a, uint32(cW+cY+a3&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rJ
ct:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fC
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mB
	Fn9881(m, b+3488, b+2056, b+2040)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mF = *(*int64)(unsafe.Add(a, uint32(l2)))
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = mE
	Fn9876(m, b+3472, b+2024, b+2008, b+1992, b+1976)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	L = Fn10049(m, cs, 72)
	a = m.M
	N = c + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mL
	Fn10109(m, L, cZ, b+1960)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3208)) = base.F64_convert_i32_u(L)
	fE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fE
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = mO
	Fn9301(m, b+3376, b+1944, b+1928)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = mQ
	goto cg
b8:
	D = base.I32_trunc_sat_f64_u(rC)
	goto b9
T:
	lY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lZ
	Fn9162(m, b+3376, b+2264, 279984, 3331176)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto cb
cc:
	F = base.I32_trunc_sat_f64_u(rE)
	goto cd
U:
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = l7
	Fn9162(m, b+3376, b+2248, 269600, 3331248)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto cf
cm:
	H = base.I32_trunc_sat_f64_u(rG)
	goto cn
W:
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mv
	Fn9162(m, b+3376, b+2088, 279984, 3331320)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto cp
cq:
	J = base.I32_trunc_sat_f64_u(rI)
	goto cr
X:
	my = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mz
	Fn9162(m, b+3376, b+2072, 269600, 3331392)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto ct
ch:
	O = base.I32_trunc_sat_f64_u(rK)
	goto ci
V:
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mW
	Fn9162(m, b+3376, b+1912, 269784, 3331464)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto ck
cl:
	if fH == 0 {
		goto c
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = m0
	im = Fn10003(m, b+1848)
	a = m.M
	if im != 0 {
		f = h
		goto d
	}
	goto c
bM:
	nr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ns
	dc = 0
	rR = *(*float64)(unsafe.Add(a, uint32(l2)))
	nt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nt == 7 {
		goto cu
	}
	U = dc
cv:
	if U == 0 {
		V = dc
		goto cw
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = ix
cw:
	if V == 0 {
		goto Y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+3331752+V<<2&28)))
	if int32(uint32(a7)>>16) != V {
		goto Y
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	dd = c + iy
	de = a7 & 65535
	df = de << 3
	nu = int64(*(*uint8)(unsafe.Add(a, uint32(dd+de+df&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nu
	rS = *(*float64)(unsafe.Add(a, uint32(dd+df+a7&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rS
cx:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fU
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ny
	dg = 0
	rT = *(*float64)(unsafe.Add(a, uint32(l2)))
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nz == 7 {
		goto cy
	}
	W = dg
cz:
	if W == 0 {
		X = dg
		goto cA
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = iA
cA:
	if X == 0 {
		goto Z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+3331824+X<<2&28)))
	if int32(uint32(a8)>>16) != X {
		goto Z
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	dh = c + iB
	di = a8 & 65535
	dj = di << 3
	nA = int64(*(*uint8)(unsafe.Add(a, uint32(dh+di+dj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nA
	rU = *(*float64)(unsafe.Add(a, uint32(dh+dj+a8&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = rU
cB:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fX
	fY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fY
	fZ = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fZ
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nF
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn9933(m, b+3376, b+120, b+104, b+88, b+72, b+56)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = nK
	Y = Fn10049(m, cs, 72)
	a = m.M
	Z = c + Y
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y + 16
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nM
	Fn10109(m, Y, dk, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3128)) = base.F64_convert_i32_u(Y)
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nP
	Fn9301(m, b+3376, b+24, b+8)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = nR
	f = h
	goto d
bN:
	Q = base.I32_trunc_sat_f64_u(rN)
	goto bO
O:
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = m8
	Fn9162(m, b+3376, b+312, 291856, 3331608)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto bQ
bR:
	S = base.I32_trunc_sat_f64_u(rP)
	goto bS
P:
	nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ne
	Fn9162(m, b+3376, b+296, 279984, 3331680)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto bU
cu:
	U = base.I32_trunc_sat_f64_u(rR)
	goto cv
Y:
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nw
	Fn9162(m, b+3376, b+152, 291856, 3331752)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto cx
cy:
	W = base.I32_trunc_sat_f64_u(rT)
	goto cz
Z:
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nC
	Fn9162(m, b+3376, b+136, 279984, 3331824)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto cB
aG:
	aa = base.I32_trunc_sat_f64_u(rV)
	goto aH
s:
	nU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nV
	Fn9162(m, b+3376, b+1832, 245536, 3331896)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto aJ
aK:
	ac = base.I32_trunc_sat_f64_u(rX)
	goto aL
t:
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = n1
	Fn9162(m, b+3376, b+1800, 268080, 3332040)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto aN
aO:
	ae = base.I32_trunc_sat_f64_u(rZ)
	goto aP
u:
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = n7
	Fn9162(m, b+3376, b+1736, 245536, 3332112)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto aR
bq:
	Fn10017(m, 42, 96824)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ag = base.I32_trunc_sat_f64_u(r1)
	goto aU
v:
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ok
	Fn9162(m, b+3376, b+1688, 269176, 3332256)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto aW
w:
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = os
	dB = 0
	r3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ot = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ot == 7 {
		goto cC
	}
	ai = dB
cD:
	if ai == 0 {
		aj = dB
		goto cE
	}
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	aj = iX
cE:
	if aj == 0 {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[23])))
	if int32(uint32(bd)>>16) != aj {
		goto aa
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	dC = c + iY
	dD = bd & 65535
	dE = dD << 3
	ou = int64(*(*uint8)(unsafe.Add(a, uint32(dC+dD+dE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ou
	r4 = *(*float64)(unsafe.Add(a, uint32(dC+dE+bd&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = r4
cF:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bD
	ox = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oA
	Fn9870(m, b+3096, b+1592, b+1576, b+1560)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	if 1 < uint64(f9+-1) {
		goto cG
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+3096))
	gU = float64(0)
	if base.F64_gt(gT, gU)|base.F64_lt(gT, gU) != 1 {
		goto b
	}
cH:
	oD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = oE
	dF = 0
	r5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	oF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oF == 7 {
		goto cI
	}
	ak = dF
cJ:
	if ak == 0 {
		al = dF
		goto cK
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	al = i2
cK:
	if al == 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[24])))
	if int32(uint32(be)>>16) != al {
		goto ab
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	dG = c + i3
	dH = be & 65535
	dI = dH << 3
	oG = int64(*(*uint8)(unsafe.Add(a, uint32(dG+dH+dI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = oG
	r6 = *(*float64)(unsafe.Add(a, uint32(dG+dI+be&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = r6
cL:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bF
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oM
	Fn9870(m, b+3376, b+1512, b+1496, b+1480)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bH
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = oN
	if 1 < uint64(bH+-1) {
		goto cM
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	gW = float64(0)
	if base.F64_gt(gV, gW)|base.F64_lt(gV, gW) != 1 {
		goto b
	}
cN:
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = oR
	dJ = 0
	r7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	oS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oS == 7 {
		goto cO
	}
	am = dJ
cP:
	if am == 0 {
		an = dJ
		goto cQ
	}
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = i7
cQ:
	if an == 0 {
		goto ac
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[25])))
	if int32(uint32(bf)>>16) != an {
		goto ac
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	dK = c + i8
	dL = bf & 65535
	dM = dL << 3
	oT = int64(*(*uint8)(unsafe.Add(a, uint32(dK+dL+dM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = oT
	r8 = *(*float64)(unsafe.Add(a, uint32(dK+dM+bf&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = r8
cR:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bI
	oW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = oZ
	Fn9870(m, b+3376, b+1432, b+1416, b+1400)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	dN = 0
	r9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	o0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o0 == 7 {
		goto cS
	}
	ao = dN
cT:
	if ao == 0 {
		ap = dN
		goto cU
	}
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao)+6)))
	ap = jb
cU:
	if ap == 0 {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[26])))
	if int32(uint32(bg)>>16) != ap {
		goto ad
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c+ao)+12))
	dO = c + jc
	dP = bg & 65535
	dQ = dP << 3
	o1 = int64(*(*uint8)(unsafe.Add(a, uint32(dO+dP+dQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = o1
	sa = *(*float64)(unsafe.Add(a, uint32(dO+dQ+bg&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sa
cV:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ga
	Fn10157(m, b+3376, b+1368, 267504, 3332616)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gc
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o5
	Fn9881(m, b+3376, b+1352, b+1336)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	dR = 0
	sb = *(*float64)(unsafe.Add(a, uint32(l2)))
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o6 == 7 {
		goto cW
	}
	aq = dR
cX:
	if aq == 0 {
		ar = dR
		goto cY
	}
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq)+6)))
	ar = jg
cY:
	if ar == 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+ar<<2&28)+uint32(_consts[27])))
	if int32(uint32(bh)>>16) != ar {
		goto ae
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c+aq)+12))
	dS = c + jh
	dT = bh & 65535
	dU = dT << 3
	o7 = int64(*(*uint8)(unsafe.Add(a, uint32(dS+dT+dU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = o7
	sc = *(*float64)(unsafe.Add(a, uint32(dS+dU+bh&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sc
cZ:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ge
	Fn10157(m, b+3376, b+1304, 214584, 3332760)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gg
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pb
	Fn9881(m, b+3376, b+1288, b+1272)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	dV = 0
	sd = *(*float64)(unsafe.Add(a, uint32(l2)))
	pc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pc == 7 {
		goto c0
	}
	as = dV
c1:
	if as == 0 {
		at = dV
		goto c2
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(c+as)+6)))
	at = jl
c2:
	if at == 0 {
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[28])))
	if int32(uint32(bi)>>16) != at {
		goto af
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c+as)+12))
	dW = c + jm
	dX = bi & 65535
	dY = dX << 3
	pd = int64(*(*uint8)(unsafe.Add(a, uint32(dW+dX+dY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pd
	se = *(*float64)(unsafe.Add(a, uint32(dW+dY+bi&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = se
c3:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bK
	gi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gi
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bL
	pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gi
	Fn9933(m, b+3376, b+1240, b+1224, b+1208, b+1192, b+1176)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pn
	goto bD
aX:
	if f8 == 0 {
		goto b
	}
	op = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oq
	iW = Fn10003(m, b+1624)
	a = m.M
	if iW == 0 {
		goto b
	}
	goto w
cC:
	ai = base.I32_trunc_sat_f64_u(r3)
	goto cD
aa:
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ow
	Fn9162(m, b+3376, b+1608, 281000, 3332328)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto cF
cG:
	if f9 == 0 {
		goto b
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = oC
	i1 = Fn10003(m, b+1544)
	a = m.M
	if i1 == 0 {
		goto b
	}
	goto cH
cI:
	ak = base.I32_trunc_sat_f64_u(r5)
	goto cJ
ab:
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = oI
	Fn9162(m, b+3376, b+1528, 280984, 3332400)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto cL
cM:
	if bH == 0 {
		goto b
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oP
	i6 = Fn10003(m, b+1464)
	a = m.M
	if i6 == 0 {
		goto b
	}
	goto cN
cO:
	am = base.I32_trunc_sat_f64_u(r7)
	goto cP
ac:
	oU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oV
	Fn9162(m, b+3376, b+1448, 268968, 3332472)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto cR
cS:
	ao = base.I32_trunc_sat_f64_u(r9)
	goto cT
ad:
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o3
	Fn9162(m, b+3376, b+1384, 268152, 3332544)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto cV
cW:
	aq = base.I32_trunc_sat_f64_u(sb)
	goto cX
ae:
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o9
	Fn9162(m, b+3376, b+1320, 268152, 3332688)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto cZ
c0:
	as = base.I32_trunc_sat_f64_u(sd)
	goto c1
af:
	pe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pf
	Fn9162(m, b+3376, b+1256, 281288, 3332832)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto c3
aY:
	au = base.I32_trunc_sat_f64_u(sf)
	goto aZ
x:
	pq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pr
	Fn9162(m, b+3376, b+1160, 268152, 3332904)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto a1
a3:
	aw = base.I32_trunc_sat_f64_u(sh)
	goto a4
y:
	py = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pz
	Fn9162(m, b+3376, b+1096, 227976, 3333048)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	goto a6
a7:
	ay = base.I32_trunc_sat_f64_u(sj)
	goto a8
z:
	pC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pD
	Fn9162(m, b+3376, b+1080, 245536, 3333120)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto ba
A:
	pK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = pL
	eb = 0
	sl = *(*float64)(unsafe.Add(a, uint32(l2)))
	pM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pM == 7 {
		goto c4
	}
	aA = eb
c5:
	if aA == 0 {
		aB = eb
		goto c6
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(c+aA)+6)))
	aB = jF
c6:
	if aB == 0 {
		goto ag
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+aB<<2&28)+uint32(_consts[29])))
	if int32(uint32(bm)>>16) != aB {
		goto ag
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c+aA)+12))
	ec = c + jG
	ed = bm & 65535
	ee = ed << 3
	pN = int64(*(*uint8)(unsafe.Add(a, uint32(ec+ed+ee&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pN
	sm = *(*float64)(unsafe.Add(a, uint32(ec+ee+bm&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = sm
c7:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bM
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pT
	Fn9870(m, b+3376, b+968, b+952, b+936)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto f
bb:
	if gv == 0 {
		goto f
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = pJ
	jE = Fn10003(m, b+1000)
	a = m.M
	if jE == 0 {
		goto f
	}
	goto A
c4:
	aA = base.I32_trunc_sat_f64_u(sl)
	goto c5
ag:
	pO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = pP
	Fn9162(m, b+3376, b+984, 227976, 3333264)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto c7
B:
	pW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = pX
	ef = 0
	sn = *(*float64)(unsafe.Add(a, uint32(l2)))
	pY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pY == 7 {
		goto c8
	}
	aC = ef
c9:
	if aC == 0 {
		aD = ef
		goto da
	}
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(c+aC)+6)))
	aD = jK
da:
	if aD == 0 {
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+aD<<2&28)+uint32(_consts[30])))
	if int32(uint32(bn)>>16) != aD {
		goto ah
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c+aC)+12))
	eg = c + jL
	eh = bn & 65535
	ei = eh << 3
	pZ = int64(*(*uint8)(unsafe.Add(a, uint32(eg+eh+ei&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pZ
	so = *(*float64)(unsafe.Add(a, uint32(eg+ei+bn&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = so
db:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bO
	p2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = p5
	Fn9870(m, b+3376, b+888, b+872, b+856)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto g
bc:
	if gw == 0 {
		goto g
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = pV
	jJ = Fn10003(m, b+920)
	a = m.M
	if jJ == 0 {
		goto g
	}
	goto B
c8:
	aC = base.I32_trunc_sat_f64_u(sn)
	goto c9
ah:
	p0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p1
	Fn9162(m, b+3376, b+904, 227976, 3333336)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto db
bd:
	aE = base.I32_trunc_sat_f64_u(sp)
	goto be
C:
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qb
	Fn9162(m, b+3376, b+840, 268664, 3333408)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto bg
bh:
	aG = base.I32_trunc_sat_f64_u(sr)
	goto bi
D:
	qi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qj
	Fn9162(m, b+3376, b+760, 269528, 3333480)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto bk
bl:
	if es == 0 {
		goto dc
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if ka != 0 {
		goto dd
	}
dc:
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = gD
e:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gF
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = qY
	if base.I32_wrap_i64(gF) != 0 {
		goto de
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3016)) = base.F64_convert_i32_u(er)
	gG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gG
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qZ
	Fn9424(m, b+3376, b+680, 0)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = q1
de:
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = q3
	goto bz
bm:
	aI = base.I32_trunc_sat_f64_u(su)
	goto bn
E:
	qs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = qt
	Fn9162(m, b+3376, b+664, 269176, 3333552)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto bp
br:
	aK = base.I32_trunc_sat_f64_u(sw)
	goto bs
F:
	qG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = qH
	Fn9162(m, b+3376, b+568, 245008, 3333696)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto bu
bv:
	aM = base.I32_trunc_sat_f64_u(sy)
	goto bw
G:
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qR
	Fn9162(m, b+3376, b+488, 245744, 3333768)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto by
dd:
	kb = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+kb)))
	if g == 0 {
		gE = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gE
		*(*int64)(unsafe.Add(a, uint32(b)+3376)) = gE
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3376)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		eF = b + 3376
		*(*int64)(unsafe.Add(a, uint32(eF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
bA:
	aO = base.I32_trunc_sat_f64_u(sA)
	goto bB
H:
	q8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q9
	Fn9162(m, b+3376, b+408, 291896, 3333840)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto I
	goto I
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var eV, a, eW, eX, d, u, D, eY, e, am, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, an, I, f, ao, fc, fd, fe, J, ff int32
	var fg, fh, fi, fj, fk, fl, fm, E, z, fn, ap, fo, fp, aq, K, fq int32
	var fr, fs, ft, fu, fv, L, fw, fx, fy, ar, N, g, as, fz, fA, fB int32
	var fC, O, fD, fE, fF, fG, F, fH, fI, fJ, A, h, fK, fL, fM, at int32
	var fN, fO, au, fP, fQ, fR, av, fS, fT, fU, aw, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, B, gI, ax, gJ, ay int32
	var P, gK, gL, gM, gN, gO, gP, az, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, aA, aB int32
	var Q, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, R, hn, ho, aC int32
	var k, aD, hp, hq, hr, hs, aE, i, aF, aG, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, aH, l, aI, hH, hI, hJ, hK, hL int32
	var aJ, j, aK, aL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig int32
	var c, aM, ih, ii, ij, ik, il, aN, im, in, io, ip, iq, ir, is, it int64
	var aO, aP, iu, iv, aQ, v, aR, aS, aT, w, aU, aV, aW, x, aX, aY int64
	var iw, ix, iy, iz, aZ, a0, iA, a1, iB, iC, a2, a3, a4, n, iD, iE int64
	var iF, iG, o, a5, a6, iH, iI, iJ, iK, iL, iM, iN, a7, a8, iO, iP int64
	var a9, ba, iQ, bb, iR, iS, S, bc, bd, iT, iU, be, bf, T, bg, iV int64
	var iW, iX, iY, iZ, G, p, bh, bi, bj, i0, i1, bk, bl, i2, i3, i4 int64
	var bm, U, i5, bn, i6, i7, bo, V, W, i8, i9, ja, jb, bp, X, jc int64
	var jd, je, jf, bq, q, jg, Y, br, jh, ji, Z, jj, jk, aa, r, bs int64
	var bt, jl, jm, y, jn, jo, jp, jq, jr, bu, bv, bw, js, jt, bx, ju int64
	var jv, by, bz, jw, jx, bA, jy, jz, bB, bC, jA, jB, bD, bE, jC, jD int64
	var bF, jE, jF, jG, jH, jI, jJ, jK, jL, bG, jM, jN, bH, bI, bJ, bK int64
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, bL, bM, bN, bO int64
	var j0, j1, bP, j2, j3, bQ, bR, bS, bT, j4, j5, j6, j7, j8, j9, ka int64
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, bU, bV, bW, bX, kk, kl, km int64
	var kn, bY, bZ, b0, b1, b2, b3, ko, kp, kq, kr, ks, kt, ku, kv, b4 int64
	var b5, b6, b7, kw, kx, ky, kz, b8, b9, ca, cb, kA, kB, kC, kD, kE int64
	var kF, kG, kH, cc, kI, kJ, cd, kK, kL, ce, cf, kM, kN, cg, ch, ci int64
	var cj, kO, kP, kQ, kR, ck, cl, cm, cn, kS, kT, co, cp, kU, kV, cq int64
	var kW, kX, cr, cs, ct, cu, cv, cw, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, k7, k8, k9, cx, la, lb, lc, ld, cy, le, lf, lg, ab, lh, li int64
	var lj, lk, ac, cz, cA, ll, lm, cB, cC, ad, cD, ln, lo, lp, lq, H int64
	var s, ae, cE, cF, lr, ls, lt, lu, cG, cH, lv, lw, lx, ly, cI, cJ int64
	var lz, cK, lA, lB, lC, lD, lE, af, lF, lG, cL, lH, lI, lJ, lK, lL int64
	var lM, cM, cN, lN, lO, cO, lP, lQ, cP, cQ, cR, cS, lR, lS, lT, lU int64
	var cT, cU, cV, cW, lV, lW, lX, lY, lZ, l3, l4, l5, cX, cY, cZ, c0 int64
	var l6, l7, l8, l9, ma, mb, mc, md, c1, c2, c3, c4, c5, me, mf, mg int64
	var mh, mi, c6, mj, mk, ml, mm, mn, mo, mp, c7, c8, c9, da, db, mq int64
	var t, dc, dd, mr, ms, mt, mu, de, df, mv, mw, mx, my, dg, dh, mz int64
	var di, mA, mB, mC, mD, mE, mF, mG, dj, dk, mH, mI, mJ, mK, mL, mM int64
	var dl, dm, mN, mO, mP, dn, do, dp, dq, dr, ds, mQ, mR, mS, dt, mT int64
	var mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, du, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, dv, dw int64
	var dx, dy, ag, nn, no, np, nq, nr, dz, dA, dB, dC, ah, ns, nt, nu int64
	var dD, dE, dF, dG, dH, nv, dI, dJ, dK, nw, nx, ny, nz, nA, nB, nC int64
	var nD, nE, dL, dM, dN, dO, nF, nG, nH, nI, nJ, dP, nK, nL, nM, nN int64
	var nO, nP, nQ, nR, nS, dQ, dR, nT, nU, nV, nW, nX, nY, dS, dT, dU int64
	var dV, nZ, n0, n1, n2, n3, n4, n5, n6, dW, dX, n7, n8, n9, oa, ob int64
	var oc, dY, dZ, d0, d1, od, oe, of, og, oh, oi, oj, ok, d2, d3, d4 int64
	var d5, d6, d7, ol, om, on, oo, d8, op, oq, or, os, d9, ea, ot, ou int64
	var eb, ov, ow, ec, ed, ee, ef, ox, oy, oz, oA, eg, eh, ei, ej, oB int64
	var oC, oD, oE, oF, oG, oH, oI, ek, el, em, en, oJ, oK, oL, oM, oN int64
	var oO, oP, oQ, oR int64
	var ai, oS, oT, eo, ep, oU, oV, eq, er, oW, oX, oY, oZ, o0, o1, aj float64
	var es, o2, et, o3, ak, al, o4, eu, ev, C, o5, o6, ew, ex, ey, ez float64
	var eA, eB, eC, eD, eE, eF, eG, eH, o7, eI, eJ, eK, o8, o9, eL, eM float64
	var pa, pb, pc, pd, pe, pf, pg, ph, eN, eO, eP, eQ, pi, pj, pk, pl float64
	var eR, eS, eT, eU, pm float64
	eV = m.G0
	a = eV - 7280
	m.G0 = a
	if 33030144 <= uint32(a+5216) {
		goto F
	}
	eW = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(eW-(a+5216)) < 131073 {
		goto F
	}
	Fn8678(m, a+5216)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
F:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	ai = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = 37
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	u = d + l1
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(u)+1120)))
	oS = *(*float64)(unsafe.Add(b, uint32(u)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = oS
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = aM
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ih
	D = a + 3848
	eY = m.G0
	e = eY - 48
	m.G0 = e
	am = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if am == 6 {
		goto ae
	}
	if am != 33 {
		goto af
	}
	ii = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = ij
	Fn8721(m, e+32, e+16)
	b = m.M
	ik = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = il
	Fn8779(m, a+4592, e)
	b = m.M
G:
	m.G0 = e + 48
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	if 1 < uint64(aN+-1) {
		goto ag
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		goto H
	}
I:
	Fn10017(m, 42, 243456)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = 2
	eZ = *(*int32)(unsafe.Add(b, _consts[1]))
	oT = *(*float64)(unsafe.Add(b, uint32(D)))
	e0 = *(*int32)(unsafe.Add(b, uint32(eZ+base.I32_trunc_sat_f64_u(oT))))
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(e0)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = base.F64_convert_i32_u(int32(uint32(e1)>>4) & 1)
	goto G
af:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = 0
	goto G
H:
	Fn9120(m, a+5152, 4)
	b = m.M
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = ip
	Fn10157(m, a+5136, a+3816, 376, 4723872)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = it
	Fn9306(m, a+7264, a+3800, a+3784)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = -2251799813685248
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = aP
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = aP
	Fn9895(m, a+5200, a+3768, a+3752, a+3736, 0, a+4584)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = aQ
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = v
	aR = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = v
	aS = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = v
	Fn8869(m, a+5120, a+3720, a+3704, a+3688)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = aT
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = w
	aU = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = w
	aV = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = w
	Fn8869(m, a+5104, a+3672, a+3656, a+3640)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = aW
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = x
	aX = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = x
	aY = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = x
	Fn9121(m, a+5088, a+3624, a+3608, a+3592)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ix
	Fn10157(m, a+5184, a+3576, 127048, 4723944)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = iz
	Fn10157(m, a+5168, a+3560, 622128, 4724016)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = a0
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = iA
	a1 = a0 & 4294967295
	if a1 == 72 {
		goto ah
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = iC
	Fn9115(m, a+7264, a+3544)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = a2
	Fn10116(m, a+3528)
	b = m.M
ah:
	oU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	an = base.I32_trunc_sat_f64_u(oU)
	I = d + an
	a4 = a1
	f = 0
ai:
	if base.I32_wrap_i64(a4) != 72 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(b, uint32(I)))
	if ao <= f {
		goto f
	}
	if uint32(ao) <= uint32(f) {
		goto g
	}
	fc = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(fc) <= uint32(f) {
		goto g
	}
	fd = *(*int32)(unsafe.Add(b, uint32(I)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+fd+f<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = n
h:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = ba
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = iQ
	if base.I32_wrap_i64(ba) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = base.F64_convert_i32_u(an)
	bb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = bb
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = iR
	Fn9424(m, a+5056, a+3416, f)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
al:
	E = f + 1
i:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = iS
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = S
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bc
	z = base.I32_wrap_i64(bc)
	if uint32(z+-80) < 12 {
		bh = S
		goto J
	}
	oX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	bd = 0
	if z == 72 {
		G = bd
		goto j
	}
	if z == 195 {
		G = bd
		goto j
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = iU
	Fn9115(m, a+7264, a+3400)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = be
	Fn10116(m, a+3384)
	b = m.M
	oY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	ap = base.I32_trunc_sat_f64_u(oY)
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	bg = T & 4294967295
	if bg != 0 {
		goto am
	}
	if ap == 0 {
		G = T
		goto j
	}
am:
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = iW
	Fn8912(m, a+7264, a+3352)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = iY
	Fn9207(m, a+7264, a+3336)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	oZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	L = base.B2i32(bg == 0) | base.B2i32(ap != 0)
	V = iZ
	aj = oZ
	W = T
K:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = V
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = aj
	if W != 0 {
		goto an
	}
	if L == 0 {
		goto ao
	}
an:
	Fn10117(m)
	b = m.M
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = i9
	Fn9116(m, a+7264, a+3256)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
ao:
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = jb
	Fn10157(m, a+7264, a+3240, 622176, 4724088)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bp
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = X
	es = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = es
	if base.I32_wrap_i64(X) == 72 {
		goto ap
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = jd
	Fn9115(m, a+5008, a+3224)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = jf
	Fn10116(m, a+3208)
	b = m.M
ap:
	ar = base.I32_trunc_sat_f64_u(es)
	N = d + ar
	g = 0
	bq = X
aq:
	if base.I32_wrap_i64(bq) != 72 {
		goto ar
	}
	as = *(*int32)(unsafe.Add(b, uint32(N)))
	if as <= g {
		goto k
	}
	if uint32(as) <= uint32(g) {
		goto c
	}
	fz = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(fz) <= uint32(g) {
		goto c
	}
	fA = *(*int32)(unsafe.Add(b, uint32(N)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fA+g<<3)))
	if q == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto as
	}
	Z = 1
	ak = base.F64_reinterpret_i64(q)
L:
	F = g + 1
	y = Z
	C = ak
l:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = y
	if y == 0 {
		goto M
	}
	if y != 7 {
		goto at
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto M
	}
at:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = jo
	Fn10157(m, a+7264, a+3128, 594632, 4724160)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = jp
	o5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = o5
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = jr
	Fn10157(m, a+4944, a+3112, 3152, 4724232)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bu
	Fn10157(m, a+4928, a+3096, 139696, 4724304)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	if A|128 != 195 {
		goto b
	}
	o6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	h = d + base.I32_trunc_sat_f64_u(o6)
	fK = *(*int32)(unsafe.Add(b, uint32(h)))
	switch fK + -10 {
	case 0:
		goto au
	default:
	case 2:
		goto av
	case 4:
		goto aw
	case 8:
		goto ax
	}
b:
	oN = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))))
	g = F
	bq = oN
	goto aq
ag:
	if aN == 0 {
		goto I
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = in
	e2 = Fn10003(m, a+3832)
	b = m.M
	if e2 == 0 {
		goto I
	}
	goto H
g:
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = a9
	goto h
f:
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if iJ != 0 {
		goto ay
	}
	oW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if base.I32_trunc_sat_f64_u(oW) == 0 {
		goto az
	}
ay:
	Fn10117(m)
	b = m.M
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = iL
	Fn9116(m, a+7264, a+3480)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
az:
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = iN
	Fn10157(m, a+7264, a+3464, 631168, 4728984)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = a7
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iP
	Fn9881(m, l0, a+3448, a+3432)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.G0 = a + 7280
	return
aj:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = iE
	Fn9207(m, a+7264, a+3512)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = iG
	oV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	J = d + base.I32_trunc_sat_f64_u(oV)
	ff = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(ff) < 3 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(fg) <= 2 {
		goto m
	}
	fh = *(*int32)(unsafe.Add(b, uint32(J)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+fh)+16))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = o
n:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	if 1 < uint64(a6+-1) {
		goto aB
	}
	eq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) != 1 {
		E = f
		goto i
	}
	goto f
ak:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
m:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = a5
	goto n
aA:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
aB:
	if a6 == 0 {
		E = f
		goto i
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iI
	fi = Fn10003(m, a+3496)
	b = m.M
	if fi == 0 {
		E = f
		goto i
	}
	goto f
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = U
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = i5
	if base.I32_wrap_i64(U) != 0 {
		bo = U
		goto aC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = base.F64_convert_i32_u(aq)
	bn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bn
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = i6
	Fn9424(m, a+5024, a+3368, 1)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	bo = i7
aC:
	o1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	L = 0
	V = bo
	aj = o1
	W = G
	goto K
o:
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = bm
	goto d
J:
	if z&-129 != 67 {
		goto aD
	}
	bi = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = bi
	bj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = bj
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = bj
	Fn9060(m, a+7264, a+3288, a+3272)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
aE:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	o0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	L = 0
	V = i4
	aj = o0
	W = bh
	goto K
j:
	if z != 72 {
		bh = G
		goto J
	}
	aq = base.I32_trunc_sat_f64_u(oX)
	K = d + aq
	fq = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(fq) < 2 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(fr) <= 1 {
		goto o
	}
	fs = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+fs)+8))
	if p == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = p
		goto d
	}
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
aD:
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = bk
	bl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bl
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bl
	Fn9878(m, a+7264, a+3320, a+3304)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto aE
k:
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if oO != 0 {
		goto aF
	}
	pm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if base.I32_trunc_sat_f64_u(pm) == 0 {
		goto aG
	}
aF:
	Fn10117(m)
	b = m.M
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = oQ
	Fn9116(m, a+7264, a+3160)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
aG:
	oR = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))))
	a4 = oR
	f = E
	goto ai
ar:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = jk
	Fn9207(m, a+7264, a+3192)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	al = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	o4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	O = d + base.I32_trunc_sat_f64_u(o4)
	fD = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(fD) < 3 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(fE) <= 2 {
		goto p
	}
	fF = *(*int32)(unsafe.Add(b, uint32(O)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+fF)+16))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = r
q:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	if 1 < uint64(bt+-1) {
		goto aI
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) != 1 {
		F = g
		y = aa
		C = al
		goto l
	}
	goto k
c:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(ar)
	br = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = br
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = jh
	Fn9424(m, a+7264, a+3144, g)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	o3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	Z = ji
	ak = o3
	goto L
as:
	if q&4398046511104 == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	o2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	Y = jg
	et = o2
aK:
	if base.I32_wrap_i64(Y) != 0 {
		Z = Y
		ak = et
		goto L
	}
	goto c
aJ:
	Y = int64(uint64(q)>>43) & 255
	et = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aK
p:
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = bs
	goto q
aH:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
aI:
	if bt == 0 {
		F = g
		y = aa
		C = al
		goto l
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = jm
	fG = Fn10003(m, a+3176)
	b = m.M
	if fG != 0 {
		goto k
	}
	F = g
	y = aa
	C = al
	goto l
N:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	if 1 < uint64(d8+-1) {
		goto aL
	}
	eR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto O
	}
	goto b
r:
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ok
	Fn10157(m, a+7264, a+2584, 111656, 4725456)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = d2
	Fn10157(m, a+7264, a+2568, 183536, 4725528)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = d4
	Fn10157(m, a+7264, a+2552, 111736, 4725600)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = d7
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = om
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = d6
	Fn8803(m, a+7264, a+2536, a+2520)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = oo
	goto N
s:
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = oc
	Fn10157(m, a+7264, a+2856, 183536, 4726176)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = dY
	Fn10157(m, a+7264, a+2840, 111736, 4726248)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = d1
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = oe
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = d0
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = og
	Fn8759(m, a+7264, a+2824, a+2808, a+2792)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = oi
	goto b
t:
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n4
	Fn10157(m, a+4864, a+312, 183536, 4724664)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n6
	Fn10157(m, a+7264, a+296, 111736, 4724736)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dX
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n8
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dW
	Fn8871(m, a+7264, a+280, a+264)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = oa
	goto b
u:
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = nY
	Fn10157(m, a+7264, a+56, 183536, 4725096)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dS
	Fn10157(m, a+7264, a+40, 111736, 4725168)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = dV
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dU
	Fn8871(m, a+7264, a+24, a+8)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = n2
	goto b
P:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	if 1 < uint64(cx+-1) {
		goto aM
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) == 1 {
		goto Q
	}
	goto b
v:
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = k7
	Fn8803(m, a+7264, a+1976, a+1960)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = k9
	goto P
M:
	Fn10017(m, 42, 96968)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = kL
	Fn10157(m, a+7264, a+2216, 139696, 4726320)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ce
	gr = Fn10129(m, a+2200, 98904, 14)
	b = m.M
	if gr == 0 {
		goto aN
	}
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = kN
	Fn10157(m, a+7264, a+2184, 129200, 4726392)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = cg
	Fn10157(m, a+7264, a+2168, 183536, 4726464)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ci
	Fn10157(m, a+7264, a+2152, 111736, 4726536)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = kP
aO:
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = co
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = kV
	Fn8778(m, a+4072, a+2088)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	if 1 < uint64(cq+-1) {
		goto aP
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+4072))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto S
	}
	goto v
aQ:
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = cc
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = kJ
	cd = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cc
	gp = Fn10130(m, a+2248, a+2232)
	b = m.M
	if gp == 0 {
		goto b
	}
	goto R
T:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = b5
	b6 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = b7
	Fn9303(m, a+7264, a+2984, a+2968, 1512546099)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = kz
	Fn10157(m, a+7264, a+2952, 183536, 4726032)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = b8
	Fn10157(m, a+7264, a+2936, 111736, 4726104)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = cb
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = kD
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = ca
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = kF
	Fn9876(m, a+7264, a+2920, a+2904, a+2888, a+2872)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = kH
	goto b
aR:
	if bB == 0 {
		goto s
	}
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = kv
	gj = Fn10003(m, a+3000)
	b = m.M
	if gj == 0 {
		goto s
	}
	goto T
U:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = bV
	bW = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = bW
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bX
	Fn9303(m, a+7264, a+2712, a+2696, -1535856657)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = kn
	Fn10157(m, a+7264, a+2680, 111656, 4725240)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bY
	Fn10157(m, a+7264, a+2664, 183536, 4725312)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = b0
	Fn10157(m, a+7264, a+2648, 111736, 4725384)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = b3
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = kr
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = b2
	Fn9870(m, a+7264, a+2632, a+2616, a+2600)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = kt
	goto N
aS:
	if by == 0 {
		goto r
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = kj
	gd = Fn10003(m, a+2728)
	b = m.M
	if gd == 0 {
		goto r
	}
	goto U
aT:
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = bE
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = jD
	bF = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bE
	fW = Fn10130(m, a+536, a+520)
	b = m.M
	if fW == 0 {
		goto b
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jF
	Fn10157(m, a+4912, a+504, 430200, 4724376)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jH
	Fn10157(m, a+4896, a+488, 368, 4724448)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jJ
	fZ = Fn10129(m, a+472, 630424, 7)
	b = m.M
	if fZ == 0 {
		goto aU
	}
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = jL
	Fn8778(m, a+4232, a+456)
	b = m.M
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	if 1 < uint64(bG+-1) {
		goto aV
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto V
	}
	goto t
aw:
	if A != 195 {
		goto aW
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	aw = fT
aX:
	if aw != 67 {
		goto b
	}
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = bC
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = jB
	bD = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bC
	fV = Fn10130(m, a+3080, a+3064)
	b = m.M
	if fV != 0 {
		goto R
	}
	goto b
ax:
	if A != 195 {
		goto aY
	}
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	av = fQ
aZ:
	if av != 70 {
		goto b
	}
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = bz
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jx
	bA = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bz
	fS = Fn10130(m, a+3048, a+3032)
	b = m.M
	if fS == 0 {
		goto b
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = jz
	Fn8778(m, a+4104, a+3016)
	b = m.M
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	if 1 < uint64(bB+-1) {
		goto aR
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto T
	}
	goto s
av:
	if A != 195 {
		goto a0
	}
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	au = fN
a1:
	if au != 80 {
		goto b
	}
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = bw
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = jt
	bx = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bw
	fP = Fn10130(m, a+2776, a+2760)
	b = m.M
	if fP == 0 {
		goto b
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jv
	Fn8778(m, a+4168, a+2744)
	b = m.M
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if 1 < uint64(by+-1) {
		goto aS
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto U
	}
	goto r
au:
	if A != 195 {
		goto a2
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	at = fL
a3:
	switch at&65535 + -76 {
	case 0:
		goto aT
	case 1:
		goto aQ
	default:
		goto b
	}
a2:
	fM = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	at = fM
	goto a3
a0:
	fO = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	au = fO
	goto a1
aY:
	fR = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	av = fR
	goto aZ
aW:
	fU = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	aw = fU
	goto aX
aU:
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = jZ
	Fn10157(m, a+7264, a+248, 430200, 4724808)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bL
	Fn10157(m, a+7264, a+232, 368, 4724880)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bN
	f7 = Fn10129(m, a+216, 630440, 5)
	b = m.M
	if f7 == 0 {
		goto b
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j1
	Fn8778(m, a+4200, a+200)
	b = m.M
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	if 1 < uint64(bP+-1) {
		goto a4
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto W
	}
	goto u
V:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bI
	bJ = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bK
	Fn9303(m, a+4848, a+424, a+408, -130334799)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jP
	Fn10157(m, a+4832, a+392, 183536, 4724520)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = jR
	Fn10157(m, a+4816, a+376, 111736, 4724592)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = jX
	Fn9870(m, a+4880, a+360, a+344, a+328)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto b
aV:
	if bG == 0 {
		goto t
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = jN
	f0 = Fn10003(m, a+440)
	b = m.M
	if f0 == 0 {
		goto t
	}
	goto V
W:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bR
	bS = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = bS
	bT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bT
	Fn9303(m, a+7264, a+168, a+152, -130334799)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j7
	Fn10157(m, a+4800, a+136, 183536, 4724952)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j9
	Fn10157(m, a+4784, a+120, 111736, 4725024)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = kf
	Fn9870(m, a+7264, a+104, a+88, a+72)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = kh
	goto b
a4:
	if bP == 0 {
		goto u
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j3
	f8 = Fn10003(m, a+184)
	b = m.M
	if f8 == 0 {
		goto u
	}
	goto W
aN:
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = kR
	Fn10157(m, a+7264, a+2136, 111688, 4726608)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ck
	Fn10157(m, a+7264, a+2120, 183536, 4726680)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cm
	Fn10157(m, a+7264, a+2104, 111736, 4726752)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = kT
	goto aO
S:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = cs
	ct = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = ct
	cu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cu
	Fn9303(m, a+7264, a+2056, a+2040, -1535856657)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = cv
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = k1
	Fn9870(m, a+7264, a+2024, a+2008, a+1992)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = k3
	goto P
aP:
	if cq == 0 {
		goto v
	}
	kW = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = kX
	gy = Fn10003(m, a+2072)
	b = m.M
	if gy == 0 {
		goto v
	}
	goto S
Q:
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ld
	Fn10157(m, a+7264, a+1928, 459608, 4726824)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = cy
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = le
	if base.I32_wrap_i64(cy) != 72 {
		goto a5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = 1
	o7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	gF = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(o7))))
	eI = base.F64_convert_i32_u(gF)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = eI
	eK = eI
a6:
	if base.F64_ne(eK, float64(0)) != 0 {
		goto w
	}
	goto b
aM:
	if cx == 0 {
		goto b
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = lb
	gD = Fn10003(m, a+1944)
	b = m.M
	if gD == 0 {
		goto b
	}
	goto Q
w:
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = lj
	Fn10157(m, a+7264, a+1896, 459608, 4726896)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = lk
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = ac
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = cz
	B = base.I32_wrap_i64(cz)
	if uint32(B+-80) < 12 {
		ae = ac
		goto X
	}
	o8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	cA = 0
	if B == 72 {
		H = cA
		goto x
	}
	if B == 195 {
		H = cA
		goto x
	}
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = lm
	Fn9115(m, a+7264, a+1880)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cB
	Fn10116(m, a+1864)
	b = m.M
	o9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	ax = base.I32_trunc_sat_f64_u(o9)
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	cD = ad & 4294967295
	if cD != 0 {
		goto a7
	}
	if ax == 0 {
		H = ad
		goto x
	}
a7:
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = lo
	Fn9207(m, a+7264, a+1832)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = lq
	az = base.B2i32(cD == 0) | base.B2i32(ax != 0)
	cL = ad
a8:
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lI
	if cL != 0 {
		goto a9
	}
	if az == 0 {
		goto ba
	}
a9:
	Fn10117(m)
	b = m.M
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = lK
	Fn9116(m, a+7264, a+1752)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
ba:
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = lM
	Fn10157(m, a+7264, a+1736, 139696, 4726968)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cM
	gS = Fn10129(m, a+1720, 102208, 10)
	b = m.M
	if gS == 0 {
		goto b
	}
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = lO
	Fn8778(m, a+3992, a+1704)
	b = m.M
	cO = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	if 1 < uint64(cO+-1) {
		goto bb
	}
	eL = *(*float64)(unsafe.Add(b, uint32(a)+3992))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) == 1 {
		goto Y
	}
Z:
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = l5
	Fn10157(m, a+7264, a+1560, 183536, 4727184)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cX
	Fn10157(m, a+7264, a+1544, 111736, 4727256)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c0
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = l7
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cZ
	Fn8757(m, a+7264, a+1528, a+1512)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = l9
bc:
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mb
	g1 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	if g1 != 0 {
		goto bd
	}
	pa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	if base.I32_trunc_sat_f64_u(pa) == 0 {
		goto b
	}
bd:
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = md
	Fn10157(m, a+7264, a+1496, 597000, 4727328)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c1
	Fn10157(m, a+7264, a+1480, 596928, 4727400)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c3
	Fn10157(m, a+7264, a+1464, 135176, 4727472)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c5
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = me
	if base.I32_wrap_i64(c5) != 72 {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = 1
	pb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	g5 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(pb))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = base.F64_convert_i32_u(g5)
bf:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = 0
	c6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = c6
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	if mj != c6 {
		goto bg
	}
	pc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	if base.F64_gt(pc, float64(0)) != 0 {
		goto aa
	}
ab:
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = nm
	Fn10157(m, a+7264, a+936, 597000, 4728264)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dv
	Fn10157(m, a+7264, a+920, 596928, 4728336)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dx
	Fn10157(m, a+7264, a+904, 135208, 4728408)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ag
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = nn
	if 1 < uint64(ag+-1) {
		goto bh
	}
	eN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	eO = float64(0)
	if base.F64_gt(eN, eO)|base.F64_lt(eN, eO) != 1 {
		goto y
	}
z:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dD
	Fn10157(m, a+7264, a+808, 593312, 4728696)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = dG
	dH = int64(*(*uint8)(unsafe.Add(b, uint32(u)+1104)))
	pi = *(*float64)(unsafe.Add(b, uint32(u)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = pi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dH
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = nv
	Fn10157(m, a+7264, a+792, 465008, 4728768)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = dI
	aH = 4
	Fn9120(m, a+4704, aH)
	b = m.M
	pj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	l = d + base.I32_trunc_sat_f64_u(pj)
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = 130270147
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = 4693666430028087296
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4693662787895820288
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = 4693666979783901184
	*(*int64)(unsafe.Add(b, uint32(l)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[169])))
	if aI != 0 {
		goto bi
	}
	hH = Fn10115(m, 631024)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3880)) = base.F64_convert_i32_u(hH)
	dK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dK
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ny
	Fn9394(m, a+7264, a+776, 2382936, a+760)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
bj:
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = nE
	Fn9870(m, a+7264, a+744, a+728, a+712)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dL
	Fn10157(m, a+7264, a+696, 593496, 4728840)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dN
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = nG
	Fn10157(m, a+4640, a+680, 128032, 4728912)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	pk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	aJ = 3
	Fn9120(m, a+7264, aJ)
	b = m.M
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = nJ
	pl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	j = d + base.I32_trunc_sat_f64_u(pl)
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(nH)
	aK = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(aK)
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(aK)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = pk
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 4693668079295528960
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aJ)
	aL = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[170])))
	if aL != 0 {
		goto bk
	}
	hM = Fn10115(m, 631128)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3864)) = base.F64_convert_i32_u(hM)
	dP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dP
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = nM
	Fn9394(m, a+7264, a+664, 2383008, a+648)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
bl:
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = nS
	Fn9870(m, a+7264, a+632, a+616, a+600)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = dR
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = nW
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dQ
	Fn9870(m, a+7264, a+584, a+568, a+552)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto b
bm:
	if base.I32_wrap_i64(ab) != 1 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(eJ) == 0 {
		goto b
	}
	goto w
a5:
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = lg
	Fn9872(m, a+7264, a+1912)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = ab
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = lh
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	if ab != 1 {
		goto bm
	}
	eK = eJ
	goto a6
A:
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = lG
	az = 0
	cL = af
	goto a8
e:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = cJ
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = lz
	if base.I32_wrap_i64(cJ) != 0 {
		goto bn
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4040)) = base.F64_convert_i32_u(ay)
	cK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = cK
	lA = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = lA
	Fn9424(m, a+7264, a+1848, 0)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = lC
bn:
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = lE
	af = H
	goto A
B:
	cI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = cI
	goto e
X:
	if B&-129 != 67 {
		goto bo
	}
	cE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cE
	cF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cF
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ls
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cF
	Fn9060(m, a+7264, a+1784, a+1768)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = lu
	af = ae
	goto A
x:
	if B != 72 {
		ae = H
		goto X
	}
	ay = base.I32_trunc_sat_f64_u(o8)
	P = d + ay
	gK = *(*int32)(unsafe.Add(b, uint32(P)))
	if gK == 0 {
		goto B
	}
	gL = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if gL == 0 {
		goto B
	}
	gM = *(*int32)(unsafe.Add(b, uint32(P)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+gM)))
	if s == 0 {
		goto B
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = s
		goto e
	}
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
bo:
	cG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cG
	cH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = cH
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = lw
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cH
	Fn9878(m, a+7264, a+1816, a+1800)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = ly
	af = ae
	goto A
Y:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = cQ
	cR = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = cR
	cS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cS
	Fn9303(m, a+7264, a+1672, a+1656, -1892672149)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = lU
	Fn10157(m, a+7264, a+1640, 183536, 4727040)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cT
	Fn10157(m, a+7264, a+1624, 111736, 4727112)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = cW
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = lY
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cV
	Fn9870(m, a+7264, a+1608, a+1592, a+1576)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = lZ
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = l3
	goto bc
bb:
	if cO == 0 {
		goto Z
	}
	lP = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = lQ
	gT = Fn10003(m, a+1688)
	b = m.M
	if gT == 0 {
		goto Z
	}
	goto Y
be:
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = mg
	Fn9872(m, a+7264, a+1448)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = mi
	goto bf
aa:
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = mp
	Fn10157(m, a+7264, a+1400, 597000, 4727544)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c7
	Fn10157(m, a+7264, a+1384, 596928, 4727616)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c9
	Fn10157(m, a+7264, a+1368, 135176, 4727688)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = db
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = mq
	aA = base.I32_wrap_i64(db)
	if aA != 72 {
		goto bp
	}
	pd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	aB = base.I32_trunc_sat_f64_u(pd)
	Q = d + aB
	hc = *(*int32)(unsafe.Add(b, uint32(Q)))
	if hc == 0 {
		goto C
	}
	hd = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if hd == 0 {
		goto C
	}
	he = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+he)))
	if t == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(t) {
		goto bq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = t
D:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = dh
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = mz
	if base.I32_wrap_i64(dh) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3960)) = base.F64_convert_i32_u(aB)
	di = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = di
	mA = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = mA
	Fn9424(m, a+7264, a+1288, 0)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = mC
br:
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mE
ac:
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = mG
	Fn10157(m, a+7264, a+1272, 139696, 4727760)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dj
	hj = Fn10129(m, a+1256, 102208, 10)
	b = m.M
	if hj == 0 {
		goto bs
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = mI
	Fn10157(m, a+7264, a+1240, 128032, 4727832)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = mK
	R = a + 4816
bt:
	mP = *(*int64)(unsafe.Add(b, uint32(R)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = mP
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(R)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = do
	pe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	Fn10157(m, a+7264, a+1192, 593312, 4728048)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = dr
	ds = int64(*(*uint8)(unsafe.Add(b, uint32(u)+1104)))
	pf = *(*float64)(unsafe.Add(b, uint32(u)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = pf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ds
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = mQ
	Fn10157(m, a+4720, a+1176, 465008, 4728120)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = mS
	aC = 4
	Fn9120(m, a+4688, aC)
	b = m.M
	pg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	k = d + base.I32_trunc_sat_f64_u(pg)
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 130270147
	*(*int64)(unsafe.Add(b, uint32(k)+32)) = 4693662925334773760
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4693662787895820288
	*(*int64)(unsafe.Add(b, uint32(k)+40)) = 4693663406371110912
	*(*int64)(unsafe.Add(b, uint32(k)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[171])))
	if aD != 0 {
		goto bu
	}
	hp = Fn10115(m, 630744)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3912)) = base.F64_convert_i32_u(hp)
	dt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dt
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = mV
	Fn9394(m, a+7264, a+1160, 2382792, a+1144)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
bv:
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = m1
	Fn9870(m, a+4672, a+1128, a+1112, a+1096)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = m3
	Fn10157(m, a+4656, a+1080, 593496, 4728192)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = m5
	aE = 3
	Fn9120(m, a+4624, aE)
	b = m.M
	ph = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	i = d + base.I32_trunc_sat_f64_u(ph)
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(dp)
	aF = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(aF)
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(aF)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = pe
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = 4693665674113843200
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(aE)
	aG = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[172])))
	if aG != 0 {
		goto bw
	}
	ht = Fn10115(m, 630840)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3896)) = base.F64_convert_i32_u(ht)
	du = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = du
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = m8
	Fn9394(m, a+7264, a+1064, 2382864, a+1048)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
bx:
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ne
	Fn9870(m, a+4608, a+1032, a+1016, a+1000)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ni
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = nk
	Fn9870(m, a+7264, a+984, a+968, a+952)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto ab
bg:
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = mn
	g7 = Fn10149(m, a+1432, a+1416)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 != 1 {
		goto ab
	}
	goto aa
C:
	dg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = dg
	goto D
bp:
	if aA&-129 != 67 {
		goto by
	}
	dc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dc
	dd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dd
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ms
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dd
	Fn9060(m, a+7264, a+1320, a+1304)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mu
	goto ac
bq:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto D
by:
	de = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = de
	df = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = df
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = mw
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = df
	Fn9878(m, a+7264, a+1352, a+1336)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = my
	goto ac
bs:
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = mM
	Fn10157(m, a+7264, a+1224, 594416, 4727904)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dl
	Fn10157(m, a+7264, a+1208, 128032, 4727976)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mO
	R = a + 4800
	goto bt
bu:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(aD)
	goto bv
bw:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(aG)
	goto bx
y:
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = nr
	Fn10157(m, a+7264, a+872, 597000, 4728480)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dz
	Fn10157(m, a+7264, a+856, 596928, 4728552)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dB
	Fn10157(m, a+7264, a+840, 135192, 4728624)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = ah
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = ns
	if 1 < uint64(ah+-1) {
		goto bz
	}
	eP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	eQ = float64(0)
	if base.F64_gt(eP, eQ)|base.F64_lt(eP, eQ) == 1 {
		goto z
	}
	goto b
bh:
	if ag == 0 {
		goto y
	}
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = np
	hA = Fn10003(m, a+888)
	b = m.M
	if hA != 0 {
		goto z
	}
	goto y
bz:
	if ah == 0 {
		goto b
	}
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = nu
	hE = Fn10003(m, a+824)
	b = m.M
	if hE == 0 {
		goto b
	}
	goto z
bi:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(aI)
	goto bj
bk:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(aL)
	goto bl
O:
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = os
	Fn10157(m, a+7264, a+2488, 111688, 4725672)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = d9
	h5 = Fn10129(m, a+2472, 630424, 7)
	b = m.M
	if h5 == 0 {
		goto b
	}
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ou
	Fn8778(m, a+4136, a+2456)
	b = m.M
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	if 1 < uint64(eb+-1) {
		goto bA
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) == 1 {
		goto E
	}
ad:
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = oI
	Fn10157(m, a+7264, a+2312, 183536, 4725888)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ek
	Fn10157(m, a+7264, a+2296, 111736, 4725960)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = en
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = oK
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = em
	Fn8871(m, a+7264, a+2280, a+2264)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = oM
	goto b
aL:
	if d8 == 0 {
		goto b
	}
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = oq
	h3 = Fn10003(m, a+2504)
	b = m.M
	if h3 == 0 {
		goto b
	}
	goto O
E:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = ed
	ee = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = ee
	ef = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ef
	Fn9303(m, a+7264, a+2424, a+2408, -130334799)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = oA
	Fn10157(m, a+7264, a+2392, 183536, 4725744)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eg
	Fn10157(m, a+7264, a+2376, 111736, 4725816)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ej
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = oE
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ei
	Fn9870(m, a+7264, a+2360, a+2344, a+2328)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = oG
	goto b
bA:
	if eb == 0 {
		goto ad
	}
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ow
	h6 = Fn10003(m, a+2440)
	b = m.M
	if h6 == 0 {
		goto ad
	}
	goto E
	goto E
}
func Fn3222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dM, b, dN, dO, aG, c, h, dP, i, T, dQ, aH, aI, aJ, dR, dS int32
	var aK, U, dT, dU, V, dV, aL, j, dW, k, W, dX, aM, aN, aO, dY int32
	var dZ, d0, d1, aP, l, d2, n, X, d3, aQ, aR, aS, d4, d5, aT, o int32
	var d6, p, Y, d7, aU, aV, aW, d8, d9, q, e, ea, eb, ec, ed, aX int32
	var r, ee, s, Z, ef, aY, aZ, a0, eg, eh, ei, ej, a1, t, ek, u int32
	var aa, el, a2, a3, a4, em, en, eo, ep, eq, er, es, et, ab, eu, ev int32
	var ac, ew, ex, ey, ez, a5, v, eA, w, ad, eB, a6, a7, a8, eC, eD int32
	var eE, a9, ba, bb, eF, eG, bc, x, eH, y, ae, eI, bd, be, bf, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, bg, z, eR, A, af, eS, bh, bi, bj int32
	var eT, eU, eV, bk, B, eW, C, ag, eX, bl, bm, bn, eY, eZ, e0, bo int32
	var D, e1, E, ah, e2, bp, bq, br, e3, e4, e5, bs, F, e6, G, ai int32
	var e7, bt, bu, bv, e8, e9, fa, H, fb, bw, fc, fd, fe, ff, bx, I int32
	var fg, J, aj, fh, by, bz, bA, fi, fj, fk, bB, K, fl, L, ak, fm int32
	var bC, bD, bE, fn, fo, fp, bF, N, fq, O, al, fr, bG, bH, bI, fs int32
	var ft, fu, bJ, P, fv, Q, am, fw, bK, bL, bM, fx, fy, fz int32
	var d, fA, fB, fC, fD, bN, bO, fE, fF, fG, fH, fI, bP, bQ, an, fJ int64
	var fK, fL, bR, fM, fN, ao, fO, fP, fQ, fR, fS, fT, fU, bS, bT, fV int64
	var fW, fX, fY, bU, fZ, f0, bV, f1, f2, f3, f4, f5, f6, ap, aq, bW int64
	var bX, f7, f8, f9, ga, gb, gc, gd, ge, ar, as, bY, bZ, gf, gg, b0 int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, b1, b2, gs, gt, b3, gu int64
	var gv, b4, gw, gx, gy, gz, gA, b5, b6, b7, gB, gC, gD, gE, b8, b9 int64
	var ca, cb, cc, gF, gG, gH, gI, at, gJ, cd, gK, gL, gM, gN, gO, gP int64
	var au, gQ, gR, ce, cf, gS, gT, gU, gV, gW, gX, cg, ch, gY, gZ, ci int64
	var cj, g0, g1, g2, g3, g4, g5, ck, cl, g6, g7, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, av int64
	var hi, cw, cx, hj, hk, hl, hm, hn, ho, cy, R, cz, cA, cB, cC, cD int64
	var hp, hq, hr, hs, ht, hu, hv, hw, cE, cF, aw, hx, hy, hz, cG, hA int64
	var hB, hC, hD, cH, hE, hF, hG, hH, hI, cI, cJ, cK, hJ, hK, hL, hM int64
	var cL, hN, hO, hP, hQ, hR, cM, cN, cO, hS, hT, hU, hV, hW, hX, cP int64
	var cQ, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, cR, cS, h8, h9, cT int64
	var ia, ib, ic, id, ie, ig, cU, cV, ax, ih, ii, ij, ik, il, im, in int64
	var ay, io, cW, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	var iC, cX, cY, S, cZ, iD, iE, az, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var c0, c1, c2, iN, iO, iP, iQ, iR, iS, iT, iU, c3, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, c4, c5, c6, c7, ja int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, aA, aB, jk, jl, jm, jn, jo int64
	var jp, c8, jq, jr, js, jt, ju, jv, c9, da, jw, jx, db, jy, jz, dc int64
	var jA, jB, jC, jD, jE, jF, aC, aD, dd, de, jG, jH, df int64
	var jI, jJ, jK, dg, dh, di, dj, dk, dl, dm, jL, jM, dn, do, dp, jN float64
	var jO, jP, jQ, g, jR, jS, jT, jU, dq, dr, jV, jW, ds, dt, jX, jY float64
	var jZ, j0, f, du, aE, dv, dw, aF, dx, j1, j2, dy, dz, dA, dB, j3 float64
	var j4, j5, j6, dC, dD, j7, j8, dE, dF, j9, ka, kb, kc, kd, dG, ke float64
	var kf, kg, kh, ki, dH, dI, kj, kk, dJ, dK, dL, kl, km float64
	_, _ = ea, eb
	dM = m.G0
	b = dM - 4640
	m.G0 = b
	if 33030144 <= uint32(b+2592) {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dN-(b+2592)) < 131073 {
		goto u
	}
	Fn8678(m, b+2592)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
u:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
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
	aG = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jI = *(*float64)(unsafe.Add(a, uint32(l1)))
	fA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fA == 7 {
		goto aa
	}
	h = aG
ab:
	if h == 0 {
		i = aG
		goto ac
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = dP
ac:
	if i == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[177])))
	if int32(uint32(T)>>16) != i {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aH = c + dQ
	aI = T & 65535
	aJ = aI << 3
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fB
	jJ = *(*float64)(unsafe.Add(a, uint32(aH+aJ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jJ
ad:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bN
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fF
	Fn10157(m, b+2560, b+1760, 97528, 4023456)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fH
	aK = Fn10129(m, b+1744, 134200, 12)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(aK)
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fI
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bP
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.F64_eq(jK, float64(0)) != 0 {
		goto ae
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ != 1 {
		goto af
	}
	U = base.F64_eq(dg, float64(1))
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(U ^ 1)
ae:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = an
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fJ
	if 1 < uint64(an+-1) {
		goto ag
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto x
	}
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ao
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fO
	if 1 < uint64(ao+-1) {
		goto ah
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto y
	}
b:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ga
	aT = 0
	jP = *(*float64)(unsafe.Add(a, uint32(l1)))
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gb == 7 {
		goto ai
	}
	o = aT
aj:
	if o == 0 {
		p = aT
		goto ak
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = d6
ak:
	if p == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[178])))
	if int32(uint32(Y)>>16) != p {
		goto z
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aU = c + d7
	aV = Y & 65535
	aW = aV << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gc
	jQ = *(*float64)(unsafe.Add(a, uint32(aU+aW+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jQ
al:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ar
	bY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bY
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = as
	gf = *(*int64)(unsafe.Add(a, uint32(l1)))
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gf
	Fn9870(m, b+2304, b+1520, b+1504, b+1488)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if b0 != 1 {
		goto am
	}
	if base.F64_eq(g, float64(47)) != 0 {
		goto A
	}
	if base.F64_eq(g, float64(91)) != 0 {
		goto c
	}
	if base.F64_eq(g, float64(123)) != 0 {
		goto c
	}
	if base.F64_ne(g, float64(40)) != 0 {
		goto g
	}
c:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b3
	if aK == 0 {
		goto an
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gv
	Fn10157(m, b+2304, b+1376, 3152, 4023960)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b4
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gw
	if b4&4294967167 != 67 {
		goto ao
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gy
ap:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4691504240412065792
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4688299576333959168
	Fn10143(m, b+2464, 3, b+2208)
	a = m.M
	a1 = 0
	jT = *(*float64)(unsafe.Add(a, uint32(l1)))
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gB == 7 {
		goto aq
	}
	t = a1
ar:
	if t == 0 {
		u = a1
		goto as
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ek
as:
	if u == 0 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[179])))
	if int32(uint32(aa)>>16) != u {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a2 = c + el
	a3 = aa & 65535
	a4 = a3 << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gC
	jU = *(*float64)(unsafe.Add(a, uint32(a2+a4+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jU
at:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b8
	Fn10157(m, b+2304, b+1328, 444304, 4024104)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ca
	Fn10157(m, b+2496, b+1312, 451736, 4024176)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(cc+-1) {
		goto au
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto C
	}
d:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c3
	iV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iV
	if base.I32_wrap_i64(c3) != 9 {
		goto av
	}
	iW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iX
	Fn8799(m, b+2304, b+304)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iZ
aw:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i9
	Fn10157(m, b+2304, b+288, 128032, 4025328)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c5
	c6 = 4683533605744410624
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c6
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c7
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c5
	Fn9876(m, b+2304, b+272, b+256, b+240, b+224)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jf
	bB = 0
	kg = *(*float64)(unsafe.Add(a, uint32(l1)))
	jg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jg == 7 {
		goto ax
	}
	K = bB
ay:
	if K == 0 {
		L = bB
		goto az
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fl
az:
	if L == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[180])))
	if int32(uint32(ak)>>16) != L {
		goto D
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bC = c + fm
	bD = ak & 65535
	bE = bD << 3
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jh
	kh = *(*float64)(unsafe.Add(a, uint32(bC+bE+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kh
aA:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jp
	Fn9876(m, b+2304, b+192, b+176, b+160, b+144)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_ne(ki, float64(0)) != 0 {
		goto h
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(c8+-1) {
		goto aB
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) != 1 {
		goto i
	}
h:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(db+-1) {
		goto aC
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto E
	}
e:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	m.G0 = b + 4640
	return
a:
	return
aa:
	h = base.I32_trunc_sat_f64_u(jI)
	goto ab
v:
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fD
	Fn9162(m, b+2304, b+1776, 444976, 4023384)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto ad
af:
	if base.I32_wrap_i64(bQ) != 1 {
		U = 0
		goto w
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(dg) == 1)
	goto w
x:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(bR+-1) {
		goto aD
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dk = float64(0)
	V = base.F64_gt(dj, dk) | base.F64_lt(dj, dk) ^ 1
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(V)
	goto f
ag:
	if an == 0 {
		goto f
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fL
	dT = Fn10003(m, b+1728)
	a = m.M
	if dT == 0 {
		goto f
	}
	goto x
aD:
	if base.B2i32(bR == 0) != 0 {
		V = 1
		goto F
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fN
	dU = Fn10003(m, b+1712)
	a = m.M
	V = base.B2i32(dU == 0)
	goto F
y:
	aL = 0
	jL = *(*float64)(unsafe.Add(a, uint32(l1)))
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fR == 7 {
		goto aE
	}
	j = aL
aF:
	if j == 0 {
		k = aL
		goto aG
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = dW
aG:
	if k == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[181])))
	if int32(uint32(W)>>16) != k {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aM = c + dX
	aN = W & 65535
	aO = aN << 3
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fS
	jM = *(*float64)(unsafe.Add(a, uint32(aM+aO+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jM
aH:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bS
	Fn10157(m, b+2512, b+1664, 442064, 4023600)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fY
	Fn9881(m, b+2288, b+1648, b+1632)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(bU+-1) {
		goto aI
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto H
	}
	goto b
ah:
	if ao == 0 {
		goto b
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fQ
	dV = Fn10003(m, b+1696)
	a = m.M
	if dV == 0 {
		goto b
	}
	goto y
aE:
	j = base.I32_trunc_sat_f64_u(jL)
	goto aF
G:
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fU
	Fn9162(m, b+2304, b+1680, 441472, 4023528)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aH
H:
	dp = *(*float64)(unsafe.Add(a, uint32(l3)))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bV != 1 {
		goto aJ
	}
	if base.F64_ne(dp, float64(2)) != 0 {
		goto j
	}
	goto b
aI:
	if bU == 0 {
		goto b
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f0
	d1 = Fn10003(m, b+1616)
	a = m.M
	if d1 == 0 {
		goto b
	}
	goto H
j:
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = f2
	aP = 0
	jN = *(*float64)(unsafe.Add(a, uint32(l1)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f3 == 7 {
		goto aK
	}
	l = aP
aL:
	if l == 0 {
		n = aP
		goto aM
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = d2
aM:
	if n == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[182])))
	if int32(uint32(X)>>16) != n {
		goto I
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aQ = c + d3
	aR = X & 65535
	aS = aR << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f4
	jO = *(*float64)(unsafe.Add(a, uint32(aQ+aS+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jO
aN:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ap
	bW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bW
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aq
	f7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bW
	Fn9870(m, b+2304, b+1584, b+1568, b+1552)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
aJ:
	if base.I32_wrap_i64(bV) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(dp) == 2 {
		goto b
	}
	goto j
aK:
	l = base.I32_trunc_sat_f64_u(jN)
	goto aL
I:
	f5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f6
	Fn9162(m, b+2304, b+1600, 444216, 4023672)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aN
ai:
	o = base.I32_trunc_sat_f64_u(jP)
	goto aj
z:
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ge
	Fn9162(m, b+2304, b+1536, 442024, 4023744)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto al
A:
	aX = 0
	jR = *(*float64)(unsafe.Add(a, uint32(l1)))
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gn == 7 {
		goto aO
	}
	r = aX
aP:
	if r == 0 {
		s = aX
		goto aQ
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ee
aQ:
	if s == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[183])))
	if int32(uint32(Z)>>16) != s {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aY = c + ef
	aZ = Z & 65535
	a0 = aZ << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gp
	jS = *(*float64)(unsafe.Add(a, uint32(aY+a0+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jS
aR:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b1
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gt
	Fn9881(m, b+2304, b+1408, b+1392)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto c
g:
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gi
	Fn10155(m, b+2480, b+1472, 444040, 4023888, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gm
	Fn9881(m, b+2304, b+1456, b+1440)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto c
am:
	q = base.I32_trunc_sat_f64_u(g)
	e = base.I32_wrap_i64(b0)
	ea = base.B2i32(e != 1)
	if e != 1 {
		goto aS
	}
	if q == 47 {
		goto A
	}
aS:
	if e != 1 {
		goto aT
	}
	if q == 91 {
		goto c
	}
aT:
	eb = base.B2i32(e != 1)
	if e != 1 {
		goto aU
	}
	if q == 123 {
		goto c
	}
aU:
	if e != 1 {
		goto g
	}
	if q == 40 {
		goto c
	}
	goto g
aO:
	r = base.I32_trunc_sat_f64_u(jR)
	goto aP
J:
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gr
	Fn9162(m, b+2304, b+1424, 451128, 4023816)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto aR
K:
	Fn10017(m, 42, 97192)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h3
	bk = 0
	j5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	h4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h4 == 7 {
		goto aV
	}
	B = bk
aW:
	if B == 0 {
		C = bk
		goto aX
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eW
aX:
	if C == 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[184])))
	if int32(uint32(ag)>>16) != C {
		goto M
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bl = c + eX
	bm = ag & 65535
	bn = bm << 3
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h5
	j6 = *(*float64)(unsafe.Add(a, uint32(bl+bn+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j6
aY:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cR
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h9
	Fn9881(m, b+2000, b+704, b+688)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(cT+-1) {
		goto aZ
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) != 1 {
		goto k
	}
l:
	bs = 0
	j9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ik == 7 {
		goto a0
	}
	F = bs
a1:
	if F == 0 {
		G = bs
		goto a2
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = e6
a2:
	if G == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[185])))
	if int32(uint32(ai)>>16) != G {
		goto N
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bt = c + e7
	bu = ai & 65535
	bv = bu << 3
	il = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = il
	ka = *(*float64)(unsafe.Add(a, uint32(bt+bv+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ka
a3:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ay
	io = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = io
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if cW&4294967167 != 67 {
		goto a4
	}
	if ay&4294967167 != 67 {
		goto m
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = is
	Fn10122(m, b+2304, b+560, b+544)
	a = m.M
	it = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iu
O:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iC
n:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if cX == 0 {
		goto K
	}
	if cX != 7 {
		goto a5
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(kd) == 0 {
		goto K
	}
a5:
	cY = 4691505202484740096
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cY
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = S
	cZ = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	Fn9329(m, b+2304, b+528, b+512)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 4676634170280116224
	dG = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	az = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if az&-129 != 67 {
		goto a6
	}
	H = -32
a7:
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[186])))
	if fb != base.I32_trunc_sat_f64_u(dG) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187]))) = 0
a8:
	bw = H + 4
	if bw != 0 {
		H = bw
		goto a7
	}
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = az
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iH
	Fn8883(m, b+2352, b+496, b+480)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if iI&4294967167 != 67 {
		goto a9
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iK
ba:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
	Fn10143(m, b+2320, 3, b+1920)
	a = m.M
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iS
	Fn9898(m, b+2304, b+448, b+432, b+416)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iU
	goto d
o:
	bg = 0
	j3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	hU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hU == 7 {
		goto bb
	}
	z = bg
bc:
	if z == 0 {
		A = bg
		goto bd
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eR
bd:
	if A == 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[188])))
	if int32(uint32(af)>>16) != A {
		goto P
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bh = c + eS
	bi = af & 65535
	bj = bi << 3
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hV
	j4 = *(*float64)(unsafe.Add(a, uint32(bh+bj+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j4
be:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cP
	Fn10157(m, b+2336, b+768, 442168, 4024752)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h1
	Fn9881(m, b+2368, b+752, b+736)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto L
an:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(cG+-1) {
		goto bf
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto p
	}
bg:
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hM
	Fn10157(m, b+2304, b+384, 3152, 4025184)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cL
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hN
	if cL&4294967167 != 67 {
		goto bh
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hP
bi:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cN
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 4691504240412065792
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4688299576333959168
	Fn10143(m, b+2304, 3, b+1824)
	a = m.M
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hT
	goto d
ao:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gA
	Fn9072(m, b+2304, b+1360)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto ap
aq:
	t = base.I32_trunc_sat_f64_u(jT)
	goto ar
B:
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gE
	Fn9162(m, b+2304, b+1344, 444352, 4024032)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto at
C:
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gI
	Fn10157(m, b+2304, b+1280, 128032, 4024248)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = at
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gJ
	if at == 0 {
		goto bj
	}
	if at != 7 {
		goto Q
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(jV) != 0 {
		goto Q
	}
bj:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cd
bk:
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(au+-1) {
		goto bl
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto R
	}
q:
	a5 = 0
	jY = *(*float64)(unsafe.Add(a, uint32(l1)))
	he = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if he == 7 {
		goto bm
	}
	v = a5
bn:
	if v == 0 {
		w = a5
		goto bo
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = eA
bo:
	if w == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[189])))
	if int32(uint32(ad)>>16) != w {
		goto S
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	a6 = c + eB
	a7 = ad & 65535
	a8 = a7 << 3
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hf
	jZ = *(*float64)(unsafe.Add(a, uint32(a6+a8+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jZ
bp:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = av
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hi
	if base.I32_wrap_i64(av) != 4 {
		goto bq
	}
	cw = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cw
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cx
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cx
	Fn9070(m, b+2304, 6, b+944, b+928)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hm
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aF = j0
br:
	dx = float64(0)
	if base.F64_gt(aF, dx)|base.F64_lt(aF, dx) != 1 {
		goto bs
	}
	cy = 4691505202484740096
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cy
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = R
	cz = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	Fn9329(m, b+2304, b+912, b+896)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cB
	cC = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	Fn9898(m, b+2304, b+880, b+864, b+848)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hs
	goto d
au:
	if cc == 0 {
		goto d
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gG
	ep = Fn10003(m, b+1296)
	a = m.M
	if ep == 0 {
		goto d
	}
	goto C
Q:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gL
	Fn10157(m, b+2432, b+1264, 128016, 4024320)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gN
	Fn10157(m, b+2416, b+1248, 222240, 4024392)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gP
	goto bk
R:
	ab = base.I32_wrap_i64(au)
	if ab < 6 {
		goto r
	}
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jW) == 0) != 0 {
		goto r
	}
	if ab|128 == 195 {
		goto r
	}
	ce = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cf
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cf
	Fn9293(m, b+2304, b+1216, b+1200)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gV
bt:
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cg
	ch = 4691504927606833152
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cg
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gZ
	Fn9233(m, b+2448, b+1184, b+1168)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if ac < 6 {
		goto s
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jX) == 0) != 0 {
		goto s
	}
	if ac|128 == 195 {
		goto s
	}
	ci = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cj
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cj
	Fn9293(m, b+2304, b+1152, b+1136)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g3
bu:
	ck = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cl
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cl
	Fn9233(m, b+2304, b+1120, b+1104)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cn
	co = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = co
	cp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cp
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cq
	cr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cr
	cs = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cs
	Fn9511(m, b+2400, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cu = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hb
	Fn9898(m, b+2304, b+1024, b+1008, b+992)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hd
	goto q
bl:
	if au == 0 {
		goto q
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gR
	et = Fn10003(m, b+1232)
	a = m.M
	if et == 0 {
		goto q
	}
	goto R
r:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gX
	goto bt
s:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g5
	goto bu
bm:
	v = base.I32_trunc_sat_f64_u(jY)
	goto bn
S:
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hh
	Fn9162(m, b+2304, b+976, 450824, 4024464)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto bp
bq:
	if av == 1 {
		a9 = b + 2480
		goto bv
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ho
	Fn9067(m, b+2304, b+960)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a9 = b + 2304
bv:
	f = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	dw = base.F64_convert_i32_u(bb & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = dw
	aF = dw
	goto br
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ba = 0
		goto by
	}
	du = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), du)), f)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bz
	}
	dv = aE
bA:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dv))
by:
	bb = ba
	goto bx
bz:
	dv = base.F64_add(aE, du)
	goto bA
bs:
	bc = 0
	j1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ht == 7 {
		goto bB
	}
	x = bc
bC:
	if x == 0 {
		y = bc
		goto bD
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = eH
bD:
	if y == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[190])))
	if int32(uint32(ae)>>16) != y {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bd = c + eI
	be = ae & 65535
	bf = be << 3
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hu
	j2 = *(*float64)(unsafe.Add(a, uint32(bd+bf+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j2
bE:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cE
	Fn10157(m, b+2304, b+816, 444824, 4024608)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hx
	if 1 < uint64(aw+-1) {
		goto bF
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) == 1 {
		goto U
	}
	goto o
bB:
	x = base.I32_trunc_sat_f64_u(j1)
	goto bC
T:
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hw
	Fn9162(m, b+2304, b+832, 444352, 4024536)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto bE
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	goto L
bF:
	if aw == 0 {
		goto o
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hz
	eL = Fn10003(m, b+800)
	a = m.M
	if eL == 0 {
		goto o
	}
	goto U
p:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hD
	Fn10157(m, b+2304, b+352, 3152, 4025112)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cH
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hE
	if cH&4294967167 != 67 {
		goto bG
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hG
bH:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4691251765054537728
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	Fn10143(m, b+2304, 3, b+1872)
	a = m.M
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hK
	goto d
bf:
	if cG == 0 {
		goto p
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hB
	eM = Fn10003(m, b+400)
	a = m.M
	if eM != 0 {
		goto bg
	}
	goto p
bG:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hI
	Fn9072(m, b+2304, b+336)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bH
bh:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hR
	Fn9072(m, b+2304, b+368)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bi
bb:
	z = base.I32_trunc_sat_f64_u(j3)
	goto bc
P:
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hX
	Fn9162(m, b+2304, b+784, 441472, 4024680)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto be
aV:
	B = base.I32_trunc_sat_f64_u(j5)
	goto aW
M:
	h6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h7
	Fn9162(m, b+2304, b+720, 451256, 4024824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto aY
k:
	bo = 0
	j7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ic == 7 {
		goto bI
	}
	D = bo
bJ:
	if D == 0 {
		E = bo
		goto bK
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = e1
bK:
	if E == 0 {
		goto V
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[191])))
	if int32(uint32(ah)>>16) != E {
		goto V
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bp = c + e2
	bq = ah & 65535
	br = bq << 3
	id = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = id
	j8 = *(*float64)(unsafe.Add(a, uint32(bp+br+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j8
bL:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	Fn10157(m, b+2304, b+640, 444824, 4024968)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ax
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ih
	if 1 < uint64(ax+-1) {
		goto bM
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto l
	}
	goto n
aZ:
	if cT == 0 {
		goto k
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ib
	e0 = Fn10003(m, b+672)
	a = m.M
	if e0 != 0 {
		goto l
	}
	goto k
bI:
	D = base.I32_trunc_sat_f64_u(j7)
	goto bJ
V:
	ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ig
	Fn9162(m, b+2304, b+656, 444352, 4024896)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bL
bM:
	if ax == 0 {
		goto n
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ij
	e5 = Fn10003(m, b+624)
	a = m.M
	if e5 == 0 {
		goto n
	}
	goto l
a0:
	F = base.I32_trunc_sat_f64_u(j9)
	goto a1
N:
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = in
	Fn9162(m, b+2304, b+608, 450688, 4025040)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto a3
m:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iy
	Fn9559(m, b+2304, b+592, b+576)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iA
	goto O
a4:
	if cW != 1 {
		goto m
	}
	if ay != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(kb, kc)
	goto O
a9:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iM
	Fn9072(m, b+2304, b+464)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto ba
av:
	bx = 0
	ke = *(*float64)(unsafe.Add(a, uint32(l1)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i0 == 7 {
		goto bN
	}
	I = bx
bO:
	if I == 0 {
		J = bx
		goto bP
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fg
bP:
	if J == 0 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[192])))
	if int32(uint32(aj)>>16) != J {
		goto W
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	by = c + fh
	bz = aj & 65535
	bA = bz << 3
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i1
	kf = *(*float64)(unsafe.Add(a, uint32(by+bA+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kf
bQ:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i5
	goto aw
bN:
	I = base.I32_trunc_sat_f64_u(ke)
	goto bO
W:
	i2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i3
	Fn9162(m, b+2304, b+320, 46288, 4025256)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto bQ
ax:
	K = base.I32_trunc_sat_f64_u(kg)
	goto ay
D:
	ji = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jj
	Fn9162(m, b+2304, b+208, 441936, 4025400)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto aA
i:
	bF = 0
	kj = *(*float64)(unsafe.Add(a, uint32(l1)))
	js = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if js == 7 {
		goto bR
	}
	N = bF
bS:
	if N == 0 {
		O = bF
		goto bT
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fq
bT:
	if O == 0 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[193])))
	if int32(uint32(al)>>16) != O {
		goto X
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bG = c + fr
	bH = al & 65535
	bI = bH << 3
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jt
	kk = *(*float64)(unsafe.Add(a, uint32(bG+bI+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kk
bU:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	jw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	Fn9881(m, b+2304, b+96, b+80)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto h
aB:
	if c8 == 0 {
		goto i
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jr
	fp = Fn10003(m, b+128)
	a = m.M
	if fp != 0 {
		goto h
	}
	goto i
bR:
	N = base.I32_trunc_sat_f64_u(kj)
	goto bS
X:
	ju = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jv
	Fn9162(m, b+2304, b+112, 448552, 4025472)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto bU
E:
	dL = *(*float64)(unsafe.Add(a, uint32(l3)))
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dc != 1 {
		goto bV
	}
	if base.F64_ne(dL, float64(3)) != 0 {
		goto t
	}
	goto e
aC:
	if db == 0 {
		goto e
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jz
	fu = Fn10003(m, b+64)
	a = m.M
	if fu == 0 {
		goto e
	}
	goto E
t:
	jA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jB
	bJ = 0
	kl = *(*float64)(unsafe.Add(a, uint32(l1)))
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jC == 7 {
		goto bW
	}
	P = bJ
bX:
	if P == 0 {
		Q = bJ
		goto bY
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fv
bY:
	if Q == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[194])))
	if int32(uint32(am)>>16) != Q {
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bK = c + fw
	bL = am & 65535
	bM = bL << 3
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jD
	km = *(*float64)(unsafe.Add(a, uint32(bK+bM+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = km
Z:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aC
	dd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dd
	de = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	jG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	Fn9870(m, b+2304, b+32, b+16, b)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto e
bV:
	if base.I32_wrap_i64(dc) != 1 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(dL) == 3 {
		goto e
	}
	goto t
bW:
	P = base.I32_trunc_sat_f64_u(kl)
	goto bX
Y:
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jF
	Fn9162(m, b+2304, b+48, 444216, 4025544)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto Z
	goto Z
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var ew, a, ex, ey, ez, eA, eB, eC, eD, u, d, aq, P, eE, g, ar int32
	var eF, eG, eH, Q, eI, eJ, eK, eL, eM, A, v, eN, as, eO, eP, at int32
	var R, eQ, eR, eS, eT, eU, eV, S, eW, eX, eY, au, T, h, av, eZ int32
	var e0, e1, U, e2, e3, e4, e5, e6, B, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, aw, ax, ay, fQ, az, V, e, aA, fR, fS int32
	var fT, W, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f, i, f4, f5 int32
	var f6, f7, f8, aB, X, f9, ga, gb, gc, gd, ge, gf, gg, aC, Y, gh int32
	var gi, gj, gk, gl, gm, gn, gp, aD, Z, gq, gr, gs, gt, gu, gv, gw int32
	var gx, aE, aa, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, C, D int32
	var aF, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, aG, id, ie int32
	var c, ig, ih, ii, ij, aH, aI, ik, il, im, in, j, io, ip, iq, ir int64
	var k, aJ, aK, is, it, aL, aM, iu, aN, iv, iw, ab, aO, aP, ix, iy int64
	var aQ, aR, ac, aS, iz, iA, iB, iC, iD, E, l, aT, aU, aV, iE, iF int64
	var aW, aX, iG, iH, iI, aY, ad, iJ, aZ, iK, iL, a0, ae, af, iM, iN int64
	var iO, iP, a1, ag, iQ, iR, iS, iT, a2, n, iU, iV, iW, iX, o, a3 int64
	var a4, iY, iZ, a5, a6, i0, a7, i1, ah, i2, i3, i4, a8, a9, i5, i6 int64
	var i7, i8, i9, ja, ba, bb, jb, jc, bc, jd, je, jf, bd, be, jg, jh int64
	var bf, ji, jj, jk, jl, bg, bh, jm, jn, jo, jp, jq, jr, bi, bj, js int64
	var jt, bk, bl, ju, jv, jw, jx, bm, jy, jz, jA, jB, bn, bo, bp, bq int64
	var jC, jD, jE, jF, br, bs, jG, jH, bt, bu, jI, jJ, jK, jL, jM, jN int64
	var bv, bw, bx, by, jO, jP, jQ, jR, bz, bA, bB, bC, jS, jT, jU, jV int64
	var jW, jX, bD, bE, jY, jZ, bF, bG, j0, j1, j2, j3, j4, j5, bH, j6 int64
	var j7, j8, j9, bI, bJ, bK, bL, bM, bN, ka, kb, bO, bP, kc, bQ, bR int64
	var kd, ke, bS, bT, p, kf, kg, kh, ki, q, bU, bV, kj, kk, kl, km int64
	var kn, ko, kp, bW, bX, bY, bZ, kq, kr, ks, kt, b0, b1, ku, b2, kv int64
	var w, ai, kw, kx, ky, kz, b3, kA, kB, kC, kD, kE, r, b4, kF, kG int64
	var b5, b6, b7, kH, kI, kJ, kK, b8, b9, kL, ca, kM, kN, kO, kP, kQ int64
	var cb, cc, s, cd, kR, kS, ce, cf, cg, kT, kU, kV, kW, ch, ci, kX int64
	var cj, kY, kZ, k0, k1, k2, ck, cl, t, cm, k3, k4, cn, co, cp, k5 int64
	var k6, k7, k8, cq, cr, k9, cs, la, lb, lc, ld, le, ct, cu, lf, lg int64
	var cv, cw, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, cx, lt int64
	var lu, lv, lw, lx, ly, lz, cy, cz, cA, cB, cC, cD, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, cE, cF, lK, lL, lM, lN, lO, lP, cG, lQ int64
	var lR, lS, lT, lU, lV, lW, cH, cI, cJ, cK, lX, lY, lZ, l6, l7, l8 int64
	var cL, l9, ma, mb, mc, cM, cN, aj, cO, F, cP, cQ, cR, cS, md, ak int64
	var me, mf, mg, mh, mi, mj, cT, cU, cV, cW, G, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, cX, cY, cZ, mu, mv, mw, mx, my, mz, mA, mB int64
	var mC, c0, c1, mD, mE, c2, c3, c4, c5, mF, mG, mH, mI, c6, c7, c8 int64
	var c9, mJ, mK, H, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, da int64
	var mW, mX, mY, mZ, m0, m1, m2, m3, db, m4, m5, m6, m7, dc, dd, al int64
	var de, I, df, dg, dh, di, m8, am, m9, na, nb, nc, nd, ne, dj, dk int64
	var dl, dm, J, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, dn int64
	var do, dp, nr, ns, nt, nu, nv, nw, nx, ny, nz, dq, dr, nA, nB, ds int64
	var dt, du, dv, nC, nD, nE, nF, dw, dx, dy, dz, nG, nH, K, nI, nJ int64
	var nK, nL, nM, nN, nO, dA, dB, dC, dD, nP, nQ, dE, nR, nS, nT, nU int64
	var dF, dG, an, dH, L, dI, dJ, dK, dL, nV, ao, nW, nX, nY, nZ, n0 int64
	var n1, dM, dN, dO, dP, N, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob int64
	var oc, od, dQ, dR, dS, dT, dU, oe, of, og, dV, dW, dX, dY, dZ, d0 int64
	var oh, oi, d1, oj, ok, ol, om, on, oo, op, oq, or, d2, d3, os, ot int64
	var d4, d5, d6, d7, ou, ov, O, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, d8 int64
	var oI, oJ, d9, ea, oK, oL, oM, oN, oO, ap, eb, oP, ec, ed, oQ, oR float64
	var ee, ef, eg, eh, oS, ei, ej, oT, oU, ek, el, oV, oW, oX, oY, oZ float64
	var o0, em, en, o1, o2, o3, eo, ep, o4, x, o5, eq, er, es, et, o6 float64
	var y, o7, eu, ev, o8, z, o9, pa, pb, pc float64
	_ = f4
	ew = m.G0
	a = ew - 6928
	m.G0 = a
	if 33030144 <= uint32(a+4864) {
		goto O
	}
	ex = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ex-(a+4864)) < 131073 {
		goto O
	}
	Fn8678(m, a+4864)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
O:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = c
	ig = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ih
	Fn10157(m, a+4848, a+3720, 127048, 5094096)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ij
	Fn10157(m, a+4832, a+3704, 622128, 5094168)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = aH
	oI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	aI = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))))
	if aI == 72 {
		goto ah
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = il
	Fn9115(m, a+4816, a+3688)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = in
	Fn10116(m, a+3672)
	b = m.M
ah:
	eC = 0
	eD = *(*int32)(unsafe.Add(b, _consts[195]))
	u = eD + 7799
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	aq = base.I32_trunc_sat_f64_u(oI)
	P = d + aq
	eE = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	g = eC
ai:
	if aI != 72 {
		goto aj
	}
	ar = *(*int32)(unsafe.Add(b, uint32(P)))
	if ar <= g {
		goto d
	}
	if uint32(ar) <= uint32(g) {
		goto i
	}
	eF = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(eF) <= uint32(g) {
		goto i
	}
	eG = *(*int32)(unsafe.Add(b, uint32(P)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+eG+g<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = j
j:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = aM
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = iu
	if base.I32_wrap_i64(aM) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = base.F64_convert_i32_u(aq)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = aN
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = iv
	Fn9424(m, a+4784, a+3624, g)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
al:
	A = g + 1
k:
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = iw
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = ab
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = aO
	v = base.I32_wrap_i64(aO)
	if uint32(v+-80) < 12 {
		aT = ab
		goto P
	}
	oK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	aP = 0
	if v == 72 {
		E = aP
		goto l
	}
	if v == 195 {
		E = aP
		goto l
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = iy
	Fn9115(m, a+6912, a+3608)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = aQ
	Fn10116(m, a+3592)
	b = m.M
	oL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	as = base.I32_trunc_sat_f64_u(oL)
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	aS = ac & 4294967295
	if aS != 0 {
		goto am
	}
	if as == 0 {
		E = ac
		goto l
	}
am:
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iA
	Fn8912(m, a+6912, a+3560)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = iC
	Fn9207(m, a+6912, a+3544)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	oM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	ap = oM
	S = base.B2i32(aS == 0) | base.B2i32(as != 0)
	ae = iD
	af = ac
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = ae
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ap
	if af != 0 {
		goto an
	}
	if S == 0 {
		goto ao
	}
an:
	Fn10117(m)
	b = m.M
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = iN
	Fn9116(m, a+6912, a+3464)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
ao:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = iP
	Fn10157(m, a+6912, a+3448, 622176, 5094240)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = a1
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = ag
	eb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = eb
	if base.I32_wrap_i64(ag) == 72 {
		goto ap
	}
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = iR
	Fn9115(m, a+4736, a+3432)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = iT
	Fn10116(m, a+3416)
	b = m.M
ap:
	au = base.I32_trunc_sat_f64_u(eb)
	T = d + au
	a2 = ag
	h = 0
aq:
	if base.I32_wrap_i64(a2) != 72 {
		goto ar
	}
	av = *(*int32)(unsafe.Add(b, uint32(T)))
	if av <= h {
		goto m
	}
	if uint32(av) <= uint32(h) {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(eZ) <= uint32(h) {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(T)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+e0+h<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = n
o:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = a6
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = i0
	if base.I32_wrap_i64(a6) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = base.F64_convert_i32_u(au)
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = a7
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = i1
	Fn9424(m, a+4704, a+3368, h)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
at:
	B = h + 1
p:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = ah
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = i2
	if ah == 0 {
		goto R
	}
	if ah != 7 {
		goto au
	}
	oQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	if base.I32_trunc_sat_f64_u(oQ) == 0 {
		goto R
	}
au:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = i4
	Fn10157(m, a+6912, a+3352, 594632, 5094312)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = a8
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = i6
	Fn10157(m, a+4656, a+3336, 3152, 5094384)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = i8
	e9 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	if e9 != 7 {
		goto av
	}
	oR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	if base.I32_trunc_sat_f64_u(oR) == 0 {
		goto b
	}
av:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ja
	Fn10157(m, a+6912, a+3320, 139696, 5094456)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ba
	fb = Fn10129(m, a+3304, 595928, 9)
	b = m.M
	if fb == 0 {
		goto e
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = jc
	Fn10157(m, a+6912, a+3288, 3152, 5094528)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = jd
	if bc&4294967167 != 67 {
		goto e
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = jf
	Fn10157(m, a+6912, a+3272, 3152, 5094744)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bd
	jg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = jh
	Fn5759(m, a+6912, a+3256, a+3240)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	if 1 < uint64(bf+-1) {
		goto aw
	}
	ee = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) == 1 {
		goto S
	}
e:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = jr
	Fn10157(m, a+6912, a+3144, 139696, 5094960)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bi
	fl = Fn10129(m, a+3128, 595816, 10)
	b = m.M
	if fl == 0 {
		goto f
	}
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = jt
	Fn10157(m, a+6912, a+3112, 430200, 5095032)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bk
	Fn10157(m, a+4624, a+3096, 368, 5095104)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = jx
	Fn5759(m, a+6912, a+3080, a+3064)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	if 1 < uint64(bm+-1) {
		goto ax
	}
	eg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) != 1 {
		goto f
	}
ay:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = jB
	Fn10157(m, a+6912, a+3032, 183536, 5095176)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bn
	Fn10157(m, a+6912, a+3016, 111736, 5095248)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bq
	jC = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bp
	Fn9887(m, a+6912, a+3000, a+2984)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
b:
	oB = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))))
	a2 = oB
	h = B
	goto aq
a:
	return
d:
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	if oF != 0 {
		goto az
	}
	pc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	if base.I32_trunc_sat_f64_u(pc) == 0 {
		goto aA
	}
az:
	Fn10117(m)
	b = m.M
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = oH
	Fn9116(m, a+6912, a+8)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
aA:
	d8 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d8
	*(*int64)(unsafe.Add(b, uint32(l0))) = d8
	m.G0 = a + 6928
	return
i:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = aL
	goto j
aj:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = ip
	Fn9207(m, a+6912, a+3656)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = ir
	oJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	Q = d + base.I32_trunc_sat_f64_u(oJ)
	eI = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(eI) < 3 {
		goto q
	}
	eJ = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(eJ) <= 2 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+eK)+16))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = k
r:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	if 1 < uint64(aK+-1) {
		goto aC
	}
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) != 1 {
		A = g
		goto k
	}
	goto d
ak:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
q:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = aJ
	goto r
aB:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
aC:
	if aK == 0 {
		A = g
		goto k
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = it
	eL = Fn10003(m, a+3640)
	b = m.M
	if eL != 0 {
		goto d
	}
	A = g
	goto k
g:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = ad
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = iJ
	if base.I32_wrap_i64(ad) != 0 {
		a0 = ad
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = base.F64_convert_i32_u(at)
	aZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aZ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = iK
	Fn9424(m, a+4752, a+3576, 1)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	a0 = iL
aD:
	oO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	ap = oO
	S = 0
	ae = a0
	af = E
	goto Q
s:
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = aY
	goto g
P:
	if v&-129 != 67 {
		goto aE
	}
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = aU
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = aV
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aV
	Fn9060(m, a+6912, a+3496, a+3480)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
aF:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	oN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	ap = oN
	S = 0
	ae = iI
	af = aT
	goto Q
l:
	if v != 72 {
		aT = E
		goto P
	}
	at = base.I32_trunc_sat_f64_u(oK)
	R = d + at
	eQ = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(eQ) < 2 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(eR) <= 1 {
		goto s
	}
	eS = *(*int32)(unsafe.Add(b, uint32(R)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+eS)+8))
	if l == 0 {
		goto s
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = l
		goto g
	}
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
aE:
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = aW
	aX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = aX
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = aX
	Fn9878(m, a+6912, a+3528, a+3512)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto aF
T:
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	if oC != 0 {
		goto aG
	}
	pb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	if base.I32_trunc_sat_f64_u(pb) == 0 {
		goto aH
	}
aG:
	Fn10117(m)
	b = m.M
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = oE
	Fn9116(m, a+6912, a+24)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
aH:
	if aG == 0 {
		g = A
		goto ai
	}
	goto d
m:
	aG = 0
	goto T
aI:
	Fn10017(m, 42, 96824)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = a5
	goto o
ar:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = iV
	Fn9207(m, a+6912, a+3400)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = iX
	oP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	U = d + base.I32_trunc_sat_f64_u(oP)
	e2 = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(e2) < 3 {
		goto t
	}
	e3 = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(e3) <= 2 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(U)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+e4)+16))
	if o == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(o) {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = o
u:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	if 1 < uint64(a4+-1) {
		goto aK
	}
	ec = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto m
	}
	B = h
	goto p
as:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
t:
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = a3
	goto u
aJ:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto u
aK:
	if a4 == 0 {
		B = h
		goto p
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = iZ
	e5 = Fn10003(m, a+3384)
	b = m.M
	if e5 != 0 {
		goto m
	}
	B = h
	goto p
R:
	Fn10017(m, 42, 96968)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = jl
	Fn10157(m, a+6912, a+3208, 183536, 5094816)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bg
	Fn10157(m, a+4640, a+3192, 111736, 5094888)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = jp
	Fn9887(m, a+6912, a+3176, a+3160)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
aw:
	if bf == 0 {
		goto e
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = jj
	ff = Fn10003(m, a+3224)
	b = m.M
	if ff == 0 {
		goto e
	}
	goto S
f:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = jF
	Fn10157(m, a+6912, a+2968, 139696, 5095320)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = br
	fu = Fn10129(m, a+2952, 595816, 10)
	b = m.M
	if fu == 0 {
		goto U
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = jH
	Fn10157(m, a+6912, a+2936, 430200, 5095392)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bt
	Fn10157(m, a+4608, a+2920, 368, 5095464)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = jL
	Fn5760(m, a+4160, a+2904, a+2888)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	if fy != 7 {
		goto aL
	}
	oS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	if base.I32_trunc_sat_f64_u(oS) == 0 {
		goto U
	}
aL:
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = jN
	Fn10157(m, a+6912, a+2872, 430200, 5095536)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bv
	Fn10157(m, a+6912, a+2856, 368, 5095608)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bx
	jO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = jP
	Fn5760(m, a+4592, a+2840, a+2824)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = jR
	Fn10157(m, a+6912, a+2808, 183536, 5095680)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bz
	Fn10157(m, a+6912, a+2792, 111736, 5095752)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = bC
	jS = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = jT
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bB
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = jV
	Fn9901(m, a+6912, a+2776, a+2760, a+2744)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto b
ax:
	if bm == 0 {
		goto f
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = jz
	fp = Fn10003(m, a+3048)
	b = m.M
	if fp == 0 {
		goto f
	}
	goto ay
U:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jX
	Fn10157(m, a+6912, a+2728, 139696, 5095824)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bD
	fG = Fn10129(m, a+2712, 598792, 12)
	b = m.M
	if fG == 0 {
		goto v
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = jZ
	Fn10157(m, a+6912, a+2696, 111656, 5095896)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bF
	Fn10157(m, a+4576, a+2680, 183536, 5095968)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = j1
	Fn10157(m, a+4560, a+2664, 111736, 5096040)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = j5
	Fn9886(m, a+4144, a+2648, a+2632)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	if 1 < uint64(bH+-1) {
		goto aM
	}
	ei = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) == 1 {
		goto V
	}
v:
	lZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = lZ
	l6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = l8
	Fn5761(m, a+6912, a+1608, a+1592)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	if 1 < uint64(cL+-1) {
		goto aN
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		goto W
	}
X:
	mQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = mV
	Fn5763(m, a+6912, a, a+1128, a+1112, a+1096)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	if 1 < uint64(da+-1) {
		goto aO
	}
	eq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) != 1 {
		goto w
	}
x:
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = m7
	Fn10157(m, a+6912, a+1000, 183536, 5100216)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dc
	Fn10157(m, a+6912, a+984, 268120, 5100288)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = al
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = de
	if base.I32_wrap_i64(al) != 7 {
		goto aP
	}
	o6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	if base.I32_trunc_sat_f64_u(o6) == 0 {
		goto b
	}
aP:
	hk = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	if hk == 6 {
		goto aQ
	}
	hl = Fn10113(m, u, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = base.F64_convert_i32_u(hl)
aQ:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = I
	y = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	dg = df + -1
	if 3 < uint64(dg) {
		goto y
	}
	switch base.I32_wrap_i64(dg) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto aR
	}
	dh = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(dh) {
		goto aS
	}
	di = dh
aT:
	am = di
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = am
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ne
	Fn9927(m, a+6912, 2, u, a+968, l1, a+952, a+936, 1, a+3824)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dj
	Fn9115(m, a+6912, a+920)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dl
	Fn10116(m, a+904)
	b = m.M
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = J
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ng
	ho = Fn9956(m, a+888, a+872, 0)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		goto aU
	}
aV:
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ni
	Fn9957(m, a+6912, a+856)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = nm
	hr = Fn9958(m, a+840)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr == 0 {
		goto aW
	}
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = no
	Fn9477(m, a+6912, a+824)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nq
aW:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dn
	Fn10157(m, a+6912, a+808, 183536, 5100360)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = dp
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = nr
	if base.I32_wrap_i64(dp) == 0 {
		goto aX
	}
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ns
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = nv
	Fn9166(m, a+6912, a+792, 268120, a+776, 5100432, 1)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = nz
	Fn10157(m, a+6912, a+760, 244576, 5100504)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = dq
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = nB
	Fn10157(m, a+6912, a+744, 183536, 5100576)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ds
	Fn10157(m, a+6912, a+728, 621704, 5100648)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = dv
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = nD
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = du
	Fn5762(m, a+6912, l1, a+712, a+696)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = nF
	Fn10157(m, a+6912, a+680, 183536, 5100720)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dw
	Fn10157(m, a+6912, a+664, 111736, 5100792)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = dz
	nG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = nH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dy
	Fn9887(m, a+6912, a+648, a+632)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = K
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = nJ
	hD = Fn9956(m, a+616, a+600, 0)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD == 0 {
		goto aV
	}
aU:
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	if nK != 0 {
		goto aY
	}
	o7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	if base.I32_trunc_sat_f64_u(o7) == 0 {
		goto b
	}
aY:
	Fn10117(m)
	b = m.M
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = nM
	Fn9116(m, a+6912, a+584)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto b
V:
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = j9
	Fn10157(m, a+6912, a+2600, 111656, 5096112)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bI
	Fn10157(m, a+6912, a+2584, 183536, 5096184)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bK
	Fn10157(m, a+6912, a+2568, 111736, 5096256)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = bN
	ka = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = kb
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bM
	Fn9900(m, a+4544, a+2552, a+2536)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aw = 0
	ax = Fn10106(m, aw, 2)
	b = m.M
	ay = d + ax
	*(*int32)(unsafe.Add(b, uint32(ay))) = aw
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_convert_i32_u(ax)
	bO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bP
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = kc
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = bQ
	bR = bP & 4294967295
	if bR == bQ {
		goto aZ
	}
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ke
	Fn9115(m, a+6912, a+2520)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bS
	Fn10116(m, a+2504)
	b = m.M
aZ:
	oT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	az = base.I32_trunc_sat_f64_u(oT)
	V = d + az
	e = 0
c:
	if bR != 72 {
		goto a0
	}
	aA = *(*int32)(unsafe.Add(b, uint32(V)))
	if aA <= e {
		goto z
	}
	if uint32(aA) <= uint32(e) {
		goto A
	}
	fR = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(fR) <= uint32(e) {
		goto A
	}
	fS = *(*int32)(unsafe.Add(b, uint32(V)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+fS+e<<3)))
	if p == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(p) {
		goto a1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = p
B:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = b1
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = ku
	if base.I32_wrap_i64(b1) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = base.F64_convert_i32_u(az)
	b2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b2
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = kv
	Fn9424(m, a+4496, a+2360, e)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
a2:
	f = e + 1
C:
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = w
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = w
	i = base.I32_wrap_i64(w)
	f4 = base.B2i32(i != 72)
	if i != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = 1
	oW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	f5 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(oW))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = base.F64_convert_i32_u(f5)
a4:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = 0
	b3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = b3
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	if kA != b3 {
		goto a5
	}
	oX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	if base.F64_gt(oX, float64(0)) == 0 {
		e = f
		goto c
	}
a6:
	if i != 72 {
		goto a7
	}
	oY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	aB = base.I32_trunc_sat_f64_u(oY)
	X = d + aB
	f9 = *(*int32)(unsafe.Add(b, uint32(X)))
	if f9 == 0 {
		goto D
	}
	ga = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if ga == 0 {
		goto D
	}
	gb = *(*int32)(unsafe.Add(b, uint32(X)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+gb)))
	if r == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(r) {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = r
E:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = b9
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = kL
	if base.I32_wrap_i64(b9) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = base.F64_convert_i32_u(aB)
	ca = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ca
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = kM
	Fn9424(m, a+4448, a+2232, 0)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
a9:
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = kO
Z:
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = kQ
	Fn10157(m, a+6912, a+2216, 97528, 5096328)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cb
	gg = Fn10129(m, a+2200, 673888, 8)
	b = m.M
	if gg != 0 {
		goto h
	}
	if i != 72 {
		goto ba
	}
	oZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	aC = base.I32_trunc_sat_f64_u(oZ)
	Y = d + aC
	gh = *(*int32)(unsafe.Add(b, uint32(Y)))
	if gh == 0 {
		goto F
	}
	gi = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if gi == 0 {
		goto F
	}
	gj = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+gj)))
	if s == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(s) {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = s
G:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = ci
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = kX
	if base.I32_wrap_i64(ci) != 0 {
		goto bc
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4048)) = base.F64_convert_i32_u(aC)
	cj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cj
	kY = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = kY
	Fn9424(m, a+4416, a+2120, 0)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
bc:
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = k0
aa:
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = k2
	Fn10157(m, a+6912, a+2104, 97528, 5096400)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ck
	gp = Fn10129(m, a+2088, 368, 4)
	b = m.M
	if gp == 0 {
		e = f
		goto c
	}
	if i != 72 {
		goto bd
	}
	o0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	aD = base.I32_trunc_sat_f64_u(o0)
	Z = d + aD
	gq = *(*int32)(unsafe.Add(b, uint32(Z)))
	if gq == 0 {
		goto H
	}
	gr = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if gr == 0 {
		goto H
	}
	gs = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+gs)))
	if t == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(t) {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = t
I:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = cr
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = k9
	if base.I32_wrap_i64(cr) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(aD)
	cs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = cs
	la = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = la
	Fn9424(m, a+4384, a+2008, 0)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
bf:
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = lc
ab:
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = le
	Fn10157(m, a+6912, a+1992, 368, 5096472)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = ct
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = lg
	Fn10157(m, a+4352, a+1976, 111688, 5096544)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	en = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	if cw != 1 {
		goto bg
	}
	if cv != 1 {
		e = f
		goto c
	}
	if base.F64_ne(em, en) != 0 {
		e = f
		goto c
	}
h:
	if w&4294967295 != 72 {
		goto bh
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = 1
	o1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	gA = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(o1))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = base.F64_convert_i32_u(gA)
bi:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = 4607182418800017408
	cx = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = cx
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if lt != cx {
		goto bj
	}
	o2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	if base.F64_gt(o2, float64(1)) != 0 {
		goto ac
	}
bk:
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = lW
	Fn10157(m, a+6912, a+1848, 183536, 5096688)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cH
	Fn10157(m, a+6912, a+1832, 111736, 5096760)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = cK
	lX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = lY
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cJ
	Fn9887(m, a+6912, a+1816, a+1800)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	e = f
	goto c
aM:
	if bH == 0 {
		goto v
	}
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = j7
	fL = Fn10003(m, a+2616)
	b = m.M
	if fL == 0 {
		goto v
	}
	goto V
A:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = b0
	goto B
z:
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	if kl != 0 {
		goto bl
	}
	oV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	if base.I32_trunc_sat_f64_u(oV) == 0 {
		goto bm
	}
bl:
	Fn10117(m)
	b = m.M
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = kn
	Fn9116(m, a+6912, a+2456)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
bm:
	fZ = *(*int32)(unsafe.Add(b, uint32(ay)))
	if fZ == 0 {
		goto b
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = kp
	Fn10157(m, a+6912, a+2440, 183536, 5096832)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bW
	Fn10157(m, a+6912, a+2424, 111736, 5096904)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bZ
	kq = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = kr
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bY
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = kt
	Fn9901(m, a+6912, a+2408, a+2392, a+2376)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto b
a0:
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = kg
	Fn9207(m, a+6912, a+2488)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = ki
	oU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	W = d + base.I32_trunc_sat_f64_u(oU)
	fU = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(fU) < 3 {
		goto J
	}
	fV = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(fV) <= 2 {
		goto J
	}
	fW = *(*int32)(unsafe.Add(b, uint32(W)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fW)+16))
	if q == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(q) {
		goto bn
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = q
K:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	if 1 < uint64(bV+-1) {
		goto bo
	}
	ek = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		f = e
		goto C
	}
	goto z
a1:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto B
J:
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = bU
	goto K
bn:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto K
bo:
	if bV == 0 {
		f = e
		goto C
	}
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = kk
	fX = Fn10003(m, a+2472)
	b = m.M
	if fX == 0 {
		f = e
		goto C
	}
	goto z
a3:
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = kx
	Fn9872(m, a+6912, a+2344)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = kz
	goto a4
a5:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = kE
	f7 = Fn10149(m, a+2328, a+2312)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 != 1 {
		e = f
		goto c
	}
	goto a6
D:
	b8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = b8
	goto E
a7:
	if i&-129 != 67 {
		goto bp
	}
	b4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = b4
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = kG
	b5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = b4
	Fn9060(m, a+4464, a+2264, a+2248)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto Z
a8:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto E
bp:
	b6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = b7
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = kI
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = b7
	Fn9878(m, a+6912, a+2296, a+2280)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = kK
	goto Z
F:
	ch = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = ch
	goto G
ba:
	if i&-129 != 67 {
		goto bq
	}
	cd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = cd
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = kS
	ce = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = cd
	Fn9060(m, a+4432, a+2152, a+2136)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto aa
bb:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto G
bq:
	cf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = cf
	cg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cg
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = kU
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = cg
	Fn9878(m, a+6912, a+2184, a+2168)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = kW
	goto aa
H:
	cq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = cq
	goto I
bd:
	if i&-129 != 67 {
		goto br
	}
	cm = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cm
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = k4
	cn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = cm
	Fn9060(m, a+4400, a+2040, a+2024)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto ab
be:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto I
br:
	co = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = co
	cp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = cp
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = k6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cp
	Fn9878(m, a+6912, a+2072, a+2056)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = k8
	goto ab
bg:
	aE = base.I32_wrap_i64(cv)
	aa = base.I32_wrap_i64(cw)
	if aa&-129 != 67 {
		goto bs
	}
	if aE&-129 == 67 {
		goto bt
	}
bs:
	if aa != aE {
		e = f
		goto c
	}
	if aa != 4 {
		goto bu
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = lk
	gy = Fn10146(m, a+1960, a+1944)
	b = m.M
	if gy != 0 {
		e = f
		goto c
	}
	goto h
bt:
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = lo
	gz = Fn10130(m, a+1928, a+1912)
	b = m.M
	if gz == 0 {
		e = f
		goto c
	}
	goto h
bu:
	if base.I32_trunc_sat_f64_u(em) != base.I32_trunc_sat_f64_u(en) {
		e = f
		goto c
	}
	goto h
bh:
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = lq
	Fn9872(m, a+6912, a+1896)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = ls
	goto bi
ac:
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = lz
	o3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[126])))
	gE = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(o3))+12))
	if gE == 0 {
		goto bv
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cy
	Fn10157(m, a+6912, a+1784, 111680, 5096616)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = cB
	cC = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cC
	cD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = cA
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = lB
	Fn9877(m, a+4368, a+1768, a+1752)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = lH
	Fn9870(m, a+6912, a+1736, a+1720, a+1704)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = lJ
	e = f
	goto c
bj:
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = lx
	gC = Fn10149(m, a+1880, a+1864)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC != 1 {
		goto bk
	}
	goto ac
bv:
	cE = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cE
	cF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cF
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = lL
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cF
	Fn9877(m, a+6912, a+1688, a+1672)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = lN
	C = Fn10049(m, eE, 72)
	b = m.M
	D = d + C
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = C + 16
	aF = 0
	*(*int32)(unsafe.Add(b, uint32(D))) = aF
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = lP
	Fn10109(m, C, aF, a+1656)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(D))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(C)
	cG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cG
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = lS
	Fn9301(m, a+6912, a+1640, a+1624)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = lU
	e = f
	goto c
W:
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = mc
	Fn10157(m, a+6912, a+1560, 183536, 5097552)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cM
	Fn10157(m, a+6912, a+1544, 268120, 5097624)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = aj
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = cO
	if base.I32_wrap_i64(aj) != 7 {
		goto bw
	}
	o4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	if base.I32_trunc_sat_f64_u(o4) == 0 {
		goto b
	}
bw:
	gR = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	if gR == 6 {
		goto bx
	}
	gS = Fn10113(m, u, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = base.F64_convert_i32_u(gS)
bx:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = F
	x = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	cQ = cP + -1
	if 3 < uint64(cQ) {
		goto L
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto by
	}
	cR = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cR) {
		goto bz
	}
	cS = cR
bA:
	ak = cS
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = ak
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = mj
	Fn9927(m, a+6912, 2, u, a+1528, l1, a+1512, a+1496, 1, a+3880)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cT
	Fn9115(m, a+6912, a+1480)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cV
	Fn10116(m, a+1464)
	b = m.M
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = G
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ml
	gV = Fn9956(m, a+1448, a+1432, 0)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if gV != 0 {
		goto bB
	}
bC:
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = mn
	Fn9957(m, a+4512, a+1416)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = mp
	gY = Fn9958(m, a+1400)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY == 0 {
		goto bD
	}
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = mr
	Fn9477(m, a+6912, a+1384)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = mt
bD:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cX
	Fn10157(m, a+6912, a+1368, 183536, 5098416)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = cZ
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = mu
	if base.I32_wrap_i64(cZ) == 0 {
		goto bE
	}
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = my
	Fn9166(m, a+6912, a+1352, 268120, a+1336, 5098488, 1)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = mC
	Fn10157(m, a+6912, a+1320, 244576, 5098848)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = c0
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = mE
	Fn10157(m, a+6912, a+1304, 183536, 5098920)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c2
	Fn10157(m, a+6912, a+1288, 621704, 5098992)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = c5
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = mG
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c4
	Fn5762(m, a+6912, l1, a+1272, a+1256)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = mI
	Fn10157(m, a+6912, a+1240, 183536, 5099064)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c6
	Fn10157(m, a+6912, a+1224, 111736, 5099136)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = c9
	mJ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = mK
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c8
	Fn9887(m, a+6912, a+1208, a+1192)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = H
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = mM
	ha = Fn9956(m, a+1176, a+1160, 0)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha == 0 {
		goto bC
	}
bB:
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	if mN != 0 {
		goto bF
	}
	o5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	if base.I32_trunc_sat_f64_u(o5) == 0 {
		goto b
	}
bF:
	Fn10117(m)
	b = m.M
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = mP
	Fn9116(m, a+6912, a+1144)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto b
aN:
	if cL == 0 {
		goto X
	}
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ma
	gO = Fn10003(m, a+1576)
	b = m.M
	if gO == 0 {
		goto X
	}
	goto W
L:
	ak = cP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto ad
by:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto L
	}
bG:
	md = Fn9997(m, x)
	b = m.M
	ak = md
	goto ad
bz:
	cS = 9221120237041090560
	goto bA
bE:
	Fn10017(m, 42, 96824)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = nO
	Fn10157(m, a+6912, a+568, 183536, 5100864)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dA
	Fn10157(m, a+6912, a+552, 111736, 5100936)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dD
	nP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = nQ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dC
	Fn9886(m, a+3792, a+536, a+520)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	if 1 < uint64(dE+-1) {
		goto bH
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto ae
	}
	goto b
w:
	mY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = m3
	Fn5764(m, a+6912, a+1064, a+1048, a+1032)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	if 1 < uint64(db+-1) {
		goto bI
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto x
	}
	goto M
aO:
	if da == 0 {
		goto w
	}
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = mX
	hf = Fn10003(m, a+1080)
	b = m.M
	if hf != 0 {
		goto x
	}
	goto w
bI:
	if db == 0 {
		goto M
	}
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = m5
	hh = Fn10003(m, a+1016)
	b = m.M
	if hh == 0 {
		goto M
	}
	goto x
y:
	am = df<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto Y
aR:
	if base.F64_ge(y, float64(0)) == 0 {
		goto bJ
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto y
	}
bJ:
	m8 = Fn9997(m, y)
	b = m.M
	am = m8
	goto Y
aS:
	di = 9221120237041090560
	goto aT
aX:
	Fn10017(m, 42, 96824)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = nU
	Fn10157(m, a+6912, a+488, 183536, 5101008)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dF
	Fn10157(m, a+6912, a+472, 268120, 5101080)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = an
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = dH
	if base.I32_wrap_i64(an) != 7 {
		goto af
	}
	o8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	if base.I32_trunc_sat_f64_u(o8) != 0 {
		goto af
	}
	aG = 1
	goto T
bH:
	if dE == 0 {
		goto b
	}
	nR = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = nS
	hK = Fn10003(m, a+504)
	b = m.M
	if hK == 0 {
		goto b
	}
	goto ae
af:
	hN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	if hN == 6 {
		goto bK
	}
	hO = Fn10113(m, u, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = base.F64_convert_i32_u(hO)
bK:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = L
	z = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	dJ = dI + -1
	if 3 < uint64(dJ) {
		goto N
	}
	switch base.I32_wrap_i64(dJ) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto bL
	}
	dK = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(dK) {
		goto bM
	}
	dL = dK
bN:
	ao = dL
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ao
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n1
	Fn9927(m, a+6912, 2, u, a+456, l1, a+440, a+424, 1, a+3752)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dM
	Fn9115(m, a+6912, a+408)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dO
	Fn10116(m, a+392)
	b = m.M
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = N
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = n3
	hR = Fn9956(m, a+376, a+360, 0)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != 0 {
		goto bO
	}
bP:
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n5
	Fn9957(m, a+6912, a+344)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n9
	hU = Fn9958(m, a+328)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if hU == 0 {
		goto bQ
	}
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ob
	Fn9477(m, a+6912, a+312)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = od
bQ:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dQ
	Fn10157(m, a+6912, a+296, 183536, 5101152)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dS
	Fn10157(m, a+6912, a+280, 368, 5101224)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = dU
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = oe
	if base.I32_wrap_i64(dU) != 7 {
		goto bR
	}
	o9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if base.I32_trunc_sat_f64_u(o9) == 0 {
		goto bS
	}
bR:
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = og
	Fn10157(m, a+6912, a+264, 183536, 5101296)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dV
	Fn10157(m, a+6912, a+248, 368, 5101368)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dX
	Fn10157(m, a+6912, a+232, 139696, 5101440)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dZ
	h2 = Fn10129(m, a+216, 469880, 5)
	b = m.M
	if h2 != 0 {
		goto bT
	}
bS:
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = oi
	Fn10157(m, a+6912, a+200, 183536, 5101512)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = d1
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = oj
	if base.I32_wrap_i64(d1) == 0 {
		goto aI
	}
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = on
	Fn9166(m, a+6912, a+184, 268120, a+168, 5101584, 1)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = or
	Fn10157(m, a+6912, a+152, 244576, 5101656)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = d2
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ot
	Fn10157(m, a+6912, a+136, 183536, 5101728)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d4
	Fn10157(m, a+6912, a+120, 621704, 5101800)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = d7
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ov
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d6
	Fn5762(m, a+6912, l1, a+104, a+88)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
bT:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = O
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ox
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	h9 = Fn9956(m, a+72, a+56, 0)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 == 0 {
		goto bP
	}
bO:
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	if oy != 0 {
		goto bU
	}
	pa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	if base.I32_trunc_sat_f64_u(pa) == 0 {
		goto b
	}
bU:
	Fn10117(m)
	b = m.M
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = oA
	Fn9116(m, a+6912, a+40)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
N:
	ao = dI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto ag
bL:
	if base.F64_ge(z, float64(0)) == 0 {
		goto bV
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto N
	}
bV:
	nV = Fn9997(m, z)
	b = m.M
	ao = nV
	goto ag
bM:
	dL = 9221120237041090560
	goto bN
}
