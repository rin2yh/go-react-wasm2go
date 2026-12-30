package p11

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p10"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ax, hs, b, cP, dI, p, k, h, f, g, x, d, e, y, H, i int32
	var aD, aG, ba, bb, bc, bQ, bR, bS, cq, cr, cs, cA, cB, cC, cD, cE int32
	var cF, cG, cQ, ht, hu, hv, c, l, hw, q, r, s, t, n, bd, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var z, hO, A, B, D, hP, E, F, hQ, hR, hS, dJ, I, J, K, hT int32
	var dK, hU, dL, cR, L, dM, hV, cS, dN, N, hW, dO, hX, cH, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, dP, dQ int32
	var ie, dR, cT, bl, dS, ig, cU, dT, ct, dU, ih, aA, aB, ii, dV, ij int32
	var ik, il, im, in, io, ip, iq, dW, cV, dX, dY, be, ir, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, dZ int32
	var cW, d0, d1, bf, iK, iL, iM, iN, iO, d2, cX, d3, aC, iP, iQ, iR int32
	var iS, iT, iU, d4, iV, iW, iX, iY, iZ, i0, d5, d6, i1, i2, d7, cY int32
	var cZ, cu, d8, i3, i4, d9, i5, ea, i6, eb, ec, bm, bn, bo, bg, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, aH, ed, i7 int32
	var i8, i9, ja, jb, jc, jd, je, c0, jf, jg, jh, ji, ee, c1, ef, eg int32
	var aJ, jj, jk, jl, jm, jn, eh, c2, ei, ej, aK, jo, jp, jq, ek, jr int32
	var js, jt, ju, jv, el, c3, em, cv, en, jw, jx, jy, jz, jA, jB, eo int32
	var jC, jD, jE, jF, jG, ep, eq, jH, jI, er, c4, c5, cw, es, jJ, jK int32
	var et, jL, eu, jM, ev, ew, bT, bU, bD, bE, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, bh, ex, jN, jO, jP, jQ, jR, jS, jT int32
	var aL, aM, aN, aI, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, jU, ey, c6, ez, eA, b8, jV, jW, jX, jY, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, af, ag, W, X, Y, Z, aa, ab, ac int32
	var ad, Q, R, ae, S, T, P, jZ, eB, j0, eC, c7, ay, eD, j1, c8 int32
	var eE, az, j2, eF, eG, j3, j4, eH, j5, j6, j7, eI, j8, c9, j9, eJ int32
	var bi, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr, eK, ks, bj, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, eL, kM, kN, kO, kP, kQ, eM int32
	var kR, kS, kT, kU, eN, eO, da, eP, eQ, kV, db, kW, kX, kY, kZ, k0 int32
	var k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var cx, bk, b9, cy, cI, cJ, u, o, C, G, j, eR, ca, eS, dc, eT float64
	var lq, bF, eU, dd, eV, lr, cz, ls, eW, cb, eX, de, eY, lt, bG, eZ float64
	var df, e0, lu, e1, e2, e3, e4, e5, lv, e6, e7, cc, e8, dg, e9, fa float64
	var fb, cK, fc, fd, fe, lw, ff, fg, lx, fh, fi, cd, fj, dh, fk, fl float64
	var fm, ce, fn, di, fo, ly, lz, a2, bH, bI, bJ, bK, lA, lB, fp, fq float64
	var cf, fr, dj, fs, ft, fu, fv, fw, cg, fx, dk, fy, fz, fA, ch, fB float64
	var dl, fC, fD, fE, lC, lD, lE, bL, ci, cj, ck, cl, lF, a3, a4, a5 float64
	var a6, a7, lG, cm, fF, dm, fG, fH, fI, O, ah, ai, U, V, fJ, cn float64
	var fK, dn, fL, lH, bM, fM, do, fN, lI, fO, fP, fQ, fR, fS, fT, lJ float64
	var fU, fV, cL, fW, fX, lK, lL, fY, lM, lN, lO, lP, lQ, lR float64
	var fZ, cM, cN, aw, f0, f1, v, w, f2, lS, lT, lU, lV, lW, lX, lY int64
	var f3, lZ, dp, l6, l7, l8, l9, ma, mb, bN, mc, f4, f5, md, me, f6 int64
	var f7, mf, mg, f8, f9, mh, mi, ga, gb, mj, mk, gc, gd, ml, mm, ge int64
	var gf, mn, mo, gg, gh, mp, mq, gi, gj, mr, ms, gk, gl, mt, mu, gm int64
	var gn, mv, mw, mx, my, mz, mA, gp, gq, mB, mC, mD, mE, mF, mG, mH int64
	var mI, mJ, mK, mL, mM, mN, mO, gr, mP, mQ, mR, gs, mS, mT, mU, mV int64
	var gt, gu, mW, mX, mY, mZ, m0, m1, gv, gw, gx, gy, m2, m3, gz, gA int64
	var m4, m5, dq, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni int64
	var gB, gC, nj, nk, dr, nl, nm, nn, no, np, nq, ds, nr, ns, nt, nu int64
	var nv, nw, nx, ny, nz, gD, gE, nA, nB, nC, nD, nE, nF, gF, gG, nG int64
	var nH, gH, gI, gJ, gK, gL, gM, nI, nJ, dt, nK, nL, nM, nN, du, nO int64
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int64
	var n5, n6, n7, n8, n9, oa, gN, gO, ob, oc, dv, od, oe, of, og, oh int64
	var oi, dw, oj, ok, ol, om, on, oo, op, oq, or, gP, gQ, os, ot, ou int64
	var ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, dx, gR, gS, gT, oF, oG int64
	var oH, oI, gU, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, gV, gW int64
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, bO, bP, o6, o7 int64
	var gX, o8, o9, pa, pb, pc, pd, pe, pf, gY, gZ, cO, pg, ph, pi, pj int64
	var pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, g0, g1, pw, px int64
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, dy int64
	var pN, pO, pP, pQ, pR, dz, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, dA, p6, p7, p8, p9, qa, dB, qb, qc, qd, qe, qf int64
	var qg, qh, qi, qj, g2, g3, g4, g5, qk, ql, qm, qn, qo, qp, qq, qr int64
	var qs, qt, g6, g7, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF int64
	var qG, qH, qI, qJ, qK, g8, g9, qL, qM, qN, qO, qP, qQ, qR, qS, qT int64
	var qU, qV, qW, qX, qY, ha, qZ, q0, q1, q2, q3, q4, hb, aE, hc, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, dC, hd, re, rf, he, hf, co, cp int64
	var rg, aF, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru int64
	var rv, rw, rx, ry, rz, rA, a8, a9, rB, rC, rD, rE, rF, dD, rG, rH int64
	var rI, rJ, rK, rL, rM, rN, rO, hg, hh, rP, rQ, aj, ak, rR, rS, rT int64
	var rU, hi, rV, rW, rX, rY, rZ, hj, hk, r0, r1, r2, r3, dE, r4, r5 int64
	var r6, hl, hm, r7, r8, r9, sa, dF, sb, sc, sd, se, sf, hn, ho, sg int64
	var sh, si, sj, sk, sl, dG, sm, sn, so, hp, sp, sq, dH, hq, sr, ss int64
	var st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI int64
	var sJ, hr int64
	_, _, _, _, _, _, _, _, _, _, _, _ = hT, hY, i0, i2, i3, i9, jb, jG, jI, jJ, jO, jQ
	ax = 0
	cx = float64(0)
	fZ = 0
	hs = m.G0
	b = hs - 11696
	m.G0 = b
	cP = 33030144
	dI = -1
	p = ax
	k = ax
	h = ax
	f = ax
	g = ax
	x = ax
	d = ax
	e = ax
	y = ax
	H = ax
	i = ax
	aD = ax
	aG = ax
	ba = ax
	bb = ax
	bc = ax
	bk = cx
	bQ = ax
	bR = ax
	bS = ax
	b9 = cx
	cq = ax
	cr = ax
	cy = cx
	cs = ax
	cM = fZ
	cA = ax
	cB = ax
	cI = cx
	cC = ax
	cN = fZ
	cD = ax
	cE = ax
	cJ = cx
	cF = ax
	cG = ax
	cQ = ax
aa:
	switch dI + -1 {
	case 0:
		bT = aD
		bU = aG
		bD = ba
		bE = bb
		bV = bc
		bL = bk
		bW = bQ
		bX = bR
		bY = bS
		ci = b9
		bZ = cq
		b0 = cr
		cj = cy
		b1 = cs
		co = cM
		b2 = cA
		b3 = cB
		ck = cI
		b4 = cC
		cp = cN
		b5 = cD
		b6 = cE
		cl = cJ
		b7 = cF
		bh = cG
		ex = cQ
		goto w
	case 1:
		bm = x
		bn = aD
		bo = aG
		bg = ba
		bp = bb
		bq = bc
		a2 = bk
		br = bQ
		bs = bR
		bt = bS
		bH = b9
		bu = cq
		bv = cr
		bI = cy
		bw = cs
		bO = cM
		bx = cA
		by = cB
		bJ = cI
		bz = cC
		bP = cN
		bA = cD
		bB = cE
		bK = cJ
		bC = cF
		aH = cG
		ed = cQ
		goto x
	default:
	}
	if uint32(cP) <= uint32(b+5200) {
		goto y
	}
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ht-(b+5200)) < 131073 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cM
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cG
	Fn1427(m, b+5200)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
y:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aw
	hv = *(*int32)(unsafe.Add(a, _consts[73]))
	c = hv + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = -4615739258092021350
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(hw)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aw
	q = c + 4400
	r = c + 4392
	s = c + 4384
	t = c + 4376
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	f0 = base.I64_extend_i32_u(n)
	f1 = 255
	v = f0 & f1
	w = base.I64_extend_i32_u(l) & f1
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if f0&127 != 67 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	bd = base.I32_trunc_sat_f64_u(o)
	hx = *(*int32)(unsafe.Add(a, _consts[80]))
	if hx != bd {
		goto ab
	}
	hy = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = hy
ab:
	hz = *(*int32)(unsafe.Add(a, _consts[82]))
	if hz != bd {
		goto ac
	}
	hA = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = hA
ac:
	hB = *(*int32)(unsafe.Add(a, _consts[84]))
	if hB != bd {
		goto ad
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = hC
ad:
	hD = *(*int32)(unsafe.Add(a, _consts[86]))
	if hD != bd {
		goto ae
	}
	hE = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = hE
ae:
	hF = *(*int32)(unsafe.Add(a, _consts[88]))
	if hF != bd {
		goto af
	}
	hG = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = hG
af:
	hH = *(*int32)(unsafe.Add(a, _consts[90]))
	if hH != bd {
		goto ag
	}
	hI = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = hI
ag:
	hJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if hJ != bd {
		goto ah
	}
	hK = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = hK
ah:
	hL = *(*int32)(unsafe.Add(a, _consts[94]))
	if hL != bd {
		goto z
	}
	hM = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = hM
z:
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint8(hN)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))))
	hO = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = uint8(hO)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = int64(-9223372036854775807 - 1)
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bc
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	A = c + 4416
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	B = c + 4408
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	Fn3723(m, l1)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	hP = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = uint8(hP)
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = f2
	E = c + 4128
	F = c + 4120
	hQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hQ != 9 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	lS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lT
	Fn1996(m, b+5168, b+3304)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
aj:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	f3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f3
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lZ
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))))
	eR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(dJ) & 255
	I = b + 5128
	J = b + 5144
	K = b + 5176
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hT = base.B2i32(dp == 1)
	if dp == 1 {
		dL = l5
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	dK = b + 4864
	l6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = l7
	Fn1523(m, dK, b+3288)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dL = dK
ak:
	ca = *(*float64)(unsafe.Add(a, uint32(dL)))
	if base.F64_lt(base.F64_abs(ca), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	L = aG
	dM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
am:
	if dJ&255 == 1 {
		bF = eR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = l9
	Fn1523(m, b+4848, b+3272)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	lq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	bF = lq
an:
	if base.F64_lt(base.F64_abs(bF), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	dN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
	N = aD
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 2
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))))
	lr = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	dO = base.B2i32(hW != 1) | base.F64_ne(lr, base.F64_convert_i32_s(dN&dM))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(dO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ma = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = mb
	Fn3806(m, b+4832, b+3256, 86328, 1314368)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bN
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mc
	cz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if bN != 1 {
		goto aq
	}
	if base.F64_eq(cz, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(cz, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(cz, float64(15)) != 0 {
		goto c
	}
	if base.F64_ne(cz, float64(1)) != 0 {
		goto f
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qS
	Fn694(m, b+4624, l1, b+952, b+936, b+920)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qU
	Fn3806(m, b+5136, b+904, 147208, 1314440)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = qW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qY
	Fn3806(m, b+4608, b+888, 146056, 1314512)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ha
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qZ
	eo = base.I32_wrap_i64(ha)
	if eo != 33 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q1
	Fn1896(m, b+4592, b+872)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q3
	jC = Fn3786(m, b+856, 26696, 8)
	a = m.M
	fE = base.F64_convert_i32_s(jC)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = fE
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = q4
	hb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = hb
	lC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if base.F64_eq(lC, float64(0)) != 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = j
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aE
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))))
	lD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	q5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	q6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hc
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q5
	q8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	Fn488(m, b+4528, l1, b+840, b+824, b+808, b+792, b+776, b+760, b+744)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	rc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rd
	Fn3806(m, b+4512, b+728, 147224, 1314584)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hd
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(l3))) = hd
	if base.I32_wrap_i64(dC) != 7 {
		goto av
	}
	lE = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(lE) == 0 {
		aL = N
		aM = L
		aN = I
		aI = J
		aO = K
		a3 = j
		aP = D
		aQ = E
		aR = F
		a4 = G
		aS = z
		aT = A
		a5 = C
		aU = B
		a8 = v
		aV = n
		aW = q
		a6 = o
		aX = r
		a9 = w
		aY = l
		aZ = s
		a7 = u
		a0 = t
		a1 = c
		goto g
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	re = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rf
	Fn3806(m, b+4496, b+712, 147208, 1314656)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hf
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = he
	*(*int64)(unsafe.Add(a, uint32(l2))) = hf
	jG = 0
	ep = *(*int32)(unsafe.Add(a, _consts[123]))
	eq = ep + 1
	*(*int32)(unsafe.Add(a, _consts[123])) = eq
	jH = *(*int32)(unsafe.Add(a, _consts[124]))
	if ep < jH {
		eu = eq
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	jI = 0
	er = *(*int32)(unsafe.Add(a, _consts[123]))
	c4 = *(*int32)(unsafe.Add(a, _consts[124]))
	if er <= c4 {
		es = c4
		goto aw
	}
	c5 = c4
ax:
	if c5 != 0 {
		goto ay
	}
	cw = 8
az:
	if cw < er {
		c5 = cw
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = cw
	es = cw
aw:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[125]))
	et = Fn1423(m, jK, es*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[125])) = et
	if et != 0 {
		goto aA
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	hr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hr
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	m.G0 = b + 11696
	return
B:
	goto aB
a:
	kU = int32(m.ExcTag)
	sH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if kU == 0 {
		goto aC
	}
	m.ExcPending = 1
aD:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	rR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rS
	Fn3806(m, b+3392, b+344, 123240, 1317176)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rU
	hi = 37
	*(*int64)(unsafe.Add(a, uint32(ag))) = hi
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3376)))
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(eB) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	fJ = *(*float64)(unsafe.Add(a, uint32(P)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = hi
	rV = *(*int64)(unsafe.Add(a, uint32(W)))
	if rV != 1 {
		goto aE
	}
	eC = b + 5168
aF:
	cn = *(*float64)(unsafe.Add(a, uint32(eC)))
	if base.F64_lt(base.F64_abs(cn), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	ay = p
	eD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aH:
	if eB&255 == 1 {
		bM = fJ
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = rZ
	Fn1523(m, b+3360, b+312)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bM = lH
aI:
	if base.F64_lt(base.F64_abs(bM), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	eE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bM))
	az = k
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 2
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3424)))
	eF = 1
	lI = *(*float64)(unsafe.Add(a, uint32(P)+3416))
	eG = base.B2i32(j2 != eF) | base.F64_ne(lI, base.F64_convert_i32_s(eE&eD))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(eG)
	if eG != eF {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	fO = *(*float64)(unsafe.Add(a, uint32(T)))
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = hj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = fO
	hk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = hk
	if hj != hk {
		goto aM
	}
	eH = base.F64_ge(fO, float64(0))
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(eH)
aL:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dE
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r4
	if 1 < uint64(dE+-1) {
		goto aO
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto C
	}
h:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = dF
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = sb
	if 1 < uint64(dF+-1) {
		goto aP
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	fT = float64(0)
	if base.F64_gt(fS, fT)|base.F64_lt(fS, fT) == 1 {
		goto D
	}
i:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = dG
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = sm
	if 1 < uint64(dG+-1) {
		goto aQ
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	fX = float64(0)
	if base.F64_gt(fW, fX)|base.F64_lt(fW, fX) == 1 {
		goto E
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = V
	if uint32(cP) <= uint32(b+7360) {
		goto F
	}
	kK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kK-(b+7360)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	Fn1427(m, b+7360)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 0
	eL = ae & 255
	if eL != 1 {
		goto aR
	}
	if base.F64_ge(V, float64(0)) == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(T))) = V
	kM = 1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kM)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = U
	if uint32(cP) <= uint32(b+9440) {
		goto G
	}
	kP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kP-(b+9440)) < 131073 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	Fn1427(m, b+9440)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 0
	eM = ad & 255
	if eM != 1 {
		goto aS
	}
	if base.F64_ge(U, float64(0)) == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(R))) = U
	kR = 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(kR)
e:
	*(*int64)(unsafe.Add(a, uint32(W))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = O
	*(*float64)(unsafe.Add(a, uint32(ac))) = ai
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aa)
	if uint32(aa&255) < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	Fn3723(m, l1)
	a = m.M
aT:
	*(*int64)(unsafe.Add(a, uint32(W))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = O
	*(*float64)(unsafe.Add(a, uint32(Z))) = ah
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(X)
	if uint32(X&255) < 3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	Fn3723(m, l1)
	a = m.M
	goto B
g:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rC
	lG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(lG, float64(0)) != 0 {
		b8 = i
		goto aU
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if rD != 1 {
		goto aV
	}
	ey = b + 5184
aW:
	cm = *(*float64)(unsafe.Add(a, uint32(ey)))
	if base.F64_lt(base.F64_abs(cm), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	ez = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
	eA = i
aY:
	*(*int64)(unsafe.Add(a, uint32(aI))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(ez & 64)
	b8 = eA
aU:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dD
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rG
	if 1 < uint64(dD+-1) {
		goto aZ
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto H
	}
k:
	rL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	rN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rO
	Fn3806(m, b+4368, b+472, 5712, 1315088)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	rP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hg
	Fn68(m, b+4352, l1, b+456, b+440)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = b8
	au = aL
	av = aM
	af = aN
	ag = aI
	W = aO
	O = a3
	X = aP
	Y = aQ
	Z = aR
	ah = a4
	aa = aS
	ab = aT
	ai = a5
	ac = aU
	aj = a8
	ad = aV
	Q = aW
	U = a6
	R = aX
	ak = a9
	ae = aY
	S = aZ
	V = a7
	T = a0
	P = a1
	goto b
w:
	if ex != 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(bE))) = 37
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[139]))))
	*(*int64)(unsafe.Add(a, uint32(bD))) = rg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bL
	lF = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[140])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lF
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bL
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = co
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bh
	rh = *(*int64)(unsafe.Add(a, uint32(l4)))
	ri = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rh
	rl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	Fn488(m, b+4432, l1, b+632, b+616, b+600, b+584, b+568, b+552, b+536)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = jP + -1
	aL = bT
	aM = bU
	aN = bD
	aI = bE
	aO = bV
	a3 = bL
	aP = bW
	aQ = bX
	aR = bY
	a4 = ci
	aS = bZ
	aT = b0
	a5 = cj
	aU = b1
	a8 = co
	aV = b2
	aW = b3
	a6 = ck
	aX = b4
	a9 = cp
	aY = b5
	aZ = b6
	a7 = cl
	a0 = b7
	a1 = bh
	goto g
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qB
	Fn694(m, b+3520, l1, b+1208, b+1192, b+1176)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if qC != 1 {
		goto a2
	}
	el = b + 5184
a3:
	ch = *(*float64)(unsafe.Add(a, uint32(el)))
	if base.F64_lt(base.F64_abs(ch), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	em = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
	cv = h
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	en = em & 18874368
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(en)
	if en == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qG
	Fn514(m, b+3488, l1, b+1144)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
a6:
	qH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qK
	Fn3806(m, b+3472, b+1128, 5712, 1317032)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g8
	Fn68(m, b+3456, l1, b+1112, b+1096)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	al = cv
	am = f
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = qj
	Fn3806(m, b+3600, b+1384, 149152, 1316384)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = g3
	g4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = g4
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g2
	ek = Fn3804(m, b+1368, b+1352)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_s(ek)
	if ek == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qp
	Fn694(m, b+3568, l1, b+1336, b+1320, b+1304)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
a8:
	qq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qt
	Fn3806(m, b+3552, b+1288, 5712, 1316456)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g6
	Fn68(m, b+3536, l1, b+1272, b+1256)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = p4
	Fn694(m, b+3648, l1, b+1544, b+1528, b+1512)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = p5
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dA
	if 1 < uint64(dA+-1) {
		goto ba
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fw = float64(0)
	if base.F64_gt(fv, fw)|base.F64_lt(fv, fw) == 1 {
		goto I
	}
	aK = f
l:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dB
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qb
	if 1 < uint64(dB+-1) {
		goto bb
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fA = float64(0)
	if base.F64_gt(fz, fA)|base.F64_lt(fz, fA) == 1 {
		goto J
	}
	al = h
	am = aK
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pL
	Fn694(m, b+3696, l1, b+1704, b+1688, b+1672)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pM
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dy
	if 1 < uint64(dy+-1) {
		goto bd
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) == 1 {
		goto K
	}
	aJ = g
m:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dz
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pS
	if 1 < uint64(dz+-1) {
		goto be
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == 1 {
		goto L
	}
	al = h
	am = f
	an = aJ
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = pF
	Fn694(m, b+3712, l1, b+1784, b+1768, b+1752)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = c0
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
x:
	if ed != 0 {
		goto bf
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o7
	gX = 37
	*(*int64)(unsafe.Add(a, uint32(bg))) = gX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a2
	lA = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[147])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = lA
	o8 = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[148]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a2
	lB = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[149])))
	pd = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = pd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bt
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aH
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pf
	Fn3806(m, b+3792, b+1912, 172256, 1316240)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gZ
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bt
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aH
	pg = *(*int64)(unsafe.Add(a, uint32(l4)))
	ph = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pg
	pk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cO
	Fn488(m, b+3760, l1, b+1896, b+1880, b+1864, b+1848, b+1832, b+1816, b+1800)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = ja + -1
	al = h
	am = f
	an = g
	ao = bm
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = bn
	av = bo
	af = bg
	ag = bp
	W = bq
	O = a2
	X = br
	Y = bs
	Z = bt
	ah = bH
	aa = bu
	ab = bv
	ai = bI
	ac = bw
	aj = bO
	ad = bx
	Q = by
	U = bJ
	R = bz
	ak = bP
	ae = bA
	S = bB
	V = bK
	T = bC
	P = aH
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	lU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lV
	Fn3806(m, b+4880, b+3320, 48512, 1314296)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = lX
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(ca)&9223372036854775807 {
		cR = 0
		goto bg
	}
	eS = float64(4.294967296e+09)
	dc = base.F64_copysign(base.F64_sub(ca, base.F64_mul(base.F64_trunc(base.F64_mul(ca, float64(2.3283064365386963e-10))), eS)), ca)
	if base.F64_lt(dc, float64(0)) != 0 {
		goto bh
	}
	eT = dc
bi:
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eT))
bg:
	L = cR
	dM = cR
	goto am
bh:
	eT = base.F64_add(dc, eS)
	goto bi
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(bF)&9223372036854775807 {
		cS = 0
		goto bj
	}
	eU = float64(4.294967296e+09)
	dd = base.F64_copysign(base.F64_sub(bF, base.F64_mul(base.F64_trunc(base.F64_mul(bF, float64(2.3283064365386963e-10))), eU)), bF)
	if base.F64_lt(dd, float64(0)) != 0 {
		goto bk
	}
	eV = dd
bl:
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eV))
bj:
	dN = cS
	N = cS
	goto ap
bk:
	eV = base.F64_add(dd, eU)
	goto bl
bm:
	if dO == 0 {
		c0 = x
		goto M
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if ou != 1 {
		goto bn
	}
	d2 = b + 5184
bo:
	ce = *(*float64)(unsafe.Add(a, uint32(d2)))
	if base.F64_lt(base.F64_abs(ce), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	d3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
	aC = x
bq:
	if d3&4 == 0 {
		c0 = aC
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	Fn64(m, b+5184, l1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = oC
	Fn694(m, b+3888, l1, b+2232, b+2216, b+2200)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = oE
	Fn3806(m, b+3872, b+2184, 147208, 1316024)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dx
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dx
	if base.I32_wrap_i64(dx) != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	Fn3694(m, 42, 85048)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = nF
	Fn3806(m, b+4080, b+2696, 147208, 1315664)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = nH
	Fn3806(m, b+4064, b+2680, 149152, 1315736)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gI
	gJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = gJ
	gK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gH
	iy = Fn3804(m, b+2664, b+2648)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	if iy != 0 {
		goto bt
	}
	cK = float64(1)
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cK
	fc = float64(0)
	if base.F64_gt(cK, fc)|base.F64_lt(cK, fc) != 0 {
		goto bv
	}
	gL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = gL
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gM
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = nJ
	iz = Fn3804(m, b+2632, b+2616)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_s(iz)
bv:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dt
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = nK
	if 1 < uint64(dt+-1) {
		goto bw
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	fe = float64(0)
	if base.F64_gt(fd, fe)|base.F64_lt(fd, fe) != 1 {
		goto n
	}
N:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = du
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = nO
	if 1 < uint64(du+-1) {
		goto bx
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) != 1 {
		goto o
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = n8
	Fn694(m, b+4000, l1, b+2472, b+2456, b+2440)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oa
	lx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(lx, float64(0)) != 0 {
		goto by
	}
	gN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = gN
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = gO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gO
	ob = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = oc
	iH = Fn3804(m, b+2424, b+2408)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_s(iH)
by:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dv
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = od
	if 1 < uint64(dv+-1) {
		goto bz
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) == 1 {
		goto P
	}
	bf = d
p:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dw
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oj
	if 1 < uint64(dw+-1) {
		goto bA
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto Q
	}
q:
	oo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = op
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = or
	Fn3806(m, b+3936, b+2328, 5712, 1315952)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	os = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gP
	Fn68(m, b+3920, l1, b+2312, b+2296)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = bf
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = nD
	Fn506(m, b+4096, l1, b+2744)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = m1
	Fn3806(m, b+4256, b+3096, 86328, 1315160)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gw
	gx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = gx
	gy = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gv
	dV = Fn3804(m, b+3080, b+3064)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	if dV != 0 {
		goto bC
	}
	e2 = float64(1)
bD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = e2
	if dV != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	m2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = m3
	Fn3806(m, b+5104, b+3048, 86328, 1315232)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = gz
	gA = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gA
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = m5
	ik = Fn3804(m, b+3032, b+3016)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	if ik != 0 {
		goto bF
	}
	e3 = float64(1)
bG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = e3
bE:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dq
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = m6
	if 1 < uint64(dq+-1) {
		goto bH
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) != 1 {
		goto s
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ng
	Fn694(m, b+4192, l1, b+2968, b+2952, b+2936)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ni
	lv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(lv, float64(0)) != 0 {
		goto bI
	}
	gB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = gB
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gC
	nj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = nk
	io = Fn3804(m, b+2920, b+2904)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_s(io)
bI:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dr
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nl
	if 1 < uint64(dr+-1) {
		goto bJ
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto S
	}
	be = e
t:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ds
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = nr
	if 1 < uint64(ds+-1) {
		goto bK
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) == 1 {
		goto T
	}
u:
	nw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ny = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nz
	Fn3806(m, b+4128, b+2824, 5712, 1315592)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gD
	Fn68(m, b+4112, l1, b+2808, b+2792)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = d
	aq = be
	ar = aA
	as = aB
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
bL:
	gs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = j
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))))
	eW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(dP) & 255
	if dp == 1 {
		dR = l5
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	dQ = b + 4320
	mS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = mT
	Fn1523(m, dQ, b+3208)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dR = dQ
bM:
	cb = *(*float64)(unsafe.Add(a, uint32(dR)))
	if base.F64_lt(base.F64_abs(cb), float64(9.223372036854776e+18)) == 0 {
		goto bN
	}
	bl = H
	dS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
bO:
	if dP&255 == 1 {
		bG = eW
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mV
	Fn1523(m, b+4304, b+3192)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	lt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	bG = lt
bP:
	if base.F64_lt(base.F64_abs(bG), float64(9.223372036854776e+18)) == 0 {
		goto bQ
	}
	dT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
	ct = y
bR:
	gt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = gt
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = gu
	lu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = lu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_s(dT & dS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gt
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gu
	dU = Fn3804(m, b+3176, b+3160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 2
	if dU != 0 {
		goto bS
	}
	e1 = float64(1)
bT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = e1
	if dU != 0 {
		aA = ct
		aB = bl
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = mZ
	Fn513(m, b+4272, l1, b+3144)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	aA = ct
	aB = bl
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mO
	Fn694(m, b+4656, l1, b+424, b+408, b+392)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = j
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gr
	ls = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gr
	Fn66(m, b+4640, l1, b+376, b+360)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
f:
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = f4
	f5 = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = f4
	hZ = Fn3804(m, b+3240, b+3224)
	a = m.M
	if hZ != 0 {
		goto bL
	}
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = f6
	f7 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f6
	h0 = Fn3804(m, b+3128, b+3112)
	a = m.M
	if h0 != 0 {
		aA = y
		aB = H
		goto r
	}
	f8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = f8
	f9 = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f8
	h1 = Fn3804(m, b+2776, b+2760)
	a = m.M
	if h1 != 0 {
		goto bB
	}
	ga = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ga
	gb = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ga
	h2 = Fn3804(m, b+2728, b+2712)
	a = m.M
	if h2 != 0 {
		goto bs
	}
	gc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = gc
	gd = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gc
	h3 = Fn3804(m, b+2280, b+2264)
	a = m.M
	if h3 != 0 {
		goto bm
	}
	ge = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ge
	gf = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ge
	h4 = Fn3804(m, b+1736, b+1720)
	a = m.M
	if h4 != 0 {
		goto bc
	}
	gg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = gg
	gh = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gg
	h5 = Fn3804(m, b+1576, b+1560)
	a = m.M
	if h5 != 0 {
		goto a9
	}
	gi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = gi
	gj = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gi
	h6 = Fn3804(m, b+1416, b+1400)
	a = m.M
	if h6 != 0 {
		goto a7
	}
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = gk
	gl = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gk
	h7 = Fn3804(m, b+1240, b+1224)
	a = m.M
	if h7 != 0 {
		goto a1
	}
	gm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = gm
	gn = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gm
	h8 = Fn3804(m, b+1080, b+1064)
	a = m.M
	if h8 == 0 {
		goto bU
	}
	mx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = my
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mA
	Fn3806(m, b+3440, b+1048, 5712, 1317104)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gp
	Fn68(m, b+3424, l1, b+1032, b+1016)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mI
	Fn694(m, b+3408, l1, b+1000, b+984, b+968)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
aq:
	cH = base.I32_trunc_sat_f64_u(cz)
	hY = base.B2i32(base.I32_wrap_i64(bN) != 1)
	if base.I32_wrap_i64(bN) != 1 {
		goto bV
	}
	if cH == 0 {
		goto c
	}
bV:
	if base.I32_wrap_i64(bN) != 1 {
		goto bW
	}
	if cH == 11 {
		goto c
	}
bW:
	if base.I32_wrap_i64(bN) != 1 {
		goto bX
	}
	if cH == 15 {
		goto c
	}
bX:
	if base.I32_wrap_i64(bN) != 1 {
		goto f
	}
	if cH == 1 {
		goto ar
	}
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(cb)&9223372036854775807 {
		cT = 0
		goto bY
	}
	eX = float64(4.294967296e+09)
	de = base.F64_copysign(base.F64_sub(cb, base.F64_mul(base.F64_trunc(base.F64_mul(cb, float64(2.3283064365386963e-10))), eX)), cb)
	if base.F64_lt(de, float64(0)) != 0 {
		goto bZ
	}
	eY = de
b0:
	cT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eY))
bY:
	bl = cT
	dS = cT
	goto bO
bZ:
	eY = base.F64_add(de, eX)
	goto b0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(bG)&9223372036854775807 {
		cU = 0
		goto b1
	}
	eZ = float64(4.294967296e+09)
	df = base.F64_copysign(base.F64_sub(bG, base.F64_mul(base.F64_trunc(base.F64_mul(bG, float64(2.3283064365386963e-10))), eZ)), bG)
	if base.F64_lt(df, float64(0)) != 0 {
		goto b2
	}
	e0 = df
b3:
	cU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e0))
b1:
	dT = cU
	ct = cU
	goto bR
b2:
	e0 = base.F64_add(df, eZ)
	goto b3
bS:
	e1 = float64(0)
	goto bT
bC:
	e2 = float64(0)
	goto bD
bF:
	e3 = float64(0)
	goto bG
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	m9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = na
	Fn506(m, b+4208, l1, b+2984)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto R
bH:
	if dq == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = m8
	il = Fn3680(m, b+3000)
	a = m.M
	if il != 0 {
		goto R
	}
	goto s
S:
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if no != 1 {
		goto b4
	}
	dW = b + 5184
b5:
	cc = *(*float64)(unsafe.Add(a, uint32(dW)))
	if base.F64_lt(base.F64_abs(cc), float64(9.223372036854776e+18)) == 0 {
		goto b6
	}
	dX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
	dY = e
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(dX & 4)
	be = dY
	goto t
bJ:
	if dr == 0 {
		be = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nn
	ip = Fn3680(m, b+2888)
	a = m.M
	if ip == 0 {
		be = e
		goto t
	}
	goto S
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = nq
	Fn1523(m, b+4160, b+2872)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	dW = b + 4160
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(cc)&9223372036854775807 {
		cV = 0
		goto b8
	}
	e8 = float64(4.294967296e+09)
	dg = base.F64_copysign(base.F64_sub(cc, base.F64_mul(base.F64_trunc(base.F64_mul(cc, float64(2.3283064365386963e-10))), e8)), cc)
	if base.F64_lt(dg, float64(0)) != 0 {
		goto b9
	}
	e9 = dg
ca:
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
b8:
	dX = cV
	dY = cV
	goto b7
b9:
	e9 = base.F64_add(dg, e8)
	goto ca
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = nv
	Fn510(m, b+4144, l1, b+2840)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto u
bK:
	if ds == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nt
	ir = Fn3680(m, b+2856)
	a = m.M
	if ir == 0 {
		goto u
	}
	goto T
bt:
	cK = float64(0)
	goto bu
n:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = j
	nN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))))
	lw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = nN
	goto N
bw:
	if dt == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = nM
	iA = Fn3680(m, b+2600)
	a = m.M
	if iA != 0 {
		goto N
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = nS
	Fn3806(m, b+5072, b+2568, 156784, 1315808)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nU
	Fn335(m, b+5024, b+2552)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = nW
	Fn3806(m, b+5008, b+2536, 86568, 1315880)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = n2
	Fn835(m, b+4016, b+2520, b+2504, b+2488)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto O
bx:
	if du == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = nQ
	iB = Fn3680(m, b+2584)
	a = m.M
	if iB != 0 {
		goto O
	}
	goto o
P:
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if og != 1 {
		goto cb
	}
	dZ = b + 5184
cc:
	cd = *(*float64)(unsafe.Add(a, uint32(dZ)))
	if base.F64_lt(base.F64_abs(cd), float64(9.223372036854776e+18)) == 0 {
		goto cd
	}
	d0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
	d1 = d
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(d0 & 4)
	bf = d1
	goto p
bz:
	if dv == 0 {
		bf = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = of
	iI = Fn3680(m, b+2392)
	a = m.M
	if iI == 0 {
		bf = d
		goto p
	}
	goto P
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = oi
	Fn1523(m, b+3968, b+2376)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	dZ = b + 3968
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(cd)&9223372036854775807 {
		cW = 0
		goto cf
	}
	fj = float64(4.294967296e+09)
	dh = base.F64_copysign(base.F64_sub(cd, base.F64_mul(base.F64_trunc(base.F64_mul(cd, float64(2.3283064365386963e-10))), fj)), cd)
	if base.F64_lt(dh, float64(0)) != 0 {
		goto cg
	}
	fk = dh
ch:
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fk))
cf:
	d0 = cW
	d1 = cW
	goto ce
cg:
	fk = base.F64_add(dh, fj)
	goto ch
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	om = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = on
	Fn510(m, b+3952, l1, b+2344)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto q
bA:
	if dw == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ol
	iK = Fn3680(m, b+2360)
	a = m.M
	if iK == 0 {
		goto q
	}
	goto Q
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ow
	Fn1523(m, b+3904, b+2248)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	d2 = b + 3904
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(ce)&9223372036854775807 {
		cX = 0
		goto ci
	}
	fn = float64(4.294967296e+09)
	di = base.F64_copysign(base.F64_sub(ce, base.F64_mul(base.F64_trunc(base.F64_mul(ce, float64(2.3283064365386963e-10))), fn)), ce)
	if base.F64_lt(di, float64(0)) != 0 {
		goto cj
	}
	fo = di
ck:
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fo))
ci:
	d3 = cX
	aC = cX
	goto bq
cj:
	fo = base.F64_add(di, fn)
	goto ck
br:
	gS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = gS
	gT = 4685158683930263552
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gS
	Fn2160(m, b+4992, b+2168, b+2152, -861872645, 1316096)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = oI
	Fn817(m, b+4960, l1, b+2136)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	d4 = base.I32_wrap_i64(gU)
	switch d4 + -58 {
	case 0, 9:
		goto cl
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto U
	default:
	}
	if d4 != 195 {
		goto U
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = oM
	Fn1990(m, b+4944, b+2120, b+2104)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
V:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if iX != 58 {
		goto cm
	}
	gV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = gV
	gW = 4685158683930263552
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = oX
	Fn1983(m, b+4928, b+2024, b+2008, -861872645, b+1992, 1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
cn:
	i0 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[123]))
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, _consts[123])) = d6
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = o5
	i1 = *(*int32)(unsafe.Add(a, _consts[124]))
	if d5 < i1 {
		ea = d6
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	i2 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[123]))
	cY = *(*int32)(unsafe.Add(a, _consts[124]))
	if d7 <= cY {
		d8 = cY
		goto co
	}
	cZ = cY
cp:
	if cZ != 0 {
		goto cq
	}
	cu = 8
cr:
	if cu < d7 {
		cZ = cu
		goto cp
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = cu
	d8 = cu
co:
	i3 = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[125]))
	d9 = Fn1423(m, i4, d8*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[125])) = d9
	if d9 != 0 {
		goto cs
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if gU != 1 {
		goto ct
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if oN == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 1
		ly = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
		lz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_add(ly, lz)
		goto V
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = oR
	Fn1974(m, b+3840, b+2088, b+2072)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = oT
	goto V
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = o1
	Fn1559(m, b+3808, b+2056, 172256, b+2040, 1316168, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = o3
	goto cn
W:
	i6 = *(*int32)(unsafe.Add(a, _consts[125]))
	eb = i6 + ea*164 + -164
	ec = b + 3340
	if ec == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	bm = aC
	bn = N
	bo = L
	bg = I
	bp = J
	bq = K
	a2 = j
	br = D
	bs = E
	bt = F
	bH = G
	bu = z
	bv = A
	bI = C
	bw = B
	bO = v
	bx = n
	by = q
	bJ = o
	bz = r
	bP = w
	bA = l
	bB = s
	bK = u
	bC = t
	aH = c
	ed = 0
	goto x
cs:
	i5 = *(*int32)(unsafe.Add(a, _consts[123]))
	ea = i5
	goto W
cq:
	cu = cZ << 1
	goto cr
cu:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	jb = 0
	jc = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = jc + -1
	pq = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = pq
	pr = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bt
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aH
	pu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pv
	Fn3806(m, b+3744, b+1976, 5712, 1316312)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bt
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aH
	pw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g0
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pz
	Fn1376(m, b+3728, l1, b+1960, b+1944, b+1928)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	al = h
	am = f
	an = g
	ao = bm
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = bn
	av = bo
	af = bg
	ag = bp
	W = bq
	O = a2
	X = br
	Y = bs
	Z = bt
	ah = bH
	aa = bu
	ab = bv
	ai = bI
	ac = bw
	aj = bO
	ad = bx
	Q = by
	U = bJ
	R = bz
	ak = bP
	ae = bA
	S = bB
	V = bK
	T = bC
	P = aH
	goto b
K:
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if pP != 1 {
		goto cv
	}
	ee = b + 5184
cw:
	cf = *(*float64)(unsafe.Add(a, uint32(ee)))
	if base.F64_lt(base.F64_abs(cf), float64(9.223372036854776e+18)) == 0 {
		goto cx
	}
	ef = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
	eg = g
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(ef & 4)
	aJ = eg
	goto m
bd:
	if dy == 0 {
		aJ = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = pO
	jh = Fn3680(m, b+1656)
	a = m.M
	if jh == 0 {
		aJ = g
		goto m
	}
	goto K
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = pR
	Fn1523(m, b+3680, b+1640)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	ee = b + 3680
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(cf)&9223372036854775807 {
		c1 = 0
		goto cz
	}
	fr = float64(4.294967296e+09)
	dj = base.F64_copysign(base.F64_sub(cf, base.F64_mul(base.F64_trunc(base.F64_mul(cf, float64(2.3283064365386963e-10))), fr)), cf)
	if base.F64_lt(dj, float64(0)) != 0 {
		goto cA
	}
	fs = dj
cB:
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fs))
cz:
	ef = c1
	eg = c1
	goto cy
cA:
	fs = base.F64_add(dj, fr)
	goto cB
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = pY
	Fn518(m, b+3664, l1, b+1608, b+1592)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	al = h
	am = f
	an = aJ
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
be:
	if dz == 0 {
		al = h
		am = f
		an = aJ
		ao = x
		ap = d
		aq = e
		ar = y
		as = H
		at = i
		au = N
		av = L
		af = I
		ag = J
		W = K
		O = j
		X = D
		Y = E
		Z = F
		ah = G
		aa = z
		ab = A
		ai = C
		ac = B
		aj = v
		ad = n
		Q = q
		U = o
		R = r
		ak = w
		ae = l
		S = s
		V = u
		T = t
		P = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = pU
	jj = Fn3680(m, b+1624)
	a = m.M
	if jj == 0 {
		al = h
		am = f
		an = aJ
		ao = x
		ap = d
		aq = e
		ar = y
		as = H
		at = i
		au = N
		av = L
		af = I
		ag = J
		W = K
		O = j
		X = D
		Y = E
		Z = F
		ah = G
		aa = z
		ab = A
		ai = C
		ac = B
		aj = v
		ad = n
		Q = q
		U = o
		R = r
		ak = w
		ae = l
		S = s
		V = u
		T = t
		P = c
		goto b
	}
	goto L
I:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if p8 != 1 {
		goto cC
	}
	eh = b + 5184
cD:
	cg = *(*float64)(unsafe.Add(a, uint32(eh)))
	if base.F64_lt(base.F64_abs(cg), float64(9.223372036854776e+18)) == 0 {
		goto cE
	}
	ei = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
	ej = f
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(ei & 4)
	aK = ej
	goto l
ba:
	if dA == 0 {
		aK = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = p7
	jm = Fn3680(m, b+1496)
	a = m.M
	if jm == 0 {
		aK = f
		goto l
	}
	goto I
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qa
	Fn1523(m, b+3632, b+1480)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	eh = b + 3632
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(cg)&9223372036854775807 {
		c2 = 0
		goto cG
	}
	fx = float64(4.294967296e+09)
	dk = base.F64_copysign(base.F64_sub(cg, base.F64_mul(base.F64_trunc(base.F64_mul(cg, float64(2.3283064365386963e-10))), fx)), cg)
	if base.F64_lt(dk, float64(0)) != 0 {
		goto cH
	}
	fy = dk
cI:
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fy))
cG:
	ei = c2
	ej = c2
	goto cF
cH:
	fy = base.F64_add(dk, fx)
	goto cI
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = qh
	Fn519(m, b+3616, l1, b+1448, b+1432)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	al = h
	am = aK
	an = g
	ao = x
	ap = d
	aq = e
	ar = y
	as = H
	at = i
	au = N
	av = L
	af = I
	ag = J
	W = K
	O = j
	X = D
	Y = E
	Z = F
	ah = G
	aa = z
	ab = A
	ai = C
	ac = B
	aj = v
	ad = n
	Q = q
	U = o
	R = r
	ak = w
	ae = l
	S = s
	V = u
	T = t
	P = c
	goto b
bb:
	if dB == 0 {
		al = h
		am = aK
		an = g
		ao = x
		ap = d
		aq = e
		ar = y
		as = H
		at = i
		au = N
		av = L
		af = I
		ag = J
		W = K
		O = j
		X = D
		Y = E
		Z = F
		ah = G
		aa = z
		ab = A
		ai = C
		ac = B
		aj = v
		ad = n
		Q = q
		U = o
		R = r
		ak = w
		ae = l
		S = s
		V = u
		T = t
		P = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = qd
	jo = Fn3680(m, b+1464)
	a = m.M
	if jo == 0 {
		al = h
		am = aK
		an = g
		ao = x
		ap = d
		aq = e
		ar = y
		as = H
		at = i
		au = N
		av = L
		af = I
		ag = J
		W = K
		O = j
		X = D
		Y = E
		Z = F
		ah = G
		aa = z
		ab = A
		ai = C
		ac = B
		aj = v
		ad = n
		Q = q
		U = o
		R = r
		ak = w
		ae = l
		S = s
		V = u
		T = t
		P = c
		goto b
	}
	goto J
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qE
	Fn1523(m, b+3504, b+1160)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	el = b + 3504
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(ch)&9223372036854775807 {
		c3 = 0
		goto cJ
	}
	fB = float64(4.294967296e+09)
	dl = base.F64_copysign(base.F64_sub(ch, base.F64_mul(base.F64_trunc(base.F64_mul(ch, float64(2.3283064365386963e-10))), fB)), ch)
	if base.F64_lt(dl, float64(0)) != 0 {
		goto cK
	}
	fC = dl
cL:
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fC))
cJ:
	em = c3
	cv = c3
	goto a5
cK:
	fC = base.F64_add(dl, fB)
	goto cL
as:
	if eo == 6 {
		goto cM
	}
	fD = float64(0)
cN:
	fE = fD
	goto at
cM:
	fD = float64(1)
	goto cN
A:
	jM = *(*int32)(unsafe.Add(a, _consts[125]))
	ev = jM + eu*164 + -164
	ew = b + 3340
	if ew == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	bT = N
	bU = L
	bD = I
	bE = J
	bV = K
	bL = j
	bW = D
	bX = E
	bY = F
	ci = G
	bZ = z
	b0 = A
	cj = C
	b1 = B
	co = v
	b2 = n
	b3 = q
	ck = o
	b4 = r
	cp = w
	b5 = l
	b6 = s
	cl = u
	b7 = t
	bh = c
	ex = 0
	goto w
aA:
	jL = *(*int32)(unsafe.Add(a, _consts[123]))
	eu = jL
	goto A
ay:
	cw = c5 << 1
	goto az
cO:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = jR + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	rp = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rp
	rq = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bL
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = co
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bh
	rt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ru
	Fn3806(m, b+5120, b+696, 5712, 1315016)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bL
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = co
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bh
	rv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rA
	Fn1376(m, b+4416, l1, b+680, b+664, b+648)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	aL = bT
	aM = bU
	aN = bD
	aI = bE
	aO = bV
	a3 = bL
	aP = bW
	aQ = bX
	aR = bY
	a4 = ci
	aS = bZ
	aT = b0
	a5 = cj
	aU = b1
	a8 = co
	aV = b2
	aW = b3
	a6 = ck
	aX = b4
	a9 = cp
	aY = b5
	aZ = b6
	a7 = cl
	a0 = b7
	a1 = bh
	goto g
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rF
	Fn1523(m, b+4400, b+520)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	ey = b + 4400
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	if 9218868437227405311 < base.I64_reinterpret_f64(cm)&9223372036854775807 {
		c6 = 0
		goto cP
	}
	fF = float64(4.294967296e+09)
	dm = base.F64_copysign(base.F64_sub(cm, base.F64_mul(base.F64_trunc(base.F64_mul(cm, float64(2.3283064365386963e-10))), fF)), cm)
	if base.F64_lt(dm, float64(0)) != 0 {
		goto cQ
	}
	fG = dm
cR:
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fG))
cP:
	ez = c6
	eA = c6
	goto aY
cQ:
	fG = base.F64_add(dm, fF)
	goto cR
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	rJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rK
	Fn502(m, b+4384, l1, b+488)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto k
aZ:
	if dD == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rI
	jV = Fn3680(m, b+504)
	a = m.M
	if jV == 0 {
		goto k
	}
	goto H
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = rX
	Fn1523(m, b+3376, b+328)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	eC = b + 3376
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	if 9218868437227405311 < base.I64_reinterpret_f64(cn)&9223372036854775807 {
		c7 = 0
		goto cS
	}
	fK = float64(4.294967296e+09)
	dn = base.F64_copysign(base.F64_sub(cn, base.F64_mul(base.F64_trunc(base.F64_mul(cn, float64(2.3283064365386963e-10))), fK)), cn)
	if base.F64_lt(dn, float64(0)) != 0 {
		goto cT
	}
	fL = dn
cU:
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fL))
cS:
	ay = c7
	eD = c7
	goto aH
cT:
	fL = base.F64_add(dn, fK)
	goto cU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	if 9218868437227405311 < base.I64_reinterpret_f64(bM)&9223372036854775807 {
		c8 = 0
		goto cV
	}
	fM = float64(4.294967296e+09)
	do = base.F64_copysign(base.F64_sub(bM, base.F64_mul(base.F64_trunc(base.F64_mul(bM, float64(2.3283064365386963e-10))), fM)), bM)
	if base.F64_lt(do, float64(0)) != 0 {
		goto cW
	}
	fN = do
cX:
	c8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fN))
cV:
	eE = c8
	az = c8
	goto aK
cW:
	fN = base.F64_add(do, fM)
	goto cX
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r3
	j3 = Fn3800(m, b+296, b+280)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	eH = base.B2i32(j3 < 1)
	goto aN
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = O
	fR = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[195])))
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[138]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = hl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = fR
	hm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = hm
	if hl != hm {
		goto cY
	}
	eI = base.F64_ge(fR, float64(0))
cZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(eI)
	goto h
aO:
	if dE == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r6
	j5 = Fn3680(m, b+264)
	a = m.M
	if j5 == 0 {
		goto h
	}
	goto C
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sa
	j6 = Fn3800(m, b+248, b+232)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eI = base.B2i32(j6 < 1)
	goto cZ
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = O
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	lJ = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.I64_extend_i32_u(c9) & 255
	if 1 < uint32((c9+-1)&255) {
		goto c0
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	fV = float64(0)
	if base.F64_gt(fU, fV)|base.F64_lt(fU, fV) != 1 {
		goto v
	}
X:
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = sl
	goto i
aP:
	if dF == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sd
	j8 = Fn3680(m, b+216)
	a = m.M
	if j8 == 0 {
		goto i
	}
	goto D
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = O
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	hn = base.I64_extend_i32_u(eJ)
	ho = hn & 255
	cL = *(*float64)(unsafe.Add(a, uint32(R)))
	if hn&127 != 67 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	bi = base.I32_trunc_sat_f64_u(cL)
	ka = *(*int32)(unsafe.Add(a, _consts[80]))
	if ka != bi {
		goto c2
	}
	kb = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = kb
c2:
	kc = *(*int32)(unsafe.Add(a, _consts[82]))
	if kc != bi {
		goto c3
	}
	kd = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = kd
c3:
	ke = *(*int32)(unsafe.Add(a, _consts[84]))
	if ke != bi {
		goto c4
	}
	kf = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = kf
c4:
	kg = *(*int32)(unsafe.Add(a, _consts[86]))
	if kg != bi {
		goto c5
	}
	kh = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = kh
c5:
	ki = *(*int32)(unsafe.Add(a, _consts[88]))
	if ki != bi {
		goto c6
	}
	kj = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = kj
c6:
	kk = *(*int32)(unsafe.Add(a, _consts[90]))
	if kk != bi {
		goto c7
	}
	kl = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = kl
c7:
	km = *(*int32)(unsafe.Add(a, _consts[92]))
	if km != bi {
		goto c8
	}
	kn = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = kn
c8:
	ko = *(*int32)(unsafe.Add(a, _consts[94]))
	if ko != bi {
		goto c9
	}
	kp = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = kp
c9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ho
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = cL
da:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sj
	kq = Fn3800(m, b+184, b+168)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	eK = base.B2i32(kq == -1)
db:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_convert_i32_u(eK)
	goto X
c0:
	if c9&255 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sf
	j9 = Fn3680(m, b+200)
	a = m.M
	if j9 != 0 {
		goto X
	}
	goto v
c1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ho
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = cL
	if eJ&255 != 1 {
		goto da
	}
	eK = base.F64_gt(cL, float64(0.05))
	goto db
E:
	hp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = O
	sp = int64(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = sp
	lK = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = lK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = O
	lL = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[195])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = lL
	sq = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[138]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sq
	fY = *(*float64)(unsafe.Add(a, uint32(R)))
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dH&127 != 67 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	bj = base.I32_trunc_sat_f64_u(fY)
	kt = *(*int32)(unsafe.Add(a, _consts[80]))
	if kt != bj {
		goto dc
	}
	ku = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = ku
dc:
	kv = *(*int32)(unsafe.Add(a, _consts[82]))
	if kv != bj {
		goto dd
	}
	kw = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = kw
dd:
	kx = *(*int32)(unsafe.Add(a, _consts[84]))
	if kx != bj {
		goto de
	}
	ky = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ky
de:
	kz = *(*int32)(unsafe.Add(a, _consts[86]))
	if kz != bj {
		goto df
	}
	kA = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = kA
df:
	kB = *(*int32)(unsafe.Add(a, _consts[88]))
	if kB != bj {
		goto dg
	}
	kC = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = kC
dg:
	kD = *(*int32)(unsafe.Add(a, _consts[90]))
	if kD != bj {
		goto dh
	}
	kE = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = kE
dh:
	kF = *(*int32)(unsafe.Add(a, _consts[92]))
	if kF != bj {
		goto di
	}
	kG = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = kG
di:
	kH = *(*int32)(unsafe.Add(a, _consts[94]))
	if kH != bj {
		goto Y
	}
	kI = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = kI
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = dH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = fY
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hq
	lM = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	sr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	Fn362(m, b+3344, l1, b+136, b+120, b+104, b+88, b+72)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto j
aQ:
	if dG == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = so
	ks = Fn3680(m, b+152)
	a = m.M
	if ks == 0 {
		goto j
	}
	goto E
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sC
	kN = Fn3800(m, b+56, b+40)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if 0 < kN {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(T))) = V
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ae)
	if uint32(eL) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	Fn3723(m, l1)
	a = m.M
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sG
	kS = Fn3800(m, b+24, b+8)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if 0 < kS {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(R))) = U
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ad)
	if uint32(eM) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	Fn3723(m, l1)
	a = m.M
	goto e
aC:
	eN = int32(sH)
	m.G0 = b
	eO = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	da = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = b + 3340
	eQ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if eQ == 0 {
		goto Z
	}
	if eP == 0 {
		goto Z
	}
	kV = *(*int32)(unsafe.Add(a, uint32(da)))
	if kV == eP {
		goto dj
	}
	db = 0
dk:
	if db != 0 {
		kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		lN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))))
		sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		lO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))))
		sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		lP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		k4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		k5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))))
		k6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		lQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
		lR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		k9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		la = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		lb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		ld = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		le = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		lf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		lo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		dI = db
		p = ln
		k = lo
		h = lm
		f = ll
		g = lk
		x = lj
		d = li
		e = lh
		y = lg
		H = lf
		i = le
		aD = ld
		aG = lc
		ba = lb
		bb = la
		bc = k9
		bk = lR
		bQ = k8
		bR = k7
		bS = k6
		b9 = lQ
		cq = k5
		cr = k4
		cy = lP
		cs = k3
		cM = sJ
		cA = k2
		cB = k1
		cI = lO
		cC = k0
		cN = sI
		cD = kZ
		cE = kY
		cJ = lN
		cF = kX
		cG = kW
		cQ = eO
		goto aa
	}
	Fn21(m, da, eO)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	db = eQ
	goto dk
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bd, a, be, bf, bg, bh, bi, p, bj, bk, A, bl, bm, bn, bo, bp int32
	var bq, B, C, br, bs, D, E, F, G, bt, H, bu, bv, I, bw, bx int32
	var by, bz, bA, bB, J, K, bC, bD, bE, bF, bG, bH, bI, L, N, bJ int32
	var bK, O, P, Q, R, bL, S, bM, T, bN, bO, bP, U, V, W, X int32
	var bQ, Y, bR, Z, bS, bT, bU, aa, ab, bV, bW, bX, bY, bZ int32
	var c, b0, b1, i, b2, b3, b4, b5, o, b6, b7, d, ac, ad, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, q int64
	var ae, cp, cq, r, af, cr, cs, s, ag, ct, cu, cv, cw, cx, cy, cz int64
	var cA, t, ah, cB, cC, cD, cE, cF, cG, cH, cI, ai, aj, ak, cJ, cK int64
	var al, cL, cM, cN, cO, cP, cQ, cR, cS, am, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, an, ao, c1, c2, ap, c3, c4, c5, aq, ar, as, at, c6, c7 int64
	var c8, c9, da, k, e, au, av, db, dc, f, aw, ax, dd, de, df, dg int64
	var ay, az, dh, di, u, aA, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var aB, aC, v, dt, du, dv, aD, dw, dx, dy, dz, dA, dB, dC, dD, aE int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var aF, aG, w, dU, dV, dW, aH, dX, dY, dZ, d0, d1, d2, d3, d4, aI int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, x, ej int64
	var aJ, ek, el, em, en, g, aK, aL, eo, ep, h, aM, aN, eq, er int64
	var j, aO, n, es, et, eu, ev, ew, y, aP, aQ, aR, aS, aT, aU, aV float64
	var ex, aW, aX, ey, l, z, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 float64
	var a8, a9, ba, bb, bc float64
	bd = m.G0
	a = bd - 3760
	m.G0 = a
	if 33030144 <= uint32(a+1680) {
		goto v
	}
	be = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(be-(a+1680)) < 131073 {
		goto v
	}
	Fn1427(m, a+1680)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b1
	Fn3806(m, a+1664, a+1136, 147936, 1456208)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	i = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = j
	if 1 < uint64(i+-1) {
		goto L
	}
	aO = float64(0)
	if base.F64_gt(j, aO)|base.F64_lt(j, aO) != 1 {
		goto o
	}
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = j
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cm
k:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = co
	Fn3806(m, a+3744, a+1104, 5712, 1456280)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = q
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ae
	if base.I32_wrap_i64(q) != 7 {
		goto N
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.I32_trunc_sat_f64_u(eu) == 0 {
		goto w
	}
N:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cq
	Fn3806(m, a+3744, a+1088, 147936, 1456352)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = r
	af = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = af
	if base.I32_wrap_i64(r) != 7 {
		goto x
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	if base.I32_trunc_sat_f64_u(ev) != 0 {
		goto x
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cs
	Fn3806(m, a+3744, a+288, 5712, 1456424)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = s
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ag
	if base.I32_wrap_i64(s) != 7 {
		goto O
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	if base.I32_trunc_sat_f64_u(ew) == 0 {
		goto w
	}
O:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cu
	goto k
a:
	return
p:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = h
	aM = 4686164462191771648
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	Fn1509(m, a+1376, a+496, a+480, a+464, a+448)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = er
	Fn3692(m, a+432)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = a + 3760
	return
o:
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b5
	Fn364(m, a+3744, a+112)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	o = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	p = base.I32_wrap_i64(o)
	if p != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = n
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = b7
R:
	A = *(*int32)(unsafe.Add(b, uint32(a)+3752))
	if p&-129 != 67 {
		goto y
	}
	if A&-129 != 67 {
		goto y
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cg
	bl = Fn3787(m, a+96, a+80)
	b = m.M
	if bl != 0 {
		goto r
	}
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = 0
S:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ck
	goto q
L:
	if i == 0 {
		goto o
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b3
	bh = Fn3680(m, a+1120)
	b = m.M
	if bh != 0 {
		goto M
	}
	goto o
r:
	ch = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ci
	goto S
P:
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = n
	ca = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = o
	if o != 1 {
		goto R
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	if cc != 1 {
		goto l
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	if base.F64_ne(n, es) != 0 {
		goto l
	}
	goto r
Q:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d
	ac = 4686160613901074432
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	Fn1509(m, a+1536, a+64, a+48, a+32, a+16)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a))) = b9
	Fn3692(m, a)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if p != A {
		goto l
	}
	et = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	if base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(et) {
		goto r
	}
	goto l
T:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = g
	aK = 4686168860238282752
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	Fn1509(m, a+1296, a+368, a+352, a+336, a+320)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ep
	Fn3692(m, a+304)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dg
	Fn3806(m, a+3744, a+784, 5712, 1456784)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ay
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = di
	Fn3806(m, a+3744, a+768, 5712, 1456856)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	u = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = z
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if aA != 1 {
		goto U
	}
	if u != 1 {
		goto m
	}
	if base.F64_eq(aY, z) != 0 {
		goto s
	}
m:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dq
n:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ei
	Fn3806(m, a+3744, a+416, 147936, 1457216)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = x
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ej
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	if x != 1 {
		goto V
	}
	if aJ != 1 {
		goto d
	}
	if base.F64_eq(bc, bb) != 0 {
		goto k
	}
d:
	goto T
t:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = f
	aw = 4686160613901074432
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f
	Fn1509(m, a+1456, a+864, a+848, a+832, a+816)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = de
	Fn3692(m, a+800)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e
	au = 4686160613901074432
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1509(m, a+1216, a+192, a+176, a+160, a+144)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dc
	Fn3692(m, a+128)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(b, uint32(l0))) = l
	goto q
w:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c2
	Fn3806(m, a+3744, a+272, 86328, 1457288)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ap
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c3
	if ap != 1 {
		goto z
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	if base.F64_ne(ex, float64(3)) != 0 {
		goto z
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c5
	Fn3806(m, a+3744, a+256, 147208, 1457360)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	Fn3806(m, a+1584, a+240, 91560, 1457432)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	as = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	aX = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	at = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if at != 1 {
		goto W
	}
	if as != 1 {
		l = j
		k = i
		goto b
	}
	if base.F64_eq(aW, aX) != 0 {
		goto u
	}
	l = j
	k = i
	goto b
x:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cw
	Fn3806(m, a+3744, a+1072, 146088, 1456496)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cA
	Fn3806(m, a+3744, a+1056, 146088, 1456568)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	t = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = y
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if ah != 1 {
		goto X
	}
	if t != 1 {
		goto c
	}
	if base.F64_ne(aP, y) != 0 {
		goto c
	}
A:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cG
	Fn3806(m, a+1568, a+1008, 146088, 1456640)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cI
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	D = base.I32_wrap_i64(ai)
	E = -129
	F = 67
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	G = base.I32_wrap_i64(aj)
Y:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(ak+-1) {
		goto Z
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto B
	}
	goto t
X:
	B = base.I32_wrap_i64(t)
	C = base.I32_wrap_i64(ah)
	if C&-129 != 67 {
		goto aa
	}
	if B&-129 == 67 {
		goto ab
	}
aa:
	if C != B {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aP) == base.I32_trunc_sat_f64_u(y) {
		goto A
	}
	goto c
ab:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cE
	br = Fn3787(m, a+1040, a+1024)
	b = m.M
	if br == 0 {
		goto c
	}
	goto A
B:
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	al = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if al != 1 {
		goto ac
	}
	if aj != 1 {
		goto e
	}
	if base.F64_ne(aU, aR) != 0 {
		goto e
	}
C:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cQ
	Fn367(m, a+3744, a, a+944)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cS
	goto q
Z:
	if ak == 0 {
		goto t
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cK
	bt = Fn3680(m, a+992)
	b = m.M
	if bt == 0 {
		goto t
	}
	goto B
e:
	aV = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	am = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if am != 1 {
		goto ad
	}
	if ai != 1 {
		goto f
	}
	if base.F64_ne(aV, aQ) != 0 {
		goto f
	}
D:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cY
	Fn367(m, a+3744, a, a+896)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	l = j
	k = i
	goto b
ac:
	H = base.I32_wrap_i64(al)
	if H&-129 != 67 {
		goto ae
	}
	if G&E == F {
		goto af
	}
ae:
	if H != G {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aU) == base.I32_trunc_sat_f64_u(aR) {
		goto C
	}
	goto e
af:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cO
	bu = Fn3787(m, a+976, a+960)
	b = m.M
	if bu == 0 {
		goto e
	}
	goto C
f:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c0
	Fn3806(m, a+3744, a+880, 149136, 1456712)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = an
	goto Y
ad:
	I = base.I32_wrap_i64(am)
	if I&-129 != 67 {
		goto ag
	}
	if D&E == F {
		goto ah
	}
ag:
	if I != D {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aV) == base.I32_trunc_sat_f64_u(aQ) {
		goto D
	}
	goto f
ah:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cW
	bw = Fn3787(m, a+928, a+912)
	b = m.M
	if bw == 0 {
		goto f
	}
	goto D
u:
	da = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ey = *(*float64)(unsafe.Add(b, uint32(l2)))
	l = ey
	k = da
	goto b
W:
	J = base.I32_wrap_i64(as)
	K = base.I32_wrap_i64(at)
	if K&-129 != 67 {
		goto ai
	}
	if J&-129 == 67 {
		goto aj
	}
ai:
	if K != J {
		l = j
		k = i
		goto b
	}
	if base.I32_trunc_sat_f64_u(aW) == base.I32_trunc_sat_f64_u(aX) {
		goto u
	}
	l = j
	k = i
	goto b
aj:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c9
	bC = Fn3787(m, a+224, a+208)
	b = m.M
	if bC == 0 {
		l = j
		k = i
		goto b
	}
	goto u
s:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ds
	Fn3806(m, a+1568, a+720, 146088, 1456928)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	O = base.I32_wrap_i64(aB)
	P = -129
	Q = 67
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	R = base.I32_wrap_i64(aC)
ak:
	v = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = v
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dt
	if 1 < uint64(v+-1) {
		goto al
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto E
	}
F:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dR
	Fn3806(m, a+3744, a+608, 146088, 1457072)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dT
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	U = base.I32_wrap_i64(aF)
	V = -129
	W = 67
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	X = base.I32_wrap_i64(aG)
am:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = w
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dU
	if 1 < uint64(w+-1) {
		goto an
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto G
	}
	goto p
U:
	L = base.I32_wrap_i64(u)
	N = base.I32_wrap_i64(aA)
	if N&-129 != 67 {
		goto ao
	}
	if L&-129 == 67 {
		goto ap
	}
ao:
	if N != L {
		goto m
	}
	if base.I32_trunc_sat_f64_u(aY) != base.I32_trunc_sat_f64_u(z) {
		goto m
	}
	goto s
ap:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dm
	bJ = Fn3787(m, a+752, a+736)
	b = m.M
	if bJ != 0 {
		goto s
	}
	goto m
E:
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if aD != 1 {
		goto aq
	}
	if aC != 1 {
		goto g
	}
	if base.F64_ne(a3, a0) != 0 {
		goto g
	}
H:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dD
	goto n
al:
	if v == 0 {
		goto F
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dv
	bL = Fn3680(m, a+704)
	b = m.M
	if bL == 0 {
		goto F
	}
	goto E
g:
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if aE != 1 {
		goto ar
	}
	if aB != 1 {
		goto h
	}
	if base.F64_ne(a4, aZ) != 0 {
		goto h
	}
I:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dL
	goto n
aq:
	S = base.I32_wrap_i64(aD)
	if S&-129 != 67 {
		goto as
	}
	if R&P == Q {
		goto at
	}
as:
	if S != R {
		goto g
	}
	if base.I32_trunc_sat_f64_u(a3) == base.I32_trunc_sat_f64_u(a0) {
		goto H
	}
	goto g
at:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dz
	bM = Fn3787(m, a+688, a+672)
	b = m.M
	if bM == 0 {
		goto g
	}
	goto H
h:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dN
	Fn3806(m, a+3744, a+624, 149136, 1457000)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dP
	goto ak
ar:
	T = base.I32_wrap_i64(aE)
	if T&-129 != 67 {
		goto au
	}
	if O&P == Q {
		goto av
	}
au:
	if T != O {
		goto h
	}
	if base.I32_trunc_sat_f64_u(a4) == base.I32_trunc_sat_f64_u(aZ) {
		goto I
	}
	goto h
av:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dH
	bN = Fn3787(m, a+656, a+640)
	b = m.M
	if bN == 0 {
		goto h
	}
	goto I
G:
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if aH != 1 {
		goto aw
	}
	if aG != 1 {
		goto i
	}
	if base.F64_ne(a9, a6) != 0 {
		goto i
	}
J:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d4
	goto n
an:
	if w == 0 {
		goto p
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dW
	bQ = Fn3680(m, a+592)
	b = m.M
	if bQ == 0 {
		goto p
	}
	goto G
i:
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if aI != 1 {
		goto ax
	}
	if aF != 1 {
		goto j
	}
	if base.F64_ne(ba, a5) != 0 {
		goto j
	}
K:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ec
	goto n
aw:
	Y = base.I32_wrap_i64(aH)
	if Y&-129 != 67 {
		goto ay
	}
	if X&V == W {
		goto az
	}
ay:
	if Y != X {
		goto i
	}
	if base.I32_trunc_sat_f64_u(a9) == base.I32_trunc_sat_f64_u(a6) {
		goto J
	}
	goto i
az:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d0
	bR = Fn3787(m, a+576, a+560)
	b = m.M
	if bR == 0 {
		goto i
	}
	goto J
j:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ee
	Fn3806(m, a+3744, a+512, 149136, 1457144)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eg
	goto am
ax:
	Z = base.I32_wrap_i64(aI)
	if Z&-129 != 67 {
		goto aA
	}
	if U&V == W {
		goto aB
	}
aA:
	if Z != U {
		goto j
	}
	if base.I32_trunc_sat_f64_u(ba) == base.I32_trunc_sat_f64_u(a5) {
		goto K
	}
	goto j
aB:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d8
	bS = Fn3787(m, a+544, a+528)
	b = m.M
	if bS == 0 {
		goto j
	}
	goto K
V:
	aa = base.I32_wrap_i64(aJ)
	ab = base.I32_wrap_i64(x)
	if ab&-129 != 67 {
		goto aC
	}
	if aa&-129 == 67 {
		goto aD
	}
aC:
	if ab != aa {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bc) == base.I32_trunc_sat_f64_u(bb) {
		goto k
	}
	goto d
aD:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = en
	bV = Fn3787(m, a+400, a+384)
	b = m.M
	if bV != 0 {
		goto k
	}
	goto d
	goto d
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, H, j, k, l, I, n, J, o, p, q, K int32
	var r, s, L, N, O, P, Q int32
	var f, R, S, T, U, V, W, X, t, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, u, v, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, w int64
	var c, x, g, y, ay, d, z, h, A, e, B, i, C, az float64
	D = m.G0
	b = D - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+272)) < 131073 {
		goto b
	}
	Fn1427(m, b+272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn3806(m, b+256, b+160, 148856, 1314152)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if T == 1 {
		j = b + 256
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn1523(m, b+208, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b + 208
c:
	c = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if l&8772 == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l4))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn3806(m, b+192, b+96, 146088, 1314224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
h:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N != 7 {
		goto i
	}
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(az) == 0 {
		goto j
	}
i:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn3806(m, b+240, b+80, 147936, 1317248)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	Fn74(m, b+192, l1, b+64, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn3806(m, b+224, b, 149136, 1317320)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l3))) = ax
		goto h
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto k
	}
	x = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), x)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto l
	}
	y = g
m:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
k:
	l = k
	goto e
l:
	y = base.F64_add(g, x)
	goto m
f:
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	n = I + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	ay = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
	if t == 1 {
		o = b + 224
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn1523(m, b+192, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = b + 192
n:
	d = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
p:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1523(m, b+176, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(q & (s ^ -1))
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		p = 0
		goto s
	}
	z = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	A = h
u:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
s:
	q = p
	goto p
t:
	A = base.F64_add(h, z)
	goto u
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto v
	}
	B = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), B)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto w
	}
	C = i
x:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
v:
	s = r
	goto r
w:
	C = base.F64_add(i, B)
	goto x
j:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2320
	return
}
func Fn2067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676925540861476864
	return
}
