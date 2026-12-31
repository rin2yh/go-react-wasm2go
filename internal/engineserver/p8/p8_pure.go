package p8

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p7"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l int32
	var n, o float64
	var f, g, p, q int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn390(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn1160(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var J, fI, b, b2, d, c, e, f, g, h, i, D, b3, fJ, fK, fL int32
	var fM, b4, b5, a5, aE, fN, fO, fP, fQ, U, b6, fR, aF, fS, fT, fU int32
	var fV, fW, t, fX, fY, fZ, s, b7, aG, v, b8, b9, ca, aH, I, f0 int32
	var f1, f2, f3, f4, a6, V, al, f5, f6, f7, f8, f9, ga, gb, x, au int32
	var gc, cb, a7, gd, ge, gf, gg, gh, gi, cc, gj, a8, am, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, cd, ce, a9, aI, gy, gz int32
	var gA, gB, aJ, gC, gD, aK, cf, cg, ch, N, gE, gF, an, ci, gG, gH int32
	var O, gI, av, ba, cj, bb, gJ, gK, gL, bc, bd, be, gM, gN, ck, cl int32
	var gO, gP, gQ, gR, gS, cm, cn, gT, gU, co, bf, bg, aw, cp, gV, gW int32
	var cq, gX, cr, gY, cs, ct, r, gZ, g0, g1, g2, g3, g4, g5, cu, bh int32
	var ao, g6, g7, y, cv, bi, g8, g9, ha, cw, cx, cy, cz, bj, hb, bk int32
	var bl, hc, hd, he, hf, hg, hh, ax, bm, hi, hj, hk, aL, aM, cA, bn int32
	var cB, cC, cD, cE, B, G, hl, hm, bo, W, ap, cF, bp, hn, ho, hp int32
	var cG, hq, hr, hs, ht, C, hu, hv, hw, hx, bq, X, aq, hy, hz, hA int32
	var cH, hB, hC, hD, hE, P, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cI int32
	var cJ, br, cK, H, hO, hP, bs, Y, ar, hQ, hR, hS, cL, hT, hU, hV int32
	var hW, Q, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, l, q, o, k int32
	var n, cM, h7, h8, h9, cN, ia, cO, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, cP, cQ, cR, bt, aN, il, im, in, ay, aO, cS, io, cT, ip, bu int32
	var cU, cV, iq, ir, cW, is, it, iu, iv, iw, bv, ix, as, iy, z, cX int32
	var bw, iz, iA, iB, cY, cZ, c0, c1, bx, iC, by, bz, iD, iE, iF, iG int32
	var iH, iI, az, c2, aP, c3, iJ, iK, c4, at, iL, iM, A, c5, bA, iN int32
	var iO, iP, c6, c7, c8, c9, bB, iQ, bC, bD, iR, iS, aA, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, da, bE, i4, i5, i6, aQ, i7, aB int32
	var i8, i9, ja, db, jb, dc, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, aR, dd, de, bF, aS, jn, jo, jp, aT, bG, df, dg, bH, aU, jq int32
	var jr, js, aC, aD, dh, jt, di, ju, bI, dj, dk, jv, jw, dl, jx, jy int32
	var jz, aV, aW, aX, aY, aZ, jA, jB, jC, dm, dn, bJ, do, dp, jD, bK int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int32
	var j, u, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, dq, dr, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, bL, bM, ds, a0, w, dt, du int64
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, Z, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, dv, dw, kz, dx, kA int64
	var kB, kC, kD, kE, dy, kF, aa, dz, dA, kG, kH, kI, kJ, dB, dC, kK int64
	var kL, kM, kN, dD, dE, kO, dF, kP, kQ, kR, kS, kT, dG, kU, kV, kW int64
	var kX, ab, dH, dI, kY, kZ, dJ, dK, dL, dM, k0, k1, k2, k3, dN, dO int64
	var k4, k5, dP, dQ, dR, dS, k6, k7, k8, k9, dT, dU, la, dV, lb, lc int64
	var ld, dW, dX, ac, dY, dZ, le, d0, lf, lg, lh, li, lj, d1, d2, lk int64
	var ll, lm, ln, lo, lp, d3, d4, lq, d5, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, d6, d7, bN, lC, lD, lE, lF, lG, lH, lI, lJ, d8 int64
	var lK, lL, lM, d9, ea, bO, eb, bP, lN, lO, ec, ad, ed, ee, lP, lQ int64
	var lR, lS, lT, ef, eg, lU, eh, lV, lW, bQ, ei, lX, lY, lZ, l9, ma int64
	var ae, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp int64
	var mq, mr, ms, ej, ek, mt, el, mu, mv, mw, mx, my, mz, mA, mB, mC int64
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, af, mR int64
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, em int64
	var en, m7, eo, m8, m9, na, nb, nc, ep, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int64
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int64
	var nQ, nR, nS, nT, eq, nU, er, nV, nW, nX, nY, ag, nZ, n0, n1, n2 int64
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, es, et int64
	var oh, eu, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov int64
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL int64
	var oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, ev, p, oZ int64
	var o0, o1, o2, o3, o4, ew, R, ex, ey, o5, o6, o7, o8, o9, pa, pb int64
	var pc, pd, pe, ez, eA, pf, pg, ph, pi, pj, pk, pl, eB, pm, pn, po int64
	var eC, eD, pp, pq, pr, ps, eE, eF, eG, eH, eI, eJ, eK, a1, eL, eM int64
	var eN, eO, S, pt, eP, eQ, E, pu, pv, pw, bR, px, py, eR, ah, eS int64
	var eT, pz, pA, pB, pC, pD, eU, eV, pE, pF, pG, pH, pI, pJ, pK, pL int64
	var eW, ai, eX, eY, pM, pN, pO, pP, pQ, eZ, pR, pS, pT, pU, pV, pW int64
	var pX, pY, e0, e1, e2, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, e3, e4, qc, qd, qe, qf, e5, e6, qg, qh, bS, qi, qj, qk int64
	var bT, ql, qm, qn, qo, e7, e8, qp, qq, qr, qs, qt, qu, e9, T, qv int64
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, fa, fb int64
	var fc, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, bU, qV, qW, qX int64
	var qY, qZ, q0, q1, q2, fd, fe, ff, fg, fh, a2, fi, bV, fj, a3, q3 int64
	var q4, q5, q6, q7, q8, q9, ra, rb, rc, fk, fl, rd, re, rf, rg, rh int64
	var ri, rj, rk, rl, a4, bW, rm, rn, ro, rp, rq, rr, rs, rt, fm int64
	var ru, rv, rw, fn, aj, rx, ry, fo, rz, rA, rB, rC, rD, fp, rE, rF float64
	var fq, fr, rG, rH, rI, fs, ft, fu, fv, fw, bX, F, rJ, rK, rL, fx float64
	var rM, rN, ak, rO, fy, fz, rP, rQ, fA, fB, K, rR, rS, rT, bY, rU float64
	var bZ, fC, rV, rW, rX, fD, b0, rY, fE, fF, fG, fH, b1, rZ, L float64
	_, _, _, _, _, _, _ = f0, gc, gS, gU, gV, iv, jj
	J = 0
	fI = m.G0
	b = fI - 7200
	m.G0 = b
	b2 = -1
	d = J
	c = J
	e = J
	f = J
	g = J
	j = 0
	h = J
	i = J
	D = J
	b3 = J
as:
	if b2 == 1 {
		l = f
		q = g
		p = j
		o = h
		k = i
		n = D
		cM = b3
		goto N
	}
	if 33030144 <= uint32(b+5056) {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fJ-(b+5056)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	Fn390(m, b+5056)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
O:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	jO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jP
	Fn1867(m, b+5024, b+2920, 94096, 1227792)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if jS != 1 {
		goto at
	}
	ru = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.F64_eq(ru, float64(-1)) != 0 {
		r = D
		goto P
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	jT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jU
	fM = 3
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[48]))))
	a5 = b4 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	fN = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	if uint32(fN) <= uint32(aE) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[49]))) = aE + b5
	fO = *(*int32)(unsafe.Add(a, _consts[51]))
	fP = 72
	*(*uint8)(unsafe.Add(a, uint32(fO+int32(uint32(aE)>>4)))) = uint8(fP)
	U = aE
av:
	b6 = 0
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = fR + U
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = U + 16
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	jV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jW
	Fn1867(m, b+5008, b+2904, 94096, 1227864)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jY
	Fn1834(m, U, 0, b+2888)
	a = m.M
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	dr = 4679458815651872768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dr
	Fn1834(m, U, 1, b+2872)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	jZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = j0
	Fn1834(m, U, 2, b+2856)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(U)
	fT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if fT != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	Fn1758(m, 42, 67216)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 7200
	return
ax:
	jN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jN == 0 {
		goto ay
	}
	rs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rt
	goto c
a:
	jC = int32(m.ExcTag)
	rq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jC == 0 {
		goto az
	}
	m.ExcPending = 1
aA:
	return
l:
	if base.I32_wrap_i64(bW) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aZ
	Fn1758(m, 42, 67216)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto b
Q:
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	aV = f
	aW = I
	a4 = w
	aX = v
	aY = s
	aZ = t
	bW = rl
	goto l
N:
	if cM != 0 {
		goto aC
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = o4
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if h7 == 6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[54]))
	cN = Fn1738(m, h8, 6)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = cN + ia
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cO))) = h9 + 271
	fz = base.F64_convert_i32_u(cN)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fz
	ew = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ew
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ew
aD:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = R
	ex = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ex
	ey = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ey
	Fn211(m, b+4160, b+696, l2, b+680, b+664, b+648, b+632, b+616, b+600)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pe
	Fn1867(m, b+4144, b+584, 93984, 1228296)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eA
	Fn1867(m, b+4128, b+568, 83048, 1228368)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(n)))
	if ph != 1 {
		goto m
	}
	rP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.F64_ne(rP, float64(1)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pj
	Fn1867(m, b+4880, b+552, 93984, 1228440)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pl
	Fn1867(m, b+4112, b+536, 94304, 1228512)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eB
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pm
	if base.I32_wrap_i64(eB) != 72 {
		goto aE
	}
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ih = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(rQ))))
	fB = base.F64_convert_i32_u(ih)
aF:
	if base.F64_gt(fB, float64(0)) != 0 {
		goto R
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qJ
	Fn1867(m, b+3920, b+312, 93984, 1228584)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fb
	Fn1867(m, b+3904, b+296, 83048, 1228656)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fc
	qK = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = qK
	if base.I32_wrap_i64(fc) != 1 {
		goto aG
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = qM
aH:
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	rZ = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(rZ, float64(-1))
	jg = *(*int32)(unsafe.Add(a, uint32(l)))
	if jg != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	Fn1758(m, 42, 67216)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lB
	Fn1867(m, b+3504, b+2264, 92968, 1229520)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d6
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if bN != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	rE = *(*float64)(unsafe.Add(a, uint32(l7)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+base.I32_trunc_sat_f64_u(rE))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(g1)
aK:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lJ
	Fn1867(m, b+3472, b+2232, 93984, 1229592)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d8
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lK
	if base.I32_wrap_i64(d8) != 7 {
		goto aL
	}
	rF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if base.I32_trunc_sat_f64_u(rF) == 0 {
		goto n
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lM
	Fn1867(m, b+3456, b+2216, 93984, 1229664)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ea
	Fn1867(m, b+3440, b+2200, 94056, 1229736)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bO
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bO
	fq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bP = bO & 4294967295
	if bP == 7 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
aN:
	bh = base.I32_wrap_i64(bP)
	if bh != 33 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lO
	ao = b + 3424
	g6 = 0
	g7 = m.G0
	y = g7 - 48
	m.G0 = y
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	rG = *(*float64)(unsafe.Add(a, uint32(b+2184)))
	bi = cv + base.I32_trunc_sat_f64_u(rG)
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g8 == g6 {
		goto aP
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if g9 != 0 {
		goto aQ
	}
aP:
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ec
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ec
f:
	ee = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ee
	lP = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = lP
	cw = base.I32_wrap_i64(ee)
	if cw == 33 {
		goto aR
	}
	if cw != 6 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4665131079630323712
S:
	m.G0 = y + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lT
	cx = b + 2168
	cy = 7664
	cz = 6
	ef = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	if ef&-129 == 67 {
		goto aT
	}
	ax = 0
g:
	fs = base.F64_convert_i32_s(ax)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fs
	eg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eg
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lU
aV:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(eh+-1) {
		goto aW
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == 1 {
		goto T
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	rM = *(*float64)(unsafe.Add(a, uint32(l7)))
	cJ = base.I32_trunc_sat_f64_u(rM)
	br = cI + cJ
	rN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	cK = base.I32_wrap_i64(bN)
	H = c
	ak = float64(0)
aX:
	er = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = er
	if nU != er {
		goto aY
	}
	if base.F64_lt(ak, rN) != 0 {
		goto U
	}
aZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if h2 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	Fn1758(m, 42, 67216)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto b
au:
	fQ = Fn1760(m, b5, 72)
	a = m.M
	U = fQ
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	j1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = j4
	Fn529(m, b+4976, b+2840, 94096, b+2824, 1227936, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D
	j5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j6
	Fn1867(m, b+4960, b+2808, 93984, 1228008)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	t = b + 4968
	fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if fX != 7 {
		goto a1
	}
	rv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(rv) == 0 {
		r = t
		goto P
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	j7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = j8
	Fn1867(m, b+4736, b+2792, 93984, 1228080)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bM
	Fn1867(m, b+4720, b+2776, 94304, 1228152)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ds
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
	w = a0 & 4294967295
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	rw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	b7 = base.I32_trunc_sat_f64_u(rw)
	aG = s + b7
	v = b + 4984
	fn = *(*float64)(unsafe.Add(a, uint32(l8)))
	dt = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	b8 = base.I32_wrap_i64(dt)
	b9 = -129
	ca = 67
	aH = base.I32_wrap_i64(a0)
	I = g
	aj = float64(0)
a2:
	du = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = du
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = du
	f0 = base.B2i32(aH != 72)
	if aH != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(f1)
a4:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ke != 1 {
		goto a5
	}
	rx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_lt(aj, rx) != 0 {
		goto V
	}
	goto Q
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kb
	Fn1167(m, b+4704, b+2760)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kd
	goto a4
V:
	if aH != 72 {
		goto a6
	}
	if base.F64_gt(aj, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) == 0 {
		goto W
	}
	V = base.I32_trunc_sat_f64_u(aj)
	al = I
a7:
	if 2147483646 < uint32(V) {
		goto X
	}
	if base.F64_ne(aj, base.F64_convert_i32_u(V)) != 0 {
		goto X
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(f5) <= uint32(V) {
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(f6) <= uint32(V) {
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(s+f7+V<<3)))
	if Z == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(Z) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Z
p:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dw
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kz
	if base.I32_wrap_i64(dw) != 0 {
		goto a9
	}
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = dx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dx
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kA
	Fn1040(m, b+4672, b+2616, V)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kC
a9:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kE
	x = al
q:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dy
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = kF
	au = base.I32_wrap_i64(dy)
	gc = base.B2i32(au != 72)
	if au != 72 {
		goto ba
	}
	ry = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	cb = base.I32_trunc_sat_f64_u(ry)
	a7 = s + cb
	gd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(gd) < 2 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(ge) <= 1 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aa = *(*int64)(unsafe.Add(a, uint32(s+gf)+8))
	if aa == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(aa) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aa
s:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dE
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kO
	if base.I32_wrap_i64(dE) != 0 {
		goto bc
	}
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_convert_i32_u(cb)
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dF
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kP
	Fn1040(m, b+4592, b+2536, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kR
bc:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kT
Y:
	fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if dG != 1 {
		goto bd
	}
	if dt != 1 {
		goto d
	}
	if base.F64_ne(fo, fn) != 0 {
		goto d
	}
Z:
	if au != 72 {
		goto be
	}
	rz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	a8 = base.I32_trunc_sat_f64_u(rz)
	am = s + a8
	gk = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gk) < 3 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gl) <= 2 {
		goto t
	}
	gm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(s+gm)+16))
	if ab == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(ab) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ab
u:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dU
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = la
	if base.I32_wrap_i64(dU) != 0 {
		goto bg
	}
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dV
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lb
	Fn1040(m, b+4480, b+2360, 2)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ld
bg:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dW
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gt) < 4 {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gu) <= 3 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ac = *(*int64)(unsafe.Add(a, uint32(s+gv)+24))
	if ac == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(ac) {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ac
w:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dZ
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = le
	if base.I32_wrap_i64(dZ) != 0 {
		goto bi
	}
	d0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_convert_i32_u(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d0
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lf
	Fn1040(m, b+4368, b+2344, 3)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lh
bi:
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lj
aa:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	lk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	gx = 3
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[48]))))
	a9 = cd * 12
	aI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	gy = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	if uint32(gy) <= uint32(aI) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49]))) = aI + ce
	gz = *(*int32)(unsafe.Add(a, _consts[51]))
	gA = 7
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(aI)>>4)))) = uint8(gA)
	aJ = aI
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(aJ)
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = gD + aJ
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(gx)
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(gC)
	*(*int64)(unsafe.Add(a, uint32(aK)+4)) = 65536
	cf = aJ + 16
	cg = 2147483647
	if uint32(cf) < uint32(cg) {
		goto bl
	}
	ch = cg
bm:
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ch
	rA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	N = s + base.I32_trunc_sat_f64_u(rA)
	rB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = rB
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(lo)
	rC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(N)+32)) = rC
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(N)+17)) = uint8(lp)
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+18)) = uint8(gE)
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = 4607182418800017408
	gF = 3
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(gF)
	an = b + 4888
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	if ci != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	gG = 0
	gH = m.G0
	O = gH - 32
	m.G0 = O
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[101])))
	ba = Fn1828(m, av, av)
	a = m.M
	cj = av << 3
	if cj == gG {
		goto bo
	}
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	gJ = *(*int32)(unsafe.Add(a, uint32(bb+ba)+4))
	base.MemoryCopy(m, bb+gJ, bb+98344, cj)
bo:
	if av < 1 {
		goto bp
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = 98344
	bd = gK
	be = gL
bq:
	d3 = *(*int64)(unsafe.Add(a, uint32(be+bc)))
	if d3&-8796093022208 != -1618481116086272 {
		ck = be
		goto br
	}
	gM = Fn1837(m, base.I32_wrap_i64(d3))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = base.F64_convert_i32_u(gM)
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = d4
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = d4
	lq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O))) = lq
	Fn1834(m, ba, bd, O)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = gN
br:
	cl = bd + 1
	if av != cl {
		bc = bc + 8
		bd = cl
		be = ck
		goto bq
	}
bp:
	m.G0 = O + 32
	d5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d5
	Fn721(m, b+4256, b+2328, 1060896, b+2312)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
bs:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if gP != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	Fn1758(m, 42, 67216)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ki
	f3 = Fn1862(m, b+2744, b+2728)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 != -1 {
		goto Q
	}
	goto V
o:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = dv
	goto p
a6:
	if aH&b9 != ca {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kq
	Fn584(m, b+4640, b+2680, b+2664)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ks
	x = I
	goto q
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	if base.F64_gt(aj, float64(0)) != 0 {
		goto bv
	}
	a6 = 0
bw:
	V = a6
	al = a6
	goto a7
bv:
	a6 = -1
	goto bw
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = km
	Fn1160(m, b+4992, b+2648, b+2632)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	x = al
	goto q
a8:
	if Z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = al
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto p
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kw
	Fn1160(m, b+4624, b+2712, b+2696)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ky
	x = I
	goto q
r:
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = dD
	goto s
ba:
	if au&-129 != 67 {
		goto bx
	}
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = dz
	dA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dz
	Fn584(m, b+4560, b+2568, b+2552)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kJ
	goto Y
bb:
	if aa&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto s
bx:
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dB
	dC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dB
	Fn1160(m, b+4528, b+2600, b+2584)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kN
	goto Y
d:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lz
	rD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	fp = base.F64_add(rD, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fp
	I = x
	aj = fp
	goto a2
bd:
	cc = base.I32_wrap_i64(dG)
	if cc&-129 != 67 {
		goto by
	}
	if b8&b9 == ca {
		goto bz
	}
by:
	if cc != b8 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fo) == base.I32_trunc_sat_f64_u(fn) {
		goto Z
	}
	goto d
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kX
	gj = Fn1850(m, b+2520, b+2504)
	a = m.M
	if gj == 0 {
		goto d
	}
	goto Z
t:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = dT
	goto u
be:
	if au&-129 == 67 {
		goto bA
	}
	dH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dH
	dI = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dH
	Fn1160(m, b+4416, b+2488, b+2472)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dK
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dJ
	*(*int64)(unsafe.Add(a, uint32(l8))) = dK
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dL
	dM = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dL
	Fn1160(m, b+4304, b+2456, b+2440)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k3
	goto aa
bf:
	if ab&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto u
bA:
	dN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dN
	dO = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dN
	Fn584(m, b+4448, b+2424, b+2408)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dP
	*(*int64)(unsafe.Add(a, uint32(l8))) = dQ
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dR
	dS = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dR
	Fn584(m, b+4336, b+2392, b+2376)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k9
	goto aa
v:
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = dY
	goto w
bh:
	if ac&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto w
bj:
	gB = Fn1760(m, ce, 7)
	a = m.M
	aJ = gB
	goto bk
bl:
	ch = cf
	goto bm
bn:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(ci)
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	lu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lx
	Fn529(m, b+4240, b+2296, 93984, b+2280, 1228224, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = 0
	cm = *(*int32)(unsafe.Add(a, _consts[132]))
	cn = cm + 1
	*(*int32)(unsafe.Add(a, _consts[132])) = cn
	gT = *(*int32)(unsafe.Add(a, _consts[133]))
	if cm < gT {
		cr = cn
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	gU = 0
	co = *(*int32)(unsafe.Add(a, _consts[132]))
	bf = *(*int32)(unsafe.Add(a, _consts[133]))
	if co <= bf {
		cp = bf
		goto bB
	}
	bg = bf
bC:
	if bg != 0 {
		goto bD
	}
	aw = 8
bE:
	if aw < co {
		bg = aw
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = aw
	cp = aw
bB:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[134]))
	cq = Fn386(m, gW, cp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[134])) = cq
	if cq != 0 {
		goto bF
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gY = *(*int32)(unsafe.Add(a, _consts[134]))
	cs = gY + cr*164 + -164
	ct = b + 2940
	if ct == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	l = an
	q = x
	p = w
	o = v
	k = s
	n = t
	cM = 0
	goto N
bF:
	gX = *(*int32)(unsafe.Add(a, _consts[132]))
	cr = gX
	goto ab
bD:
	aw = bg << 1
	goto bE
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lD
	Fn1167(m, b+3488, b+2248)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lF
	goto aK
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	cu = base.I32_trunc_sat_f64_u(fq)
	if cu != 0 {
		goto bH
	}
	fr = float64(0)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fr
	if cu == 0 {
		goto aV
	}
	goto aN
bH:
	fr = float64(1)
	goto bI
aO:
	fs = base.F64_convert_i32_u(base.B2i32(2 < uint32(bh&-5)) & base.B2i32(bh&-129 != 67))
	goto aU
aQ:
	ha = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(cv+ha)))
	if ad == 0 {
		ed = 0
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = ed
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = ed
		goto f
	}
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = ad
		goto f
	}
	if ad&4398046511104 != 0 {
		Fn1739(m, y+32, ad)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto f
aS:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4665148671816368128
	goto S
aR:
	lQ = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = lR
	Fn732(m, y+32, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	rH = *(*float64)(unsafe.Add(a, uint32(y)+32))
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rH))
	goto S
aT:
	rI = *(*float64)(unsafe.Add(a, uint32(cx)))
	bj = base.I32_trunc_sat_f64_u(rI)
	if cy == bj {
		ax = 1
		goto g
	}
	hb = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = bk + bj
	hc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hc != cz {
		goto bJ
	}
	if ef == 195 {
		goto bK
	}
	hd = Fn1848(m, cy, bj, cz)
	a = m.M
	ax = hd
	goto g
bJ:
	ax = hb
	goto g
bK:
	he = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[135])))
	hg = *(*int32)(unsafe.Add(a, uint32(bl+6)))
	hh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[136])))
	ax = base.B2i32(he == hf) & base.B2i32(hg == hh)
	goto g
T:
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = base.I32_trunc_sat_f64_u(fq)
	bn = aM + cA
	cB = base.I32_wrap_i64(bP)
	cC = -129
	cD = 67
	cE = base.I32_wrap_i64(bN)
	B = d
	G = e
	F = float64(0)
bL:
	ei = 1
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = ei
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if lX != ei {
		goto bM
	}
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_lt(F, rJ) != 0 {
		goto ac
	}
bN:
	hJ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hJ != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	Fn1758(m, 42, 67216)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto b
aW:
	if eh == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lW
	bm = b + 2152
	bQ = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if bQ != 1 {
		goto bP
	}
	fv = *(*float64)(unsafe.Add(a, uint32(bm)))
	fw = float64(0)
	aL = base.F64_gt(fv, fw) | base.F64_lt(fv, fw)
x:
	if aL == 0 {
		goto n
	}
	goto T
bP:
	bX = *(*float64)(unsafe.Add(a, uint32(bm)))
	if bQ&-129 == 67 {
		hi = 0
		hj = *(*int32)(unsafe.Add(a, _consts[0]))
		hk = *(*int32)(unsafe.Add(a, uint32(hj+base.I32_trunc_sat_f64_u(bX))))
		aL = base.B2i32(hk != hi)
		goto x
	}
	if bQ == 4 {
		aL = base.F64_ne(bX, float64(0))
		goto x
	}
	aL = base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0)
	goto x
ac:
	if cE != 72 {
		goto bQ
	}
	if base.F64_gt(F, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	W = base.I32_trunc_sat_f64_u(F)
	ap = G
bR:
	if 2147483646 < uint32(W) {
		goto ae
	}
	if base.F64_ne(F, base.F64_convert_i32_u(W)) != 0 {
		goto ae
	}
	rK = *(*float64)(unsafe.Add(a, uint32(l7)))
	cF = base.I32_trunc_sat_f64_u(rK)
	bp = aM + cF
	hn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(hn) <= uint32(W) {
		goto y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(ho) <= uint32(W) {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ae = *(*int64)(unsafe.Add(a, uint32(aM+hp+W<<3)))
	if ae == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(ae) {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ae
z:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ek
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mt
	if base.I32_wrap_i64(ek) != 0 {
		goto bT
	}
	el = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(cF)
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = el
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mu
	Fn1040(m, b+3392, b+1944, W)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mw
bT:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = my
	C = ap
A:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mI
	Fn54(m, b+3312, l2, b+1928, b+1912, b+1896)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mK
	hv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if hv != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	Fn1758(m, 42, 67216)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto b
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	lY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ma
	hl = Fn1862(m, b+2136, b+2120)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if hl != -1 {
		goto bN
	}
	goto ac
y:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ej
	goto z
bQ:
	if cE&cC != cD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mk
	Fn584(m, b+3344, b+2008, b+1992)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mm
	C = G
	goto A
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	if base.F64_gt(F, float64(0)) != 0 {
		goto bW
	}
	bo = 0
bX:
	W = bo
	ap = bo
	goto bR
bW:
	bo = -1
	goto bX
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = me
	Fn1160(m, b+3360, b+1976, b+1960)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mg
	C = ap
	goto A
bS:
	if ae&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		cG = b + 3408
		*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto z
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mq
	Fn1160(m, b+3328, b+2040, b+2024)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ms
	C = G
	goto A
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mO
	Fn529(m, b+3296, b+1880, 92968, b+1864, 1229808, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mQ
	if cB != 72 {
		goto bY
	}
	if base.F64_gt(F, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto af
	}
	X = base.I32_trunc_sat_f64_u(F)
	aq = B
bZ:
	if 2147483646 < uint32(X) {
		goto ag
	}
	if base.F64_ne(F, base.F64_convert_i32_u(X)) != 0 {
		goto ag
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(hy) <= uint32(X) {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if uint32(hz) <= uint32(X) {
		goto B
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	af = *(*int64)(unsafe.Add(a, uint32(aM+hA+X<<3)))
	if af == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(af) {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = af
C:
	en = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = en
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = m7
	if base.I32_wrap_i64(en) != 0 {
		goto b1
	}
	eo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eo
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = m8
	Fn1040(m, b+3264, b+1752, X)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = na
b1:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nc
	P = aq
D:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ep
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = nd
	if base.I32_wrap_i64(ep) != 1 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	ne = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = nn
	Fn200(m, b+3200, l2, b+1672, b+1656, b+1640, b+1624, b+1608)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	no = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = np
	Fn711(m, b+3168, b+1592)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nt
	Fn511(m, b+3184, b+1576, b+1560)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nv
b3:
	nG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nG
	rL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	fx = base.F64_add(rL, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l8))) = fx
	nH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nH
	B = P
	G = C
	F = fx
	goto bL
B:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = em
	goto C
bY:
	if cB&cC != cD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mY
	Fn584(m, b+3232, b+1816, b+1800)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = m0
	P = B
	goto D
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	if base.F64_gt(F, float64(0)) != 0 {
		goto b5
	}
	bq = 0
b6:
	X = bq
	aq = bq
	goto bZ
b5:
	bq = -1
	goto b6
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mU
	Fn1160(m, b+4880, b+1784, b+1768)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	P = aq
	goto D
b0:
	if af&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		cH = b + 3280
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = int64(uint64(af)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto C
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = m4
	Fn1160(m, b+3216, b+1848, b+1832)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = m6
	P = B
	goto D
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	nw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nD
	Fn196(m, b+3152, l2, b+1736, b+1720, b+1704, b+1688)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nF
	goto b3
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	nI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nL
	Fn529(m, b+3136, b+2104, 92968, b+2088, 1229880, 1)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	nO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nR
	Fn529(m, b+3120, b+2072, 94096, b+2056, 1229952, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hN != 0 {
		nS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nS
		nT = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = nT
		goto c
	}
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto c
U:
	if cK != 72 {
		goto b7
	}
	if base.F64_gt(ak, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	Y = base.I32_trunc_sat_f64_u(ak)
	ar = H
b8:
	if 2147483646 < uint32(Y) {
		goto ai
	}
	if base.F64_ne(ak, base.F64_convert_i32_u(Y)) != 0 {
		goto ai
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(hQ) <= uint32(Y) {
		goto E
	}
	hR = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(hR) <= uint32(Y) {
		goto E
	}
	hS = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ag = *(*int64)(unsafe.Add(a, uint32(cI+hS+Y<<3)))
	if ag == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(ag) {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ag
F:
	et = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = et
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = oh
	if base.I32_wrap_i64(et) != 0 {
		goto ca
	}
	eu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = oi
	Fn1040(m, b+3088, b+1352, Y)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ok
ca:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = om
	Q = ar
G:
	on = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ou
	Fn54(m, b+3008, l2, b+1336, b+1320, b+1304)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ow
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if hY != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	Fn1758(m, 42, 67216)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nY
	hO = Fn1862(m, b+1544, b+1528)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != -1 {
		goto aZ
	}
	goto U
E:
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = es
	goto F
b7:
	if cK&-129 != 67 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	n5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = n8
	Fn584(m, b+3040, b+1416, b+1400)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oa
	Q = H
	goto G
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	if base.F64_gt(ak, float64(0)) != 0 {
		goto cd
	}
	bs = 0
ce:
	Y = bs
	ar = bs
	goto b8
cd:
	bs = -1
	goto ce
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	nZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n2
	Fn1160(m, b+3056, b+1384, b+1368)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = n4
	Q = ar
	goto G
b9:
	if ag&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ar
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		cL = b + 3104
		*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto F
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	ob = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oe
	Fn1160(m, b+3024, b+1448, b+1432)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = og
	Q = H
	goto G
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	ox = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = oA
	Fn529(m, b+2992, b+1288, 92968, b+1272, 1230024, 1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = oC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	oD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	oG = *(*int64)(unsafe.Add(a, uint32(l6)))
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = oF
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = oK
	Fn196(m, b+2976, l2, b+1256, b+1240, b+1224, b+1208)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oM
	rO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	fy = base.F64_add(rO, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fy
	H = Q
	ak = fy
	goto aX
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	oN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = oQ
	Fn529(m, b+2960, b+1512, 92968, b+1496, 1230096, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	oT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oW
	Fn529(m, b+2944, b+1480, 94096, b+1464, 1230168, 1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h6 != 0 {
		oX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oX
		oY = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = oY
		goto c
	}
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(l0))) = ev
	goto c
aj:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if bU != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	Fn1758(m, 42, 67216)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto b
aC:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = iw + -1
	pw = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pw
	bR = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bR
	bv = base.I32_wrap_i64(bR)
	if bv != 33 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	px = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = px
	ix = 0
	py = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = py
	as = b + 3856
	iy = m.G0
	z = iy - 48
	m.G0 = z
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	rR = *(*float64)(unsafe.Add(a, uint32(b+1192)))
	bw = cX + base.I32_trunc_sat_f64_u(rR)
	iz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if iz == ix {
		goto ch
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if iA != 0 {
		goto ci
	}
ch:
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = eR
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = eR
h:
	eT = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eT
	pz = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = pz
	cY = base.I32_wrap_i64(eT)
	if cY == 33 {
		goto cj
	}
	if cY != 6 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(as))) = 4665131079630323712
ak:
	m.G0 = z + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pD
	cZ = b + 1176
	c0 = 7664
	c1 = 6
	eU = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	if eU&-129 == 67 {
		goto cl
	}
	az = 0
i:
	bY = base.F64_convert_i32_s(az)
cm:
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bY
	if base.F64_eq(bY, float64(0)) != 0 {
		goto H
	}
	if bR&4294967295 != 7 {
		goto cn
	}
	rU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(rU) == 0 {
		goto H
	}
cn:
	*(*int64)(unsafe.Add(a, uint32(n))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(l2)
	c2 = k + l2
	bZ = *(*float64)(unsafe.Add(a, uint32(c2)+1144))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = base.I64_extend_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bZ
	fC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if eV != 1 {
		goto co
	}
	if aP != 1 {
		goto e
	}
	if base.F64_ne(fC, bZ) != 0 {
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pW
	Fn1756(m, b+1080)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	cP = 72
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[48]))))
	bt = cQ * 12
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[49])))
	il = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	if uint32(il) <= uint32(aN) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[49]))) = aN + cR
	im = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(im+int32(uint32(aN)>>4)))) = uint8(cP)
	ay = aN
cq:
	aO = k + ay
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ay + 16
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 2
	eE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eE
	eF = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eF
	cS = b + 472
	K = *(*float64)(unsafe.Add(a, uint32(cS)))
	eG = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto J
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto cr
	}
	eI = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(eI) {
		goto cs
	}
	eJ = eI
ct:
	a1 = eJ
al:
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	cW = ir + ay
	*(*int32)(unsafe.Add(a, uint32(cW))) = 1
	if a1 == 0 {
		goto cu
	}
	eL = a1
cv:
	*(*int64)(unsafe.Add(a, uint32(cW+iq)+16)) = eL
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eM
	eN = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = eN
	eO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eO
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eM
	pt = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eO
	Fn214(m, b+4064, b+456, b+440, b+424, b+408)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eQ
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	Fn471(m, b+3984, b+392, b+376, b+360, b+344)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = pv
	Fn1756(m, b+328)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ps
	ij = Fn1862(m, b+504, b+488)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij != -1 {
		goto m
	}
	goto R
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = po
	Fn1167(m, b+4096, b+520)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = eC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = fA
	eD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = eD
	if eC != eD {
		goto cw
	}
	fB = fA
	goto aF
cp:
	in = Fn1760(m, cR, cP)
	a = m.M
	ay = in
	goto cq
J:
	a1 = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto al
cr:
	if base.F64_ge(K, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto J
	}
cx:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	cV = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
cy:
	a1 = base.I64_extend_i32_u(cV) | -2212217395085312
	goto al
cs:
	eJ = 9221120237041090560
	goto ct
am:
	io = 0
	cT = Fn1738(m, io, 4)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = cT + ip
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(bu))) = base.F64_lt(K, float64(0))
	if uint64(eK) < 4294967296 {
		goto cz
	}
	cU = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cU
	cV = cT
	goto cy
cz:
	cU = 1
	goto cA
cu:
	eL = -2243003720663040
	goto cv
cg:
	bY = base.F64_convert_i32_u(base.B2i32(2 < uint32(bv&-5)) & base.B2i32(bv&-129 != 67))
	goto cm
ci:
	iB = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(cX+iB)))
	if ah == 0 {
		eS = 0
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = eS
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = eS
		goto h
	}
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = ah
		goto h
	}
	if ah&4398046511104 != 0 {
		Fn1739(m, z+32, ah)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = int64(uint64(ah)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ah))
	goto h
ck:
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(as))) = 4665148671816368128
	goto ak
cj:
	pA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = pB
	Fn732(m, z+32, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 195
	rS = *(*float64)(unsafe.Add(a, uint32(z)+32))
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rS))
	goto ak
cl:
	rT = *(*float64)(unsafe.Add(a, uint32(cZ)))
	bx = base.I32_trunc_sat_f64_u(rT)
	if c0 == bx {
		az = 1
		goto i
	}
	iC = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = by + bx
	iD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if iD != c1 {
		goto cB
	}
	if eU == 195 {
		goto cC
	}
	iE = Fn1848(m, c0, bx, c1)
	a = m.M
	az = iE
	goto i
cB:
	az = iC
	goto i
cC:
	iF = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	iG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[135])))
	iH = *(*int32)(unsafe.Add(a, uint32(bz+6)))
	iI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[136])))
	az = base.B2i32(iF == iG) & base.B2i32(iH == iI)
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = pY
	Fn1867(m, b+3824, b+1064, 93984, 1228872)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	Fn1867(m, b+3808, b+1048, 83048, 1228944)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e2
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pZ
	if base.I32_wrap_i64(e2) != 1 {
		goto cD
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = p1
cE:
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	rY = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(rY, float64(-1))
	iX = *(*int32)(unsafe.Add(a, uint32(l)))
	if iX != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	Fn1758(m, 42, 67216)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pJ
	Fn1867(m, b+4880, b+1128, 31320, 1228800)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c4 != 33 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pL
	at = b + 3840
	iL = 0
	iM = m.G0
	A = iM - 48
	m.G0 = A
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	rV = *(*float64)(unsafe.Add(a, uint32(b+1112)))
	bA = c5 + base.I32_trunc_sat_f64_u(rV)
	iN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if iN == iL {
		goto cH
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if iO != 0 {
		goto cI
	}
cH:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = eW
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = eW
j:
	eY = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eY
	pM = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = pM
	c6 = base.I32_wrap_i64(eY)
	if c6 == 33 {
		goto cJ
	}
	if c6 != 6 {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(at))) = 4665131079630323712
an:
	m.G0 = A + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pQ
	c7 = b + 1096
	c8 = 7648
	c9 = 8
	eZ = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	if eZ&-129 == 67 {
		goto cL
	}
	aA = 0
k:
	b0 = base.F64_convert_i32_s(aA)
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b0
	if base.F64_eq(b0, float64(0)) != 0 {
		goto H
	}
	goto I
co:
	c3 = base.I32_wrap_i64(eV)
	if c3&-129 != 67 {
		goto cN
	}
	if aP&127 == 67 {
		goto cO
	}
cN:
	if c3 != aP {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fC) != base.I32_trunc_sat_f64_u(bZ) {
		goto e
	}
	goto I
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pH
	iJ = Fn1850(m, b+1160, b+1144)
	a = m.M
	if iJ != 0 {
		goto I
	}
	goto e
cG:
	if c4 == 6 {
		goto cP
	}
	fD = float64(0)
cQ:
	b0 = fD
	goto cM
cI:
	iP = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(c5+iP)))
	if ai == 0 {
		eX = 0
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = eX
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = eX
		goto j
	}
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = ai
		goto j
	}
	if ai&4398046511104 != 0 {
		Fn1739(m, A+32, ai)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto j
cK:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(at))) = 4665148671816368128
	goto an
cJ:
	pN = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = pO
	Fn732(m, A+32, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	rW = *(*float64)(unsafe.Add(a, uint32(A)+32))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rW))
	goto an
cL:
	rX = *(*float64)(unsafe.Add(a, uint32(c7)))
	bB = base.I32_trunc_sat_f64_u(rX)
	if c8 == bB {
		aA = 1
		goto k
	}
	iQ = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = bC + bB
	iR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if iR != c9 {
		goto cR
	}
	if eZ == 195 {
		goto cS
	}
	iS = Fn1848(m, c8, bB, c9)
	a = m.M
	aA = iS
	goto k
cR:
	aA = iQ
	goto k
cS:
	pR = *(*int64)(unsafe.Add(a, uint32(bD+4)))
	pS = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[148])))
	pT = *(*int64)(unsafe.Add(a, uint32(bD+4)))
	pU = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[148])))
	aA = base.B2i32(pR == pS) & base.B2i32(pT == pU)
	goto k
cP:
	fD = float64(1)
	goto cQ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p3
	Fn477(m, b+3792, b+1032)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p9
	Fn529(m, b+3776, b+1016, 83048, b+1000, 1229016, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qb
	Fn1867(m, b+3760, b+984, 94112, 1229088)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e4
	Fn193(m, b+4816, l2, b+968)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = qd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qe = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qf
	Fn1867(m, b+3744, b+952, 83856, 1229160)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qh
	Fn1867(m, b+3728, b+936, 93744, 1229232)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bS
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = qi
	if 1 < uint64(bS+-1) {
		goto cT
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	fF = float64(0)
	if base.F64_gt(fE, fF)|base.F64_lt(fE, fF) == 1 {
		goto ao
	}
	aB = b + 4832
K:
	e7 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e7
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qs
	Fn209(m, b+3696, l2, b+888, b+872, b+856)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[54]))
	db = Fn1738(m, i9, 6)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = db + jb
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(dc))) = ja + 279
	e9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e9
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(db)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e9
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	qw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qH
	Fn242(m, b+3648, b+840, l2, b+824, b+808, b+792, b+776, b+760, b+744, b+728, b+712)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto aj
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	ql = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qm
	Fn1867(m, b+3712, b+904, 93728, 1229304)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qo
	aB = b + 4880
	goto K
cT:
	da = b + 4832
	if bS == 0 {
		aB = da
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qk
	bE = b + 920
	bT = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	if bT != 1 {
		goto cU
	}
	fG = *(*float64)(unsafe.Add(a, uint32(bE)))
	fH = float64(0)
	aQ = base.F64_gt(fG, fH) | base.F64_lt(fG, fH)
L:
	if aQ == 0 {
		aB = da
		goto K
	}
	goto ao
cU:
	b1 = *(*float64)(unsafe.Add(a, uint32(bE)))
	if bT&-129 == 67 {
		i4 = 0
		i5 = *(*int32)(unsafe.Add(a, _consts[0]))
		i6 = *(*int32)(unsafe.Add(a, uint32(i5+base.I32_trunc_sat_f64_u(b1))))
		aQ = base.B2i32(i6 != i4)
		goto L
	}
	if bT == 4 {
		aQ = base.F64_ne(b1, float64(0))
		goto L
	}
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(b1) != 0)
	goto L
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qO
	Fn477(m, b+3888, b+280)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qU
	Fn529(m, b+3872, b+264, 83048, b+248, 1228728, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = 0
	jk = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = jk + -1
	goto aj
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	qV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qY
	Fn529(m, b+3632, b+232, 93984, b+216, 1229376, 1)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = q0
	if base.I32_wrap_i64(p) != 72 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dd = 72
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[48]))))
	bF = aR * 12
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[49])))
	jn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[50])))
	if uint32(jn) <= uint32(aS) {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[49]))) = aS + de
	jo = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(jo+int32(uint32(aS)>>4)))) = uint8(dd)
	aT = aS
cX:
	bG = k + aT
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aT + 16
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	df = 72
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[48]))))
	bH = aR * 12
	aU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[49])))
	jq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[50])))
	if uint32(jq) <= uint32(aU) {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[49]))) = aU + dg
	jr = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(jr+int32(uint32(aU)>>4)))) = uint8(df)
	aC = aU
cZ:
	aD = k + aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q2
	dh = b + 120
	L = *(*float64)(unsafe.Add(a, uint32(dh)))
	fd = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	fe = fd + -1
	if 3 < uint64(fe) {
		goto M
	}
	switch base.I32_wrap_i64(fe) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto c0
	}
	ff = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(ff) {
		goto c1
	}
	fg = ff
c2:
	a2 = fg
ap:
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = jw + aC
	*(*int32)(unsafe.Add(a, uint32(dl))) = 1
	if a2 == 0 {
		goto c3
	}
	fi = a2
c4:
	*(*int64)(unsafe.Add(a, uint32(dl+jv)+16)) = fi
	*(*int32)(unsafe.Add(a, uint32(aD))) = 2
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fj
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q8
	Fn994(m, b+3616, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ra
	aV = l
	aW = q
	a4 = p
	aX = o
	aY = k
	aZ = n
	bW = bU
	goto l
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = rc
	Fn1867(m, b+4768, b+200, 100752, 1282872)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fk
	fl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fk
	Fn1166(m, b+3552, b+184, b+168, b+152, b+136)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rk
	aV = l
	aW = q
	a4 = p
	aX = o
	aY = k
	aZ = n
	bW = bU
	goto l
cW:
	jp = Fn1760(m, de, dd)
	a = m.M
	aT = jp
	goto cX
cY:
	js = Fn1760(m, dg, df)
	a = m.M
	aC = js
	goto cZ
M:
	a2 = fd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto ap
c0:
	if base.F64_ge(L, float64(0)) == 0 {
		goto c5
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto M
	}
c5:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	dk = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
c6:
	a2 = base.I64_extend_i32_u(dk) | -2212217395085312
	goto ap
c1:
	fg = 9221120237041090560
	goto c2
aq:
	jt = 0
	di = Fn1738(m, jt, 4)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = di + ju
	fh = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(bI))) = base.F64_lt(L, float64(0))
	if uint64(fh) < 4294967296 {
		goto c7
	}
	dj = 2
c8:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dj
	dk = di
	goto c6
c7:
	dj = 1
	goto c8
c3:
	fi = -2243003720663040
	goto c4
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aZ
	rm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rp
	Fn529(m, b+3520, b+24, 94096, b+8, 1229448, 1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto ax
az:
	dm = int32(rq)
	m.G0 = b
	dn = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = b + 2940
	dp = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if dp == 0 {
		goto ar
	}
	if do == 0 {
		goto ar
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if jD == do {
		goto c9
	}
	bK = 0
da:
	if bK != 0 {
		jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		b2 = bK
		d = jK
		c = jL
		e = jJ
		f = jI
		g = jH
		j = rr
		h = jG
		i = jF
		D = jE
		b3 = dn
		goto as
	}
	Fn22(m, bJ, dn)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	bK = dp
	goto da
ay:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto c
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var nk, b, nl, nm, nn, ax, O, no, np, nq, G, c5, c6, nr, ay, ns int32
	var H, c7, c8, nt, az, nu, I, c9, da, nv, aA, S, P, nw, J, db int32
	var dc, nx, aB, T, Q, ny, K, dd, de, nz, aC, U, R, nA, L, df int32
	var dg, nB, aD, nC, dh, di, dj, b3, aE, nD, nE, nF, V, aF, dk, nG int32
	var dl, nH, b4, dm, dn, nI, nJ, do, nK, nL, nM, nN, nO, dp, nP, nQ int32
	var nR, dq, dr, ds, b5, aG, nS, nT, nU, W, aH, nV, dt, nW, b6, du int32
	var dv, nX, nY, dw, nZ, n0, n1, n2, n3, dx, n4, n5, n6, n7, n8, dy int32
	var dz, dA, b7, aI, n9, oa, ob, X, aJ, oc, dB, od, b8, dC, dD, oe int32
	var of, dE, og, oh, oi, oj, ok, ol, om, dF, on, oo, op, dG, dH, dI int32
	var b9, aK, oq, or, os, Y, aL, ot, dJ, ou, ca, dK, dL, ov, ow, dM int32
	var ox, oy, oz, oA, oB, dN, oC, oD, oE, dO, dP, dQ, cb, aM, oF, oG int32
	var oH, Z, aN, oI, dR, oJ, cc, dS, dT, oK, oL, dU, oM, oN, oO, oP int32
	var oQ, dV, oR, oS, oT, dW, dX, dY, cd, aO, oU, oV, oW, aa, aP, oX int32
	var dZ, oY, ce, d0, d1, oZ, o0, d2, o1, o2, o3, o4, o5, d3, o6, o7 int32
	var o8, o9, pa, d4, d5, d6, cf, aQ, pb, pc, pd, ab, aR, pe, d7, pf int32
	var cg, d8, d9, pg, ph, ea, pi, pj, pk, pl, pm, pn, po, eb, pp, pq int32
	var pr, ec, ed, ee, ch, aS, ps, pt, pu, ac, aT, pv, ef, pw, ci, eg int32
	var eh, px, py, ei, pz, pA, pB, pC, pD, ej, pE, pF, pG, ek, el, em int32
	var cj, aU, pH, pI, pJ, ad, aV, pK, en, pL, ck, eo, ep, pM, pN, eq int32
	var pO, pP, pQ, pR, pS, er, pT, pU, pV, es, et, eu, cl, aW, pW, pX int32
	var pY, ae, aX, ev, pZ, ew, p0, cm, ex, ey, p1, p2, ez, p3, p4, p5 int32
	var p6, p7, eA, p8, p9, qa, qb, qc, eB, eC, eD, cn, aY, qd, qe, qf int32
	var af, aZ, eE, qg, eF, qh, co, eG, eH, qi, qj, eI, qk, ql, qm, qn int32
	var qo, qp, qq, eJ, qr, qs, qt, eK, eL, eM, cp, a0, qu, qv, qw, ag int32
	var a1, eN, qx, eO, qy, cq, eP, eQ, qz, qA, eR, qB, qC, qD, qE, qF int32
	var eS, qG, qH, qI, eT, eU, eV, cr, a2, qJ, qK, qL, ah, a3, eW, qM int32
	var eX, qN, cs, eY, eZ, qO, qP, e0, qQ, qR, qS, qT, qU, e1, qV, qW int32
	var qX, e2, e3, e4, ct, a4, qY, qZ, q0, ai, a5, e5, q1, e6, q2, cu int32
	var e7, e8, q3, q4, e9, q5, q6, q7, q8, q9, fa, ra, rb, rc, rd, re int32
	var fb, fc, fd, cv, a6, rf, rg, rh, aj, a7, fe, ri, ff, rj, cw, fg int32
	var fh, rk, rl, fi, rm, rn, ro, rp, rq, rr, rs, fj, rt, ru, rv, fk int32
	var fl, fm, cx, a8, rw, rx, ry, ak, a9, fn, rz, fo, rA, cy, fp, fq int32
	var rB, rC, fr, rD, rE, rF, rG, rH, fs, rI, rJ, rK, ft, fu, fv, cz int32
	var ba, rL, rM, rN, al, bb, fw, rO, fx, rP, cA, fy, fz, rQ, rR, fA int32
	var rS, rT, rU, rV, rW, fB, rX, rY, rZ, fC, fD, fE, cB, bc, r0, r1 int32
	var r2, am, bd, fF, r3, fG, r4, cC, fH, fI, r5, r6, fJ, r7, r8, r9 int32
	var sa, sb, fK, sc, sd, se, sf, sg, fL, fM, fN, cD, be, sh, si, sj int32
	var an, bf, fO, sk, fP, sl, cE, fQ, fR, sm, sn, fS, so, sp, sq, sr int32
	var ss, st, su, fT, sv, sw, sx, fU, fV, fW, cF, bg, sy, sz, sA, ao int32
	var bh, fX, sB, fY, sC, cG, fZ, f0, sD, sE, f1, sF, sG, sH, sI, sJ int32
	var f2, sK, sL, sM, f3, f4, f5, cH, bi, sN, sO, sP, ap, bj, f6, sQ int32
	var f7, sR, cI, f8, f9, sS, sT, ga, sU, sV, sW, sX, sY, gb, sZ, s0 int32
	var s1, gc, gd, ge, cJ, bk, s2, s3, s4, aq, bl, gf, s5, gg, s6, cK int32
	var gh, gi, s7, s8, gj, s9, ta, tb, tc, td, gk, te, tf, tg, th, ti int32
	var gl, gm, gn, cL, bm, tj, tk, tl, ar, bn, gp, tm, gq, tn, cM, gr int32
	var gs, to, tp, gt, tq, tr, ts, tt, tu, tv, tw, gu, tx, ty, tz, gv int32
	var gw, gx, cN, bo, tA, tB, tC, as, bp, gy, tD, gz, tE, cO, gA, gB int32
	var tF, tG, gC, tH, tI, tJ, tK, tL, gD, tM, tN, tO, gE, gF, gG, cP int32
	var bq, tP, tQ, tR, at, br, gH, tS, gI, tT, cQ, gJ, gK, tU, tV, gL int32
	var tW, tX, tY, tZ, t0, gM, t1, t2, t3, gN, gO, gP, cR, bs, t4, t5 int32
	var t6, bt, bu, t7, t8, t9, ua, ub, gQ, uc, ud, ue, uf, ug, gR, gS int32
	var gT, cS, bv, uh, ui, uj, au, bw, gU, uk, gV, ul, cT, gW, gX, um int32
	var un, gY, uo, up, uq, ur, us, ut, uu, gZ, uv, uw, ux, g0, g1, g2 int32
	var cU, bx, uy, uz, uA, av, by, g3, uB, g4, uC, cV, g5, g6, uD, uE int32
	var g7, uF, uG, uH, uI, uJ, g8, uK, uL, uM, g9, ha, hb, cW, bz, uN int32
	var uO, uP, bA, bB, hc, uQ, uR, uS int32
	var c, uT, uU, hd, cX, uV, uW, he, hf, uX, uY, uZ, u0, u1, cY, u2 int64
	var u3, hg, hh, u4, u5, u6, u7, u8, cZ, u9, va, hi, hj, vb, vc, vd int64
	var ve, vf, c0, vg, vh, hk, hl, vi, vj, vk, vl, vm, c1, vn, vo, hm int64
	var hn, vp, vq, vr, vs, vt, c2, vu, vv, ho, hp, vw, vx, vy, vz, vA int64
	var hq, hr, hs, ht, hu, hv, hw, bC, hx, N, hy, hz, hA, vB, d, vC int64
	var vD, vE, vF, vG, vH, vI, vJ, hB, hC, hD, hE, vK, vL, hF, hG, hH int64
	var hI, hJ, hK, hL, bD, hM, hN, vM, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var hO, hP, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8 int64
	var v9, wa, wb, wc, wd, we, wf, wg, wh, wi, hQ, hR, hS, hT, hU, bE int64
	var hV, hW, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww int64
	var wx, wy, wz, wA, wB, wC, wD, hX, hY, wE, wF, wG, wH, wI, wJ, hZ int64
	var h0, wK, wL, wM, wN, wO, wP, wQ, wR, h1, h2, h3, h4, h5, bF, h6 int64
	var h7, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, h8, h9, w3, w4 int64
	var w5, w6, w7, w8, w9, xa, xb, xc, ia, ib, ic, id, xd, xe, xf, xg int64
	var ie, ig, ih, ii, ij, ik, il, bG, im, in, xh, xi, xj, xk, xl, xm int64
	var xn, xo, xp, xq, xr, io, ip, iq, ir, xs, xt, xu, xv, xw, xx, xy int64
	var xz, is, it, iu, iv, xA, xB, iw, ix, iy, iz, iA, iB, iC, bH, iD int64
	var iE, xC, xD, xE, xF, xG, xH, xI, xJ, xK, iF, iG, xL, xM, xN, xO int64
	var xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4 int64
	var x5, x6, x7, x8, iH, iI, iJ, iK, iL, bI, iM, iN, x9, ya, yb, yc int64
	var yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys int64
	var yt, iO, iP, yu, yv, yw, yx, yy, yz, iQ, iR, yA, yB, yC, yD, yE int64
	var yF, yG, yH, iS, iT, iU, iV, iW, bJ, iX, iY, yI, yJ, yK, yL, yM int64
	var yN, yO, yP, yQ, yR, yS, iZ, i0, yT, yU, yV, yW, yX, yY, yZ, y0 int64
	var y1, y2, i1, i2, i3, i4, y3, y4, y5, y6, i5, i6, i7, i8, i9, ja int64
	var jb, bK, jc, jd, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, je int64
	var jf, jg, jh, zi, zj, zk, zl, zm, zn, zo, zp, ji, jj, jk, jl, zq int64
	var zr, jm, jn, jo, jp, jq, jr, js, bL, jt, ju, zs, zt, zu, zv, zw int64
	var zx, zy, zz, zA, jv, jw, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK int64
	var zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, jx, jy int64
	var jz, jA, jB, bM, jC, jD, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8 int64
	var z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, jE, jF, Ak, Al, Am int64
	var An, Ao, Ap, jG, jH, Aq, Ar, As, At, Au, Av, Aw, Ax, jI, jJ, jK int64
	var jL, jM, bN, jN, jO, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI int64
	var jP, jQ, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, jR, jS, jT, jU int64
	var AT, AU, AV, AW, jV, jW, jX, jY, jZ, j0, j1, bO, j2, j3, AX, AY int64
	var AZ, A0, A1, A2, A3, A4, A5, A6, A7, j4, j5, j6, j7, A8, A9, Ba int64
	var Bb, Bc, Bd, Be, Bf, j8, j9, ka, kb, Bg, Bh, kc, kd, ke, kf, kg int64
	var kh, ki, bP, kj, kk, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, kl, km int64
	var Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG int64
	var BH, BI, BJ, BK, BL, BM, BN, BO, kn, ko, kp, kq, kr, bQ, ks, kt int64
	var BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4 int64
	var B5, B6, B7, B8, B9, ku, kv, Ca, Cb, Cc, Cd, Ce, Cf, kw, kx, Cg int64
	var Ch, Ci, Cj, Ck, Cl, Cm, Cn, ky, kz, kA, kB, kC, bR, kD, kE, Co int64
	var Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, kF, kG, Cz, CA, CB, CC int64
	var CD, CE, CF, CG, CH, CI, kH, kI, kJ, kK, CJ, CK, CL, CM, kL, kM int64
	var kN, kO, kP, kQ, kR, bS, kS, kT, CN, CO, CP, CQ, CR, CS, CT, CU int64
	var CV, CW, CX, kU, kV, kW, kX, CY, CZ, C0, C1, C2, C3, C4, C5, kY int64
	var kZ, k0, k1, C6, C7, k2, k3, k4, k5, k6, k7, k8, bT, k9, la, C8 int64
	var C9, Da, Db, Dc, Dd, De, Df, Dg, lb, lc, Dh, Di, Dj, Dk, Dl, Dm int64
	var Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC int64
	var DD, DE, ld, le, lf, lg, lh, bU, li, lj, DF, DG, DH, DI, DJ, DK int64
	var DL, DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, lk int64
	var ll, D0, D1, D2, D3, D4, D5, lm, ln, D6, D7, D8, D9, Ea, Eb, Ec int64
	var Ed, lo, lp, lq, lr, ls, bV, lt, lu, Ee, Ef, Eg, Eh, Ei, Ej, Ek int64
	var El, Em, En, Eo, lv, lw, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey int64
	var lx, ly, lz, lA, Ez, EA, EB, EC, lB, lC, lD, lE, lF, lG, lH, bW int64
	var lI, lJ, ED, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, lK, lL, lM int64
	var lN, EO, EP, EQ, ER, ES, ET, EU, EV, lO, lP, lQ, lR, EW, EX, lS int64
	var lT, lU, lV, lW, lX, lY, bX, lZ, l6, EY, EZ, E0, E1, E2, E3, E4 int64
	var E5, E6, l7, l8, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi int64
	var Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, l9, ma, mb, mc int64
	var md, bY, me, mf, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG int64
	var FH, FI, FJ, FK, FL, FM, FN, FO, FP, mg, mh, FQ, FR, FS, FT, FU int64
	var FV, mi, mj, FW, FX, FY, FZ, F0, F1, F2, F3, mk, ml, mm, mn, mo int64
	var bZ, mp, mq, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, mr, ms int64
	var Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, mt, mu, mv, mw, Gp, Gq int64
	var Gr, Gs, mx, my, mz, mA, mB, mC, mD, b0, mE, mF, Gt, Gu, Gv, Gw int64
	var Gx, Gy, Gz, GA, GB, GC, GD, mG, mH, mI, mJ, GE, GF, GG, GH, GI int64
	var GJ, GK, GL, mK, mL, mM, mN, GM, GN, mO, GO, GP, GQ, GR, GS, GT int64
	var GU, GV, GW, mP, mQ, mR, mS, GX, GY, GZ, G1, G2, G3, G4, G5, G6 int64
	var G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, mT, mU, mV int64
	var mW, mX, b1, mY, mZ, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu int64
	var Hv, Hw, Hx, Hy, Hz, HA, HB, HC, m0, m1, HD, HE, HF, HG, HH, HI int64
	var c3, c4, HJ, HK, HL, HM, HN, HO, HP, HQ, m2, m3, m4, m5, m6, b2 int64
	var m7, m8, HR, HS, HT, HU, HV, HW, HX, HY, HZ, H0, H1, m9, na, H2 int64
	var H3, H4, H5, H6, H7, H8, H9, Ia, Ib, nb, nc, nd, ne, Ic, Id, Ie int64
	var If, nf, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, ng, nh, ni int64
	var nj, Ir, Is, It, Iu, Iv, Iw int64
	var aw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ, IK, IL float64
	var IM, IN, IO, IP, IQ, IR, IS, IT, IU, e, IV, f, IW, g, IX, h float64
	var IY, i, IZ, j, I0, k, I1, l, I2, n, I3, o, I4, p, I5, q float64
	var I6, r, I7, s, I8, t, I9, u, Ja, v, Jb, w, Jc, x, Jd, y float64
	var Je, z, Jf, A, Jg, B, Jh, C, Ji, D, Jj, Jk, E, Jl, F, Jm float64
	_, _ = no, np
	nk = m.G0
	b = nk - 9504
	m.G0 = b
	if 33030144 <= uint32(b+7456) {
		goto L
	}
	nl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(nl-(b+7456)) < 131073 {
		goto L
	}
	Fn390(m, b+7456)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
L:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = c
	uT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = uU
	Fn1867(m, b+7440, b+5808, 85144, 1121880)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if hd != 1 {
		goto aO
	}
	if base.F64_eq(aw, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(aw, float64(1)) != 0 {
		goto c
	}
	if base.F64_eq(aw, float64(3)) != 0 {
		goto c
	}
	if base.F64_ne(aw, float64(2)) != 0 {
		goto d
	}
c:
	tZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tZ != 72 {
		goto aP
	}
	t0 = 0
	gM = *(*int32)(unsafe.Add(a, _consts[0]))
	Jj = *(*float64)(unsafe.Add(a, uint32(l2)))
	t1 = *(*int32)(unsafe.Add(a, uint32(gM+base.I32_trunc_sat_f64_u(Jj))+12))
	if t1 == t0 {
		goto aQ
	}
	GI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = GL
	Fn1867(m, b+7376, b+672, 68168, 1121952)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	mK = 4680589113605226496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mK
	mL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mM
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = GM
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = GN
	Fn1159(m, b+7408, b+656, b+640, b+624)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
aR:
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = GR
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = GS
aS:
	ua = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ua != 72 {
		goto aT
	}
	ub = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Jk = *(*float64)(unsafe.Add(a, uint32(l2)))
	uc = *(*int32)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(Jk))+12))
	if uc == ub {
		goto aU
	}
	GZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G3
	Fn1867(m, b+7360, b+496, 68168, 1122024)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G6
	G7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G7
	Fn1867(m, b+7328, b+480, 85192, 1122096)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Hd
	Fn1159(m, b+7392, b+464, b+448, b+432)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
aV:
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Hn
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Ho
aW:
	m0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = m0
	m1 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = m1
	HD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = HD
	HE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = HE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = m0
	Fn1172(m, l3, b+352, b+336)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ut != 72 {
		goto aX
	}
	uu = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Jl = *(*float64)(unsafe.Add(a, uint32(l2)))
	uv = *(*int32)(unsafe.Add(a, uint32(gZ+base.I32_trunc_sat_f64_u(Jl))+12))
	if uv == uu {
		goto aY
	}
	HF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = HI
	Fn1867(m, b+7120, b+256, 68168, 1122240)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c3
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = HK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	HL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = HM
	Fn1159(m, b+7120, b+240, b+224, b+208)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = HO
aZ:
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = HW
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = HX
a0:
	uI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uI != 72 {
		goto a1
	}
	uJ = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Jm = *(*float64)(unsafe.Add(a, uint32(l2)))
	uK = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(Jm))+12))
	if uK == uJ {
		goto a2
	}
	H8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ia
	Ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Ib
	Fn1867(m, b+7120, b+80, 68168, 1122312)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = nc
	nd = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = nd
	ne = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nb
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Id
	Fn1159(m, b+7120, b+64, b+48, b+32)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = If
a3:
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Im
b:
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Iw
	m.G0 = b + 9504
	return
a:
	return
d:
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = cX
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = uW
	he = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = cX
	nq = m.G0
	G = nq - 32
	m.G0 = G
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if hf != cX {
		goto a4
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	Ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	Iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	ay = base.B2i32(uX == 1) & base.F64_eq(Ix, Iy)
e:
	m.G0 = G + 32
	if ay != 0 {
		goto a5
	}
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = cY
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = u3
	hg = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cY
	ns = m.G0
	H = ns - 32
	m.G0 = H
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if hh != cY {
		goto a6
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	IB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	IC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	az = base.B2i32(u4 == 1) & base.F64_eq(IB, IC)
f:
	m.G0 = H + 32
	if az != 0 {
		goto a7
	}
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = cZ
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = va
	hi = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cZ
	nu = m.G0
	I = nu - 32
	m.G0 = I
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if hj != cZ {
		goto a8
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	IF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	IG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	aA = base.B2i32(vb == 1) & base.F64_eq(IF, IG)
g:
	m.G0 = I + 32
	if aA != 0 {
		goto a9
	}
	c0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = c0
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = vh
	hk = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c0
	S = b + 3344
	P = b + 3328
	nw = m.G0
	J = nw - 32
	m.G0 = J
	hl = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if hl != c0 {
		goto ba
	}
	vi = *(*int64)(unsafe.Add(a, uint32(P)+8))
	IJ = *(*float64)(unsafe.Add(a, uint32(S)))
	IK = *(*float64)(unsafe.Add(a, uint32(P)))
	aB = base.B2i32(vi == 1) & base.F64_eq(IJ, IK)
h:
	m.G0 = J + 32
	if aB != 0 {
		goto bb
	}
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = c1
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = vo
	hm = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c1
	T = b + 2528
	Q = b + 2512
	ny = m.G0
	K = ny - 32
	m.G0 = K
	hn = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if hn != c1 {
		goto bc
	}
	vp = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	IN = *(*float64)(unsafe.Add(a, uint32(T)))
	IO = *(*float64)(unsafe.Add(a, uint32(Q)))
	aC = base.B2i32(vp == 1) & base.F64_eq(IN, IO)
i:
	m.G0 = K + 32
	if aC != 0 {
		goto bd
	}
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c2
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = vv
	ho = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c2
	U = b + 1712
	R = b + 1696
	nA = m.G0
	L = nA - 32
	m.G0 = L
	hp = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if hp != c2 {
		goto be
	}
	vw = *(*int64)(unsafe.Add(a, uint32(R)+8))
	IR = *(*float64)(unsafe.Add(a, uint32(U)))
	IS = *(*float64)(unsafe.Add(a, uint32(R)))
	aD = base.B2i32(vw == 1) & base.F64_eq(IR, IS)
j:
	m.G0 = L + 32
	if aD != 0 {
		goto bf
	}
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = 72
	di = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[48]))))
	b3 = di * 12
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[49])))
	nD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[50])))
	if uint32(nD) <= uint32(aE) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[49]))) = aE + dj
	nE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(nE+int32(uint32(aE)>>4)))) = uint8(dh)
	V = aE
bh:
	aF = nC + V
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = V + 16
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	hq = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = hq
	hr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hq
	dk = b + 896
	e = *(*float64)(unsafe.Add(a, uint32(dk)))
	hs = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	ht = hs + -1
	if 3 < uint64(ht) {
		goto k
	}
	switch base.I32_wrap_i64(ht) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bi
	}
	hu = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(hu) {
		goto bj
	}
	hv = hu
bk:
	bC = hv
M:
	nI = 0
	nJ = *(*int32)(unsafe.Add(a, _consts[0]))
	do = nJ + V
	*(*int32)(unsafe.Add(a, uint32(do))) = 1
	if bC == 0 {
		goto bl
	}
	hx = bC
bm:
	*(*int64)(unsafe.Add(a, uint32(do+nI)+16)) = hx
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = N
	hy = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = N
	hz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = hz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = base.F64_convert_i32_u(V)
	hA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vB
	Fn214(m, b+7424, b+880, b+864, b+848, b+832)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = vD
	Fn471(m, b+5872, b+816, b+800, b+784, b+768)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = vF
	Fn1756(m, b+752)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	ax = base.I32_trunc_sat_f64_u(aw)
	O = base.I32_wrap_i64(hd)
	no = base.B2i32(O != 1)
	if O != 1 {
		goto bn
	}
	if ax == 0 {
		goto c
	}
bn:
	if O != 1 {
		goto bo
	}
	if ax == 1 {
		goto c
	}
bo:
	np = base.B2i32(O != 1)
	if O != 1 {
		goto bp
	}
	if ax == 3 {
		goto c
	}
bp:
	if O != 1 {
		goto d
	}
	if ax == 2 {
		goto c
	}
	goto d
bf:
	sX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sX != 72 {
		goto bq
	}
	sY = 0
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	Jf = *(*float64)(unsafe.Add(a, uint32(l2)))
	sZ = *(*int32)(unsafe.Add(a, uint32(gb+base.I32_trunc_sat_f64_u(Jf))+12))
	if sZ == sY {
		goto br
	}
	ES = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = EV
	Fn1867(m, b+7376, b+1616, 68168, 1124544)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	lO = 4680606156035457024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = lO
	lP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lQ
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = EX
	Fn1159(m, b+7408, b+1600, b+1584, b+1568)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
bs:
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = E2
bt:
	tc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tc != 72 {
		goto bu
	}
	td = 0
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	Jg = *(*float64)(unsafe.Add(a, uint32(l2)))
	te = *(*int32)(unsafe.Add(a, uint32(gk+base.I32_trunc_sat_f64_u(Jg))+12))
	if te == td {
		goto bv
	}
	Fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Fe
	Fn1867(m, b+7360, b+1424, 68168, 1124616)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Fi
	Fn1867(m, b+7328, b+1408, 85192, 1124688)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Fo
	Fn1159(m, b+7392, b+1392, b+1376, b+1360)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
bw:
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Fz
bx:
	mg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = mg
	mh = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = mh
	FQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = FR
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mg
	Fn1172(m, l3, b+1280, b+1264)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tv != 72 {
		goto by
	}
	tw = 0
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	Jh = *(*float64)(unsafe.Add(a, uint32(l2)))
	tx = *(*int32)(unsafe.Add(a, uint32(gu+base.I32_trunc_sat_f64_u(Jh))+12))
	if tx == tw {
		goto bz
	}
	FS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = FT
	FU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = FV
	Fn1867(m, b+7344, b+1184, 68168, 1124832)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mi
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = FZ
	Fn1159(m, b+7120, b+1168, b+1152, b+1136)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = F1
bA:
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Ga
bB:
	tK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tK != 72 {
		goto bC
	}
	tL = 0
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	Ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	tM = *(*int32)(unsafe.Add(a, uint32(gD+base.I32_trunc_sat_f64_u(Ji))+12))
	if tM == tL {
		goto bD
	}
	Gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Go
	Fn1867(m, b+7120, b+1008, 68168, 1124904)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = mu
	mv = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = mv
	mw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mt
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Gq
	Fn1159(m, b+7120, b+992, b+976, b+960)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Gr
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Gs
bE:
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Gz
	goto b
bd:
	rV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if rV != 72 {
		goto bF
	}
	rW = 0
	fB = *(*int32)(unsafe.Add(a, _consts[0]))
	Jb = *(*float64)(unsafe.Add(a, uint32(l2)))
	rX = *(*int32)(unsafe.Add(a, uint32(fB+base.I32_trunc_sat_f64_u(Jb))+12))
	if rX == rW {
		goto bG
	}
	C2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = C5
	Fn1867(m, b+7376, b+2432, 68168, 1124112)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	kY = 4680603957012201472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = kY
	kZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = k0
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = C7
	Fn1159(m, b+7408, b+2416, b+2400, b+2384)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
bH:
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Dc
bI:
	sa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sa != 72 {
		goto bJ
	}
	sb = 0
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	Jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	sc = *(*int32)(unsafe.Add(a, uint32(fK+base.I32_trunc_sat_f64_u(Jc))+12))
	if sc == sb {
		goto bK
	}
	Dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Do
	Fn1867(m, b+7360, b+2240, 68168, 1124184)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Ds
	Fn1867(m, b+7328, b+2224, 85192, 1124256)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Dy
	Fn1159(m, b+7392, b+2208, b+2192, b+2176)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
bL:
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = DJ
bM:
	lk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = lk
	ll = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ll
	D0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = D1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lk
	Fn1172(m, l3, b+2096, b+2080)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	st = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if st != 72 {
		goto bN
	}
	su = 0
	fT = *(*int32)(unsafe.Add(a, _consts[0]))
	Jd = *(*float64)(unsafe.Add(a, uint32(l2)))
	sv = *(*int32)(unsafe.Add(a, uint32(fT+base.I32_trunc_sat_f64_u(Jd))+12))
	if sv == su {
		goto bO
	}
	D2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = D3
	D4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = D5
	Fn1867(m, b+7344, b+2000, 68168, 1124400)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lm
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = D9
	Fn1159(m, b+7120, b+1984, b+1968, b+1952)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Eb
bP:
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Ek
bQ:
	sI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sI != 72 {
		goto bR
	}
	sJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Je = *(*float64)(unsafe.Add(a, uint32(l2)))
	sK = *(*int32)(unsafe.Add(a, uint32(f2+base.I32_trunc_sat_f64_u(Je))+12))
	if sK == sJ {
		goto bS
	}
	Ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Ey
	Fn1867(m, b+7120, b+1824, 68168, 1124472)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ly
	lz = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = lz
	lA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lx
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = EA
	Fn1159(m, b+7120, b+1808, b+1792, b+1776)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = EC
bT:
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = EJ
	goto b
bb:
	qT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qT != 72 {
		goto bU
	}
	qU = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	I7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	qV = *(*int32)(unsafe.Add(a, uint32(e1+base.I32_trunc_sat_f64_u(I7))+12))
	if qV == qU {
		goto bV
	}
	Bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Bf
	Fn1867(m, b+7376, b+3248, 68168, 1123680)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	j8 = 4680601757988945920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = j8
	j9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ka
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Bh
	Fn1159(m, b+7408, b+3232, b+3216, b+3200)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
bW:
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Bm
bX:
	q8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q8 != 72 {
		goto bY
	}
	q9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	I8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ra = *(*int32)(unsafe.Add(a, uint32(fa+base.I32_trunc_sat_f64_u(I8))+12))
	if ra == q9 {
		goto bZ
	}
	Bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = By
	Fn1867(m, b+7360, b+3056, 68168, 1123752)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = BC
	Fn1867(m, b+7328, b+3040, 85192, 1123824)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = BI
	Fn1159(m, b+7392, b+3024, b+3008, b+2992)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
b0:
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = BT
b1:
	ku = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = ku
	kv = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = kv
	Ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Cb
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ku
	Fn1172(m, l3, b+2912, b+2896)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if rr != 72 {
		goto b2
	}
	rs = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	I9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	rt = *(*int32)(unsafe.Add(a, uint32(fj+base.I32_trunc_sat_f64_u(I9))+12))
	if rt == rs {
		goto b3
	}
	Cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Cf
	Fn1867(m, b+7344, b+2816, 68168, 1123968)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kw
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Cj
	Fn1159(m, b+7120, b+2800, b+2784, b+2768)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Cl
b4:
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Cu
b5:
	rG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if rG != 72 {
		goto b6
	}
	rH = 0
	fs = *(*int32)(unsafe.Add(a, _consts[0]))
	Ja = *(*float64)(unsafe.Add(a, uint32(l2)))
	rI = *(*int32)(unsafe.Add(a, uint32(fs+base.I32_trunc_sat_f64_u(Ja))+12))
	if rI == rH {
		goto b7
	}
	CF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = CI
	Fn1867(m, b+7120, b+2640, 68168, 1124040)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = kI
	kJ = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = kJ
	kK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kH
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = CK
	Fn1159(m, b+7120, b+2624, b+2608, b+2592)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = CM
b8:
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = CT
	goto b
a9:
	pR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pR != 72 {
		goto b9
	}
	pS = 0
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	I3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	pT = *(*int32)(unsafe.Add(a, uint32(er+base.I32_trunc_sat_f64_u(I3))+12))
	if pT == pS {
		goto ca
	}
	zm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = zp
	Fn1867(m, b+7376, b+4064, 68168, 1123248)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	ji = 4680600108721504256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ji
	jj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = jk
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = zr
	Fn1159(m, b+7408, b+4048, b+4032, b+4016)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
cb:
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = zw
cc:
	p6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p6 != 72 {
		goto cd
	}
	p7 = 0
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	I4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	p8 = *(*int32)(unsafe.Add(a, uint32(eA+base.I32_trunc_sat_f64_u(I4))+12))
	if p8 == p7 {
		goto ce
	}
	zF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = zI
	Fn1867(m, b+7360, b+3872, 68168, 1123320)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = zM
	Fn1867(m, b+7328, b+3856, 85192, 1123392)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = zS
	Fn1159(m, b+7392, b+3840, b+3824, b+3808)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
cf:
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = z3
cg:
	jE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = jE
	jF = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = jF
	Ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Al
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = jE
	Fn1172(m, l3, b+3728, b+3712)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	qp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qp != 72 {
		goto ch
	}
	qq = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	I5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	qr = *(*int32)(unsafe.Add(a, uint32(eJ+base.I32_trunc_sat_f64_u(I5))+12))
	if qr == qq {
		goto ci
	}
	Am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Ap
	Fn1867(m, b+7344, b+3632, 68168, 1123536)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jG
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = As
	At = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = At
	Fn1159(m, b+7120, b+3616, b+3600, b+3584)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Av
cj:
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = AE
ck:
	qE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qE != 72 {
		goto cl
	}
	qF = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	I6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	qG = *(*int32)(unsafe.Add(a, uint32(eS+base.I32_trunc_sat_f64_u(I6))+12))
	if qG == qF {
		goto cm
	}
	AP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = AS
	Fn1867(m, b+7120, b+3456, 68168, 1123608)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = jS
	jT = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = jT
	jU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jR
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = AU
	Fn1159(m, b+7120, b+3440, b+3424, b+3408)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = AW
cn:
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = A3
	goto b
a7:
	oP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if oP != 72 {
		goto co
	}
	oQ = 0
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	IZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	oR = *(*int32)(unsafe.Add(a, uint32(dV+base.I32_trunc_sat_f64_u(IZ))+12))
	if oR == oQ {
		goto cp
	}
	xw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xz
	Fn1867(m, b+7376, b+4880, 68168, 1122816)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	is = 4680596260430807040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = is
	it = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = is
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = iu
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = xB
	Fn1159(m, b+7408, b+4864, b+4848, b+4832)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
cq:
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = xG
cr:
	o4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o4 != 72 {
		goto cs
	}
	o5 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	I0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	o6 = *(*int32)(unsafe.Add(a, uint32(d3+base.I32_trunc_sat_f64_u(I0))+12))
	if o6 == o5 {
		goto ct
	}
	xP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = xS
	Fn1867(m, b+7360, b+4688, 68168, 1122888)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = xW
	Fn1867(m, b+7328, b+4672, 85192, 1122960)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = x2
	Fn1159(m, b+7392, b+4656, b+4640, b+4624)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
cu:
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = yd
cv:
	iO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = iO
	iP = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = iP
	yu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = yv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = iO
	Fn1172(m, l3, b+4544, b+4528)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pn != 72 {
		goto cw
	}
	po = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	I1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	pp = *(*int32)(unsafe.Add(a, uint32(eb+base.I32_trunc_sat_f64_u(I1))+12))
	if pp == po {
		goto cx
	}
	yw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = yz
	Fn1867(m, b+7344, b+4448, 68168, 1123104)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = iQ
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = yD
	Fn1159(m, b+7120, b+4432, b+4416, b+4400)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = yF
cy:
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = yO
cz:
	pC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pC != 72 {
		goto cA
	}
	pD = 0
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	I2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	pE = *(*int32)(unsafe.Add(a, uint32(ej+base.I32_trunc_sat_f64_u(I2))+12))
	if pE == pD {
		goto cB
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y2
	Fn1867(m, b+7120, b+4272, 68168, 1123176)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = i2
	i3 = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = i3
	i4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = i1
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = y4
	Fn1159(m, b+7120, b+4256, b+4240, b+4224)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = y6
cC:
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zd
	goto b
a5:
	nN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nN != 72 {
		goto cD
	}
	nO = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	IV = *(*float64)(unsafe.Add(a, uint32(l2)))
	nP = *(*int32)(unsafe.Add(a, uint32(dp+base.I32_trunc_sat_f64_u(IV))+12))
	if nP == nO {
		goto cE
	}
	vG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = vJ
	Fn1867(m, b+7376, b+5696, 68168, 1122384)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	hB = 4680592412140109824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = hB
	hC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = hD
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = vL
	Fn1159(m, b+7408, b+5680, b+5664, b+5648)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
cF:
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = vQ
cG:
	n2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n2 != 72 {
		goto cH
	}
	n3 = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	IW = *(*float64)(unsafe.Add(a, uint32(l2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(IW))+12))
	if n4 == n3 {
		goto cI
	}
	vZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = v2
	Fn1867(m, b+7360, b+5504, 68168, 1122456)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = v6
	Fn1867(m, b+7328, b+5488, 85192, 1122528)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = wc
	Fn1159(m, b+7392, b+5472, b+5456, b+5440)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
cJ:
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = wn
cK:
	hX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = hX
	hY = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = hY
	wE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = wF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = hX
	Fn1172(m, l3, b+5360, b+5344)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ol != 72 {
		goto cL
	}
	om = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	IX = *(*float64)(unsafe.Add(a, uint32(l2)))
	on = *(*int32)(unsafe.Add(a, uint32(dF+base.I32_trunc_sat_f64_u(IX))+12))
	if on == om {
		goto cM
	}
	wG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = wJ
	Fn1867(m, b+7344, b+5264, 68168, 1122672)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = hZ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = wN
	Fn1159(m, b+7120, b+5248, b+5232, b+5216)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = wP
cN:
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = wY
cO:
	oA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if oA != 72 {
		goto cP
	}
	oB = 0
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	IY = *(*float64)(unsafe.Add(a, uint32(l2)))
	oC = *(*int32)(unsafe.Add(a, uint32(dN+base.I32_trunc_sat_f64_u(IY))+12))
	if oC == oB {
		goto cQ
	}
	w9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = xc
	Fn1867(m, b+7120, b+5088, 68168, 1122744)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ib
	ic = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = ic
	id = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ia
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = xe
	Fn1159(m, b+7120, b+5072, b+5056, b+5040)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xg
cR:
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xn
	goto b
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	c6 = base.I32_wrap_i64(hf)
	if c6&-129 != 67 {
		goto cS
	}
	if c5&-129 == 67 {
		uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = uY
		uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = uZ
		u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
		*(*int64)(unsafe.Add(a, uint32(G))) = u0
		u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = u1
		nr = Fn1850(m, G+16, G)
		a = m.M
		ay = nr
		goto e
	}
cS:
	if c6 != c5 {
		ay = 0
		goto e
	}
	Iz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	IA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	ay = base.B2i32(base.I32_trunc_sat_f64_u(Iz) == base.I32_trunc_sat_f64_u(IA))
	goto e
a6:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	c8 = base.I32_wrap_i64(hh)
	if c8&-129 != 67 {
		goto cT
	}
	if c7&-129 == 67 {
		u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = u5
		u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = u6
		u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(H))) = u7
		u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = u8
		nt = Fn1850(m, H+16, H)
		a = m.M
		az = nt
		goto f
	}
cT:
	if c8 != c7 {
		az = 0
		goto f
	}
	ID = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	IE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	az = base.B2i32(base.I32_trunc_sat_f64_u(ID) == base.I32_trunc_sat_f64_u(IE))
	goto f
a8:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	da = base.I32_wrap_i64(hj)
	if da&-129 != 67 {
		goto cU
	}
	if c9&-129 == 67 {
		vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = vc
		vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = vd
		ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
		*(*int64)(unsafe.Add(a, uint32(I))) = ve
		vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = vf
		nv = Fn1850(m, I+16, I)
		a = m.M
		aA = nv
		goto g
	}
cU:
	if da != c9 {
		aA = 0
		goto g
	}
	IH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	II = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(IH) == base.I32_trunc_sat_f64_u(II))
	goto g
ba:
	db = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dc = base.I32_wrap_i64(hl)
	if dc&-129 != 67 {
		goto cV
	}
	if db&-129 == 67 {
		vj = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = vj
		vk = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = vk
		vl = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(J))) = vl
		vm = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = vm
		nx = Fn1850(m, J+16, J)
		a = m.M
		aB = nx
		goto h
	}
cV:
	if dc != db {
		aB = 0
		goto h
	}
	IL = *(*float64)(unsafe.Add(a, uint32(S)))
	IM = *(*float64)(unsafe.Add(a, uint32(P)))
	aB = base.B2i32(base.I32_trunc_sat_f64_u(IL) == base.I32_trunc_sat_f64_u(IM))
	goto h
bc:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	de = base.I32_wrap_i64(hn)
	if de&-129 != 67 {
		goto cW
	}
	if dd&-129 == 67 {
		vq = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = vq
		vr = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = vr
		vs = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(K))) = vs
		vt = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = vt
		nz = Fn1850(m, K+16, K)
		a = m.M
		aC = nz
		goto i
	}
cW:
	if de != dd {
		aC = 0
		goto i
	}
	IP = *(*float64)(unsafe.Add(a, uint32(T)))
	IQ = *(*float64)(unsafe.Add(a, uint32(Q)))
	aC = base.B2i32(base.I32_trunc_sat_f64_u(IP) == base.I32_trunc_sat_f64_u(IQ))
	goto i
be:
	df = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dg = base.I32_wrap_i64(hp)
	if dg&-129 != 67 {
		goto cX
	}
	if df&-129 == 67 {
		vx = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = vx
		vy = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = vy
		vz = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(L))) = vz
		vA = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = vA
		nB = Fn1850(m, L+16, L)
		a = m.M
		aD = nB
		goto j
	}
cX:
	if dg != df {
		aD = 0
		goto j
	}
	IT = *(*float64)(unsafe.Add(a, uint32(U)))
	IU = *(*float64)(unsafe.Add(a, uint32(R)))
	aD = base.B2i32(base.I32_trunc_sat_f64_u(IT) == base.I32_trunc_sat_f64_u(IU))
	goto j
bg:
	nF = Fn1760(m, dj, dh)
	a = m.M
	V = nF
	goto bh
k:
	bC = hs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto M
bi:
	if base.F64_ge(e, float64(0)) == 0 {
		goto cY
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
cY:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dn = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
cZ:
	bC = base.I64_extend_i32_u(dn) | -2212217395085312
	goto M
bj:
	hv = 9221120237041090560
	goto bk
N:
	nG = 0
	dl = Fn1738(m, nG, 4)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = dl + nH
	hw = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(b4))) = base.F64_lt(e, float64(0))
	if uint64(hw) < 4294967296 {
		goto c0
	}
	dm = 2
c1:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dm
	dn = dl
	goto cZ
c0:
	dm = 1
	goto c1
bl:
	hx = -2243003720663040
	goto bm
cD:
	vR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = vU
	Fn1867(m, b+7296, b+5760, 68168, 1264008)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	hO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = hO
	hP = 4680592412140109824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = hO
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = vY
	Fn1159(m, b+7424, b+5744, b+5728, b+5712)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto cG
cE:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dr = 72
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dq<<1)+uint32(_consts[48]))))
	b5 = dq * 12
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
	nS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	if uint32(nS) <= uint32(aG) {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49]))) = aG + ds
	nT = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(nT+int32(uint32(aG)>>4)))) = uint8(dr)
	W = aG
c3:
	aH = dp + W
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = W + 16
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	hF = 4680592412140109824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = hF
	hG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = hF
	f = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	hI = hH + -1
	if 3 < uint64(hI) {
		goto l
	}
	switch base.I32_wrap_i64(hI) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto c4
	}
	hJ = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(hJ) {
		goto c5
	}
	hK = hJ
c6:
	bD = hK
O:
	nX = 0
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = nY + W
	*(*int32)(unsafe.Add(a, uint32(dw))) = 1
	if bD == 0 {
		goto c7
	}
	hM = bD
c8:
	*(*int64)(unsafe.Add(a, uint32(dw+nX)+16)) = hM
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	hN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = hN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = base.F64_convert_i32_u(W)
	vM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	vN = *(*int64)(unsafe.Add(a, uint32(l2)))
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = vM
	Fn804(m, b+7408, b+5616, b+5600)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	goto cF
c2:
	nU = Fn1760(m, ds, dr)
	a = m.M
	W = nU
	goto c3
l:
	bD = hH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto O
c4:
	if base.F64_ge(f, float64(0)) == 0 {
		goto c9
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
c9:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	dv = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
da:
	bD = base.I64_extend_i32_u(dv) | -2212217395085312
	goto O
c5:
	hK = 9221120237041090560
	goto c6
P:
	nV = 0
	dt = Fn1738(m, nV, 4)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = dt + nW
	hL = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.F64_lt(f, float64(0))
	if uint64(hL) < 4294967296 {
		goto db
	}
	du = 2
dc:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = du
	dv = dt
	goto da
db:
	du = 1
	goto dc
c7:
	hM = -2243003720663040
	goto c8
cH:
	wo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = wr
	Fn1867(m, b+7120, b+5584, 68168, 1264080)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = wv
	Fn1867(m, b+7280, b+5568, 85192, 1264152)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = wB
	Fn1159(m, b+7120, b+5552, b+5536, b+5520)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = wD
	goto cK
cI:
	wd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = we
	Fn1867(m, b+7120, b+5424, 85192, 1122600)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = wg
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dz = 72
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dy<<1)+uint32(_consts[48]))))
	b7 = dy * 12
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[49])))
	n9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[50])))
	if uint32(n9) <= uint32(aI) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[49]))) = aI + dA
	oa = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(oa+int32(uint32(aI)>>4)))) = uint8(dz)
	X = aI
de:
	aJ = dx + X
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = wi
	g = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	hR = hQ + -1
	if 3 < uint64(hR) {
		goto m
	}
	switch base.I32_wrap_i64(hR) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto df
	}
	hS = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(hS) {
		goto dg
	}
	hT = hS
dh:
	bE = hT
Q:
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = of + X
	*(*int32)(unsafe.Add(a, uint32(dE))) = 1
	if bE == 0 {
		goto di
	}
	hV = bE
dj:
	*(*int64)(unsafe.Add(a, uint32(dE+oe)+16)) = hV
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	hW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = hW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = base.F64_convert_i32_u(X)
	wj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	wk = *(*int64)(unsafe.Add(a, uint32(l2)))
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = wk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = wj
	Fn804(m, b+7392, b+5392, b+5376)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	goto cJ
dd:
	ob = Fn1760(m, dA, dz)
	a = m.M
	X = ob
	goto de
m:
	bE = hQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto Q
df:
	if base.F64_ge(g, float64(0)) == 0 {
		goto dk
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
dk:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	dD = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
dl:
	bE = base.I64_extend_i32_u(dD) | -2212217395085312
	goto Q
dg:
	hT = 9221120237041090560
	goto dh
R:
	oc = 0
	dB = Fn1738(m, oc, 4)
	a = m.M
	od = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = dB + od
	hU = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = hU
	*(*int32)(unsafe.Add(a, uint32(b8))) = base.F64_lt(g, float64(0))
	if uint64(hU) < 4294967296 {
		goto dm
	}
	dC = 2
dn:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = dC
	dD = dB
	goto dl
dm:
	dC = 1
	goto dn
di:
	hV = -2243003720663040
	goto dj
cL:
	wZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = w2
	Fn1867(m, b+7120, b+5328, 68168, 1264224)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = h8
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = w6
	Fn1159(m, b+7120, b+5312, b+5296, b+5280)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = w8
	goto cO
cM:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dH = 72
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dG<<1)+uint32(_consts[48]))))
	b9 = dG * 12
	aK = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[49])))
	oq = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[50])))
	if uint32(oq) <= uint32(aK) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[49]))) = aK + dI
	or = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(or+int32(uint32(aK)>>4)))) = uint8(dH)
	Y = aK
dp:
	aL = dF + Y
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	wQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = wR
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	h2 = h1 + -1
	if 3 < uint64(h2) {
		goto n
	}
	switch base.I32_wrap_i64(h2) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto dq
	}
	h3 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(h3) {
		goto dr
	}
	h4 = h3
ds:
	bF = h4
S:
	ov = 0
	ow = *(*int32)(unsafe.Add(a, _consts[0]))
	dM = ow + Y
	*(*int32)(unsafe.Add(a, uint32(dM))) = 1
	if bF == 0 {
		goto dt
	}
	h6 = bF
du:
	*(*int64)(unsafe.Add(a, uint32(dM+ov)+16)) = h6
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	h7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = h7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = base.F64_convert_i32_u(Y)
	wS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	wT = *(*int64)(unsafe.Add(a, uint32(l2)))
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = wT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = wS
	Fn804(m, b+7120, b+5184, b+5168)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = wW
	goto cN
do:
	os = Fn1760(m, dI, dH)
	a = m.M
	Y = os
	goto dp
n:
	bF = h1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto S
dq:
	if base.F64_ge(h, float64(0)) == 0 {
		goto dv
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
dv:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	dL = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
dw:
	bF = base.I64_extend_i32_u(dL) | -2212217395085312
	goto S
dr:
	h4 = 9221120237041090560
	goto ds
T:
	ot = 0
	dJ = Fn1738(m, ot, 4)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = dJ + ou
	h5 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = h5
	*(*int32)(unsafe.Add(a, uint32(ca))) = base.F64_lt(h, float64(0))
	if uint64(h5) < 4294967296 {
		goto dx
	}
	dK = 2
dy:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dK
	dL = dJ
	goto dw
dx:
	dK = 1
	goto dy
dt:
	h6 = -2243003720663040
	goto du
cP:
	xo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = xr
	Fn1867(m, b+7120, b+5152, 68168, 1264296)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ip
	iq = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = iq
	ir = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = io
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = xt
	Fn1159(m, b+7120, b+5136, b+5120, b+5104)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xv
	goto b
cQ:
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dP = 72
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dO<<1)+uint32(_consts[48]))))
	cb = dO * 12
	aM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[49])))
	oF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[50])))
	if uint32(oF) <= uint32(aM) {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[49]))) = aM + dQ
	oG = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(oG+int32(uint32(aM)>>4)))) = uint8(dP)
	Z = aM
dA:
	aN = dN + Z
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	ie = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = ie
	ig = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ie
	i = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	ii = ih + -1
	if 3 < uint64(ii) {
		goto o
	}
	switch base.I32_wrap_i64(ii) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto dB
	}
	ij = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ij) {
		goto dC
	}
	ik = ij
dD:
	bG = ik
U:
	oK = 0
	oL = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = oL + Z
	*(*int32)(unsafe.Add(a, uint32(dU))) = 1
	if bG == 0 {
		goto dE
	}
	im = bG
dF:
	*(*int64)(unsafe.Add(a, uint32(dU+oK)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	in = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = in
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = base.F64_convert_i32_u(Z)
	xh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	xi = *(*int64)(unsafe.Add(a, uint32(l2)))
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = in
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xh
	Fn804(m, b+7120, b+5008, b+4992)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xl
	goto cR
dz:
	oH = Fn1760(m, dQ, dP)
	a = m.M
	Z = oH
	goto dA
o:
	bG = ih<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto U
dB:
	if base.F64_ge(i, float64(0)) == 0 {
		goto dG
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto o
	}
dG:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	dT = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
dH:
	bG = base.I64_extend_i32_u(dT) | -2212217395085312
	goto U
dC:
	ik = 9221120237041090560
	goto dD
V:
	oI = 0
	dR = Fn1738(m, oI, 4)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = dR + oJ
	il = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(cc))) = base.F64_lt(i, float64(0))
	if uint64(il) < 4294967296 {
		goto dI
	}
	dS = 2
dJ:
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = dS
	dT = dR
	goto dH
dI:
	dS = 1
	goto dJ
dE:
	im = -2243003720663040
	goto dF
co:
	xH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xK
	Fn1867(m, b+7296, b+4944, 68168, 1264368)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	iF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = iF
	iG = 4680596260430807040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iF
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = xO
	Fn1159(m, b+7424, b+4928, b+4912, b+4896)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto cr
cp:
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	dX = 72
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[48]))))
	cd = dW * 12
	aO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[49])))
	oU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[50])))
	if uint32(oU) <= uint32(aO) {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[49]))) = aO + dY
	oV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(oV+int32(uint32(aO)>>4)))) = uint8(dX)
	aa = aO
dL:
	aP = dV + aa
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	iw = 4680596260430807040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = iw
	ix = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iw
	j = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	iz = iy + -1
	if 3 < uint64(iz) {
		goto p
	}
	switch base.I32_wrap_i64(iz) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto dM
	}
	iA = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(iA) {
		goto dN
	}
	iB = iA
dO:
	bH = iB
W:
	oZ = 0
	o0 = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = o0 + aa
	*(*int32)(unsafe.Add(a, uint32(d2))) = 1
	if bH == 0 {
		goto dP
	}
	iD = bH
dQ:
	*(*int64)(unsafe.Add(a, uint32(d2+oZ)+16)) = iD
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	iE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = iE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(aa)
	xC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	xD = *(*int64)(unsafe.Add(a, uint32(l2)))
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = xE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = xD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = xC
	Fn804(m, b+7408, b+4800, b+4784)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto cq
dK:
	oW = Fn1760(m, dY, dX)
	a = m.M
	aa = oW
	goto dL
p:
	bH = iy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto W
dM:
	if base.F64_ge(j, float64(0)) == 0 {
		goto dR
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto p
	}
dR:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
dS:
	bH = base.I64_extend_i32_u(d1) | -2212217395085312
	goto W
dN:
	iB = 9221120237041090560
	goto dO
X:
	oX = 0
	dZ = Fn1738(m, oX, 4)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = dZ + oY
	iC = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.F64_lt(j, float64(0))
	if uint64(iC) < 4294967296 {
		goto dT
	}
	d0 = 2
dU:
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = d0
	d1 = dZ
	goto dS
dT:
	d0 = 1
	goto dU
dP:
	iD = -2243003720663040
	goto dQ
cs:
	ye = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = yh
	Fn1867(m, b+7120, b+4768, 68168, 1264440)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = yl
	Fn1867(m, b+7280, b+4752, 85192, 1264512)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = yr
	Fn1159(m, b+7120, b+4736, b+4720, b+4704)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = yt
	goto cv
ct:
	x3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x4
	Fn1867(m, b+7120, b+4608, 85192, 1123032)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = x6
	d4 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	d5 = 72
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d4<<1)+uint32(_consts[48]))))
	cf = d4 * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[49])))
	pb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[50])))
	if uint32(pb) <= uint32(aQ) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[49]))) = aQ + d6
	pc = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(pc+int32(uint32(aQ)>>4)))) = uint8(d5)
	ab = aQ
dW:
	aR = d3 + ab
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ab + 16
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = x8
	k = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	iI = iH + -1
	if 3 < uint64(iI) {
		goto q
	}
	switch base.I32_wrap_i64(iI) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto dX
	}
	iJ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(iJ) {
		goto dY
	}
	iK = iJ
dZ:
	bI = iK
Y:
	pg = 0
	ph = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = ph + ab
	*(*int32)(unsafe.Add(a, uint32(ea))) = 1
	if bI == 0 {
		goto d0
	}
	iM = bI
d1:
	*(*int64)(unsafe.Add(a, uint32(ea+pg)+16)) = iM
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	iN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = iN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = base.F64_convert_i32_u(ab)
	x9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ya = *(*int64)(unsafe.Add(a, uint32(l2)))
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = yb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ya
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = x9
	Fn804(m, b+7392, b+4576, b+4560)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	goto cu
dV:
	pd = Fn1760(m, d6, d5)
	a = m.M
	ab = pd
	goto dW
q:
	bI = iH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto Y
dX:
	if base.F64_ge(k, float64(0)) == 0 {
		goto d2
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto q
	}
d2:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	d9 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
d3:
	bI = base.I64_extend_i32_u(d9) | -2212217395085312
	goto Y
dY:
	iK = 9221120237041090560
	goto dZ
Z:
	pe = 0
	d7 = Fn1738(m, pe, 4)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = d7 + pf
	iL = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = iL
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.F64_lt(k, float64(0))
	if uint64(iL) < 4294967296 {
		goto d4
	}
	d8 = 2
d5:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = d8
	d9 = d7
	goto d3
d4:
	d8 = 1
	goto d5
d0:
	iM = -2243003720663040
	goto d1
cw:
	yP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = yS
	Fn1867(m, b+7120, b+4512, 68168, 1264584)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = iZ
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = yW
	Fn1159(m, b+7120, b+4496, b+4480, b+4464)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = yY
	goto cz
cx:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	ed = 72
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<1)+uint32(_consts[48]))))
	ch = ec * 12
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[49])))
	ps = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[50])))
	if uint32(ps) <= uint32(aS) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[49]))) = aS + ee
	pt = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(pt+int32(uint32(aS)>>4)))) = uint8(ed)
	ac = aS
d7:
	aT = eb + ac
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	yG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = yH
	l = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	iT = iS + -1
	if 3 < uint64(iT) {
		goto r
	}
	switch base.I32_wrap_i64(iT) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto d8
	}
	iU = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(iU) {
		goto d9
	}
	iV = iU
ea:
	bJ = iV
aa:
	px = 0
	py = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = py + ac
	*(*int32)(unsafe.Add(a, uint32(ei))) = 1
	if bJ == 0 {
		goto eb
	}
	iX = bJ
ec:
	*(*int64)(unsafe.Add(a, uint32(ei+px)+16)) = iX
	*(*int32)(unsafe.Add(a, uint32(aT))) = 1
	iY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = iY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = base.F64_convert_i32_u(ac)
	yI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	yJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = yK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = yI
	Fn804(m, b+7120, b+4368, b+4352)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = yM
	goto cy
d6:
	pu = Fn1760(m, ee, ed)
	a = m.M
	ac = pu
	goto d7
r:
	bJ = iS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto aa
d8:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ed
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto r
	}
ed:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	eh = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ee:
	bJ = base.I64_extend_i32_u(eh) | -2212217395085312
	goto aa
d9:
	iV = 9221120237041090560
	goto ea
ab:
	pv = 0
	ef = Fn1738(m, pv, 4)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = ef + pw
	iW = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(ci))) = base.F64_lt(l, float64(0))
	if uint64(iW) < 4294967296 {
		goto ef
	}
	eg = 2
eg:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = eg
	eh = ef
	goto ee
ef:
	eg = 1
	goto eg
eb:
	iX = -2243003720663040
	goto ec
cA:
	ze = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = zh
	Fn1867(m, b+7120, b+4336, 68168, 1264656)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = jf
	jg = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = jg
	jh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = je
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = zj
	Fn1159(m, b+7120, b+4320, b+4304, b+4288)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zl
	goto b
cB:
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	el = 72
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ek<<1)+uint32(_consts[48]))))
	cj = ek * 12
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[49])))
	pH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[50])))
	if uint32(pH) <= uint32(aU) {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[49]))) = aU + em
	pI = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(pI+int32(uint32(aU)>>4)))) = uint8(el)
	ad = aU
ei:
	aV = ej + ad
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	i5 = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = i5
	i6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i5
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	i8 = i7 + -1
	if 3 < uint64(i8) {
		goto s
	}
	switch base.I32_wrap_i64(i8) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto ej
	}
	i9 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(i9) {
		goto ek
	}
	ja = i9
el:
	bK = ja
ac:
	pM = 0
	pN = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = pN + ad
	*(*int32)(unsafe.Add(a, uint32(eq))) = 1
	if bK == 0 {
		goto em
	}
	jc = bK
en:
	*(*int64)(unsafe.Add(a, uint32(eq+pM)+16)) = jc
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1
	jd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = jd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = base.F64_convert_i32_u(ad)
	y7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = y7
	Fn804(m, b+7120, b+4192, b+4176)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = zb
	goto cC
eh:
	pJ = Fn1760(m, em, el)
	a = m.M
	ad = pJ
	goto ei
s:
	bK = i7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ac
ej:
	if base.F64_ge(n, float64(0)) == 0 {
		goto eo
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto s
	}
eo:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	ep = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ep:
	bK = base.I64_extend_i32_u(ep) | -2212217395085312
	goto ac
ek:
	ja = 9221120237041090560
	goto el
ad:
	pK = 0
	en = Fn1738(m, pK, 4)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = en + pL
	jb = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = jb
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.F64_lt(n, float64(0))
	if uint64(jb) < 4294967296 {
		goto eq
	}
	eo = 2
er:
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = eo
	ep = en
	goto ep
eq:
	eo = 1
	goto er
em:
	jc = -2243003720663040
	goto en
b9:
	zx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = zA
	Fn1867(m, b+7296, b+4128, 68168, 1264728)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	jv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = jv
	jw = 4680600108721504256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = jv
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = zE
	Fn1159(m, b+7424, b+4112, b+4096, b+4080)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto cc
ca:
	es = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	et = 72
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(es<<1)+uint32(_consts[48]))))
	cl = es * 12
	aW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[49])))
	pW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[50])))
	if uint32(pW) <= uint32(aW) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[49]))) = aW + eu
	pX = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(pX+int32(uint32(aW)>>4)))) = uint8(et)
	ae = aW
et:
	aX = er + ae
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ae + 16
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	jm = 4680600108721504256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = jm
	jn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = jm
	ev = b + 4000
	o = *(*float64)(unsafe.Add(a, uint32(ev)))
	jo = *(*int64)(unsafe.Add(a, uint32(ev)+8))
	jp = jo + -1
	if 3 < uint64(jp) {
		goto t
	}
	switch base.I32_wrap_i64(jp) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto eu
	}
	jq = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(jq) {
		goto ev
	}
	jr = jq
ew:
	bL = jr
ae:
	p1 = 0
	p2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ez = p2 + ae
	*(*int32)(unsafe.Add(a, uint32(ez))) = 1
	if bL == 0 {
		goto ex
	}
	jt = bL
ey:
	*(*int64)(unsafe.Add(a, uint32(ez+p1)+16)) = jt
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1
	ju = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = ju
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = base.F64_convert_i32_u(ae)
	zs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	zt = *(*int64)(unsafe.Add(a, uint32(l2)))
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = zu
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = zt
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = zs
	Fn804(m, b+7408, b+3984, b+3968)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto cb
es:
	pY = Fn1760(m, eu, et)
	a = m.M
	ae = pY
	goto et
t:
	bL = jo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto ae
eu:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ez
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto t
	}
ez:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	ey = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
eA:
	bL = base.I64_extend_i32_u(ey) | -2212217395085312
	goto ae
ev:
	jr = 9221120237041090560
	goto ew
af:
	pZ = 0
	ew = Fn1738(m, pZ, 4)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = ew + p0
	js = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = js
	*(*int32)(unsafe.Add(a, uint32(cm))) = base.F64_lt(o, float64(0))
	if uint64(js) < 4294967296 {
		goto eB
	}
	ex = 2
eC:
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ex
	ey = ew
	goto eA
eB:
	ex = 1
	goto eC
ex:
	jt = -2243003720663040
	goto ey
cd:
	z4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = z7
	Fn1867(m, b+7120, b+3952, 68168, 1264800)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Ab
	Fn1867(m, b+7280, b+3936, 85192, 1264872)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = Ah
	Fn1159(m, b+7120, b+3920, b+3904, b+3888)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Aj
	goto cg
ce:
	zT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = zU
	Fn1867(m, b+7120, b+3792, 85192, 1123464)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zW
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	eC = 72
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eB<<1)+uint32(_consts[48]))))
	cn = eB * 12
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[49])))
	qd = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[50])))
	if uint32(qd) <= uint32(aY) {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[49]))) = aY + eD
	qe = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(qe+int32(uint32(aY)>>4)))) = uint8(eC)
	af = aY
eE:
	aZ = eA + af
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = af + 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = zY
	eE = b + 3776
	p = *(*float64)(unsafe.Add(a, uint32(eE)))
	jx = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	jy = jx + -1
	if 3 < uint64(jy) {
		goto u
	}
	switch base.I32_wrap_i64(jy) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto eF
	}
	jz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(jz) {
		goto eG
	}
	jA = jz
eH:
	bM = jA
ag:
	qi = 0
	qj = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = qj + af
	*(*int32)(unsafe.Add(a, uint32(eI))) = 1
	if bM == 0 {
		goto eI
	}
	jC = bM
eJ:
	*(*int64)(unsafe.Add(a, uint32(eI+qi)+16)) = jC
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 1
	jD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = jD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(af)
	zZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = z1
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = z0
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = zZ
	Fn804(m, b+7392, b+3760, b+3744)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto cf
eD:
	qf = Fn1760(m, eD, eC)
	a = m.M
	af = qf
	goto eE
u:
	bM = jx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ag
eF:
	if base.F64_ge(p, float64(0)) == 0 {
		goto eK
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto u
	}
eK:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	eH = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
eL:
	bM = base.I64_extend_i32_u(eH) | -2212217395085312
	goto ag
eG:
	jA = 9221120237041090560
	goto eH
ah:
	qg = 0
	eF = Fn1738(m, qg, 4)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, _consts[0]))
	co = eF + qh
	jB = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = jB
	*(*int32)(unsafe.Add(a, uint32(co))) = base.F64_lt(p, float64(0))
	if uint64(jB) < 4294967296 {
		goto eM
	}
	eG = 2
eN:
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = eG
	eH = eF
	goto eL
eM:
	eG = 1
	goto eN
eI:
	jC = -2243003720663040
	goto eJ
ch:
	AF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = AI
	Fn1867(m, b+7120, b+3696, 68168, 1264944)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = jP
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = AM
	Fn1159(m, b+7120, b+3680, b+3664, b+3648)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = AO
	goto ck
ci:
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	eL = 72
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eK<<1)+uint32(_consts[48]))))
	cp = eK * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[49])))
	qu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[50])))
	if uint32(qu) <= uint32(a0) {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[49]))) = a0 + eM
	qv = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(qv+int32(uint32(a0)>>4)))) = uint8(eL)
	ag = a0
eP:
	a1 = eJ + ag
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ag + 16
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	Aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Ax
	eN = b + 3568
	q = *(*float64)(unsafe.Add(a, uint32(eN)))
	jI = *(*int64)(unsafe.Add(a, uint32(eN)+8))
	jJ = jI + -1
	if 3 < uint64(jJ) {
		goto v
	}
	switch base.I32_wrap_i64(jJ) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto eQ
	}
	jK = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(jK) {
		goto eR
	}
	jL = jK
eS:
	bN = jL
ai:
	qz = 0
	qA = *(*int32)(unsafe.Add(a, _consts[0]))
	eR = qA + ag
	*(*int32)(unsafe.Add(a, uint32(eR))) = 1
	if bN == 0 {
		goto eT
	}
	jN = bN
eU:
	*(*int64)(unsafe.Add(a, uint32(eR+qz)+16)) = jN
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	jO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = jO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = base.F64_convert_i32_u(ag)
	Ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Az = *(*int64)(unsafe.Add(a, uint32(l2)))
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = AA
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Az
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Ay
	Fn804(m, b+7120, b+3552, b+3536)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = AC
	goto cj
eO:
	qw = Fn1760(m, eM, eL)
	a = m.M
	ag = qw
	goto eP
v:
	bN = jI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto ai
eQ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto eV
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto v
	}
eV:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	eQ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
eW:
	bN = base.I64_extend_i32_u(eQ) | -2212217395085312
	goto ai
eR:
	jL = 9221120237041090560
	goto eS
aj:
	qx = 0
	eO = Fn1738(m, qx, 4)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = eO + qy
	jM = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = jM
	*(*int32)(unsafe.Add(a, uint32(cq))) = base.F64_lt(q, float64(0))
	if uint64(jM) < 4294967296 {
		goto eX
	}
	eP = 2
eY:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = eP
	eQ = eO
	goto eW
eX:
	eP = 1
	goto eY
eT:
	jN = -2243003720663040
	goto eU
cl:
	A4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = A7
	Fn1867(m, b+7120, b+3520, 68168, 1265016)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = j5
	j6 = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = j6
	j7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = j4
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = A9
	Fn1159(m, b+7120, b+3504, b+3488, b+3472)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Bb
	goto b
cm:
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	eU = 72
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eT<<1)+uint32(_consts[48]))))
	cr = eT * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[49])))
	qJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[50])))
	if uint32(qJ) <= uint32(a2) {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[49]))) = a2 + eV
	qK = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(qK+int32(uint32(a2)>>4)))) = uint8(eU)
	ah = a2
e0:
	a3 = eS + ah
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ah + 16
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	jV = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = jV
	jW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jV
	eW = b + 3392
	r = *(*float64)(unsafe.Add(a, uint32(eW)))
	jX = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	jY = jX + -1
	if 3 < uint64(jY) {
		goto w
	}
	switch base.I32_wrap_i64(jY) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto e1
	}
	jZ = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(jZ) {
		goto e2
	}
	j0 = jZ
e3:
	bO = j0
ak:
	qO = 0
	qP = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = qP + ah
	*(*int32)(unsafe.Add(a, uint32(e0))) = 1
	if bO == 0 {
		goto e4
	}
	j2 = bO
e5:
	*(*int64)(unsafe.Add(a, uint32(e0+qO)+16)) = j2
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	j3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = j3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = base.F64_convert_i32_u(ah)
	AX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	AY = *(*int64)(unsafe.Add(a, uint32(l2)))
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = AZ
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = AY
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = AX
	Fn804(m, b+7120, b+3376, b+3360)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = A1
	goto cn
eZ:
	qL = Fn1760(m, eV, eU)
	a = m.M
	ah = qL
	goto e0
w:
	bO = jX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto ak
e1:
	if base.F64_ge(r, float64(0)) == 0 {
		goto e6
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto w
	}
e6:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	eZ = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
e7:
	bO = base.I64_extend_i32_u(eZ) | -2212217395085312
	goto ak
e2:
	j0 = 9221120237041090560
	goto e3
al:
	qM = 0
	eX = Fn1738(m, qM, 4)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = eX + qN
	j1 = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = j1
	*(*int32)(unsafe.Add(a, uint32(cs))) = base.F64_lt(r, float64(0))
	if uint64(j1) < 4294967296 {
		goto e8
	}
	eY = 2
e9:
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = eY
	eZ = eX
	goto e7
e8:
	eY = 1
	goto e9
e4:
	j2 = -2243003720663040
	goto e5
bU:
	Bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = Bq
	Fn1867(m, b+7296, b+3312, 68168, 1265088)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	kl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = kl
	km = 4680601757988945920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kl
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Bu
	Fn1159(m, b+7424, b+3296, b+3280, b+3264)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	goto bX
bV:
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	e3 = 72
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(e2<<1)+uint32(_consts[48]))))
	ct = e2 * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[49])))
	qY = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[50])))
	if uint32(qY) <= uint32(a4) {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[49]))) = a4 + e4
	qZ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(qZ+int32(uint32(a4)>>4)))) = uint8(e3)
	ai = a4
fb:
	a5 = e1 + ai
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	kc = 4680601757988945920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = kc
	kd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kc
	e5 = b + 3184
	s = *(*float64)(unsafe.Add(a, uint32(e5)))
	ke = *(*int64)(unsafe.Add(a, uint32(e5)+8))
	kf = ke + -1
	if 3 < uint64(kf) {
		goto x
	}
	switch base.I32_wrap_i64(kf) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto fc
	}
	kg = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(kg) {
		goto fd
	}
	kh = kg
fe:
	bP = kh
am:
	q3 = 0
	q4 = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = q4 + ai
	*(*int32)(unsafe.Add(a, uint32(e9))) = 1
	if bP == 0 {
		goto ff
	}
	kj = bP
fg:
	*(*int64)(unsafe.Add(a, uint32(e9+q3)+16)) = kj
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	kk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = kk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = base.F64_convert_i32_u(ai)
	Bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Bj
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Bi
	Fn804(m, b+7408, b+3168, b+3152)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	goto bW
fa:
	q0 = Fn1760(m, e4, e3)
	a = m.M
	ai = q0
	goto fb
x:
	bP = ke<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto am
fc:
	if base.F64_ge(s, float64(0)) == 0 {
		goto fh
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto x
	}
fh:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	e8 = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
fi:
	bP = base.I64_extend_i32_u(e8) | -2212217395085312
	goto am
fd:
	kh = 9221120237041090560
	goto fe
an:
	q1 = 0
	e6 = Fn1738(m, q1, 4)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = e6 + q2
	ki = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = ki
	*(*int32)(unsafe.Add(a, uint32(cu))) = base.F64_lt(s, float64(0))
	if uint64(ki) < 4294967296 {
		goto fj
	}
	e7 = 2
fk:
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = e7
	e8 = e6
	goto fi
fj:
	e7 = 1
	goto fk
ff:
	kj = -2243003720663040
	goto fg
bY:
	BU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = BX
	Fn1867(m, b+7120, b+3136, 68168, 1265160)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = B1
	Fn1867(m, b+7280, b+3120, 85192, 1265232)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = B7
	Fn1159(m, b+7120, b+3104, b+3088, b+3072)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = B9
	goto b1
bZ:
	BJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = BK
	Fn1867(m, b+7120, b+2976, 85192, 1123896)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = BM
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	fc = 72
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(fb<<1)+uint32(_consts[48]))))
	cv = fb * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[49])))
	rf = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[50])))
	if uint32(rf) <= uint32(a6) {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[49]))) = a6 + fd
	rg = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(rg+int32(uint32(a6)>>4)))) = uint8(fc)
	aj = a6
fm:
	a7 = fa + aj
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = BO
	fe = b + 2960
	t = *(*float64)(unsafe.Add(a, uint32(fe)))
	kn = *(*int64)(unsafe.Add(a, uint32(fe)+8))
	ko = kn + -1
	if 3 < uint64(ko) {
		goto y
	}
	switch base.I32_wrap_i64(ko) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto fn
	}
	kp = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(kp) {
		goto fo
	}
	kq = kp
fp:
	bQ = kq
ao:
	rk = 0
	rl = *(*int32)(unsafe.Add(a, _consts[0]))
	fi = rl + aj
	*(*int32)(unsafe.Add(a, uint32(fi))) = 1
	if bQ == 0 {
		goto fq
	}
	ks = bQ
fr:
	*(*int64)(unsafe.Add(a, uint32(fi+rk)+16)) = ks
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	kt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = kt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = base.F64_convert_i32_u(aj)
	BP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	BQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = BR
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = BQ
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = BP
	Fn804(m, b+7392, b+2944, b+2928)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	goto b0
fl:
	rh = Fn1760(m, fd, fc)
	a = m.M
	aj = rh
	goto fm
y:
	bQ = kn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ao
fn:
	if base.F64_ge(t, float64(0)) == 0 {
		goto fs
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto y
	}
fs:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	fh = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
ft:
	bQ = base.I64_extend_i32_u(fh) | -2212217395085312
	goto ao
fo:
	kq = 9221120237041090560
	goto fp
ap:
	ri = 0
	ff = Fn1738(m, ri, 4)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = ff + rj
	kr = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = kr
	*(*int32)(unsafe.Add(a, uint32(cw))) = base.F64_lt(t, float64(0))
	if uint64(kr) < 4294967296 {
		goto fu
	}
	fg = 2
fv:
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = fg
	fh = ff
	goto ft
fu:
	fg = 1
	goto fv
fq:
	ks = -2243003720663040
	goto fr
b2:
	Cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Cy
	Fn1867(m, b+7120, b+2880, 68168, 1265304)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = kF
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = CC
	Fn1159(m, b+7120, b+2864, b+2848, b+2832)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = CE
	goto b5
b3:
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	fl = 72
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fk<<1)+uint32(_consts[48]))))
	cx = fk * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[49])))
	rw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[50])))
	if uint32(rw) <= uint32(a8) {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[49]))) = a8 + fm
	rx = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(rx+int32(uint32(a8)>>4)))) = uint8(fl)
	ak = a8
fx:
	a9 = fj + ak
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ak + 16
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	Cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Cn
	fn = b + 2752
	u = *(*float64)(unsafe.Add(a, uint32(fn)))
	ky = *(*int64)(unsafe.Add(a, uint32(fn)+8))
	kz = ky + -1
	if 3 < uint64(kz) {
		goto z
	}
	switch base.I32_wrap_i64(kz) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto fy
	}
	kA = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(kA) {
		goto fz
	}
	kB = kA
fA:
	bR = kB
aq:
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[0]))
	fr = rC + ak
	*(*int32)(unsafe.Add(a, uint32(fr))) = 1
	if bR == 0 {
		goto fB
	}
	kD = bR
fC:
	*(*int64)(unsafe.Add(a, uint32(fr+rB)+16)) = kD
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	kE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = kE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = base.F64_convert_i32_u(ak)
	Co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Cq
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Cp
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = Co
	Fn804(m, b+7120, b+2736, b+2720)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Cs
	goto b4
fw:
	ry = Fn1760(m, fm, fl)
	a = m.M
	ak = ry
	goto fx
z:
	bR = ky<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aq
fy:
	if base.F64_ge(u, float64(0)) == 0 {
		goto fD
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto z
	}
fD:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto ar
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto ar
	}
	fq = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
fE:
	bR = base.I64_extend_i32_u(fq) | -2212217395085312
	goto aq
fz:
	kB = 9221120237041090560
	goto fA
ar:
	rz = 0
	fo = Fn1738(m, rz, 4)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = fo + rA
	kC = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = kC
	*(*int32)(unsafe.Add(a, uint32(cy))) = base.F64_lt(u, float64(0))
	if uint64(kC) < 4294967296 {
		goto fF
	}
	fp = 2
fG:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = fp
	fq = fo
	goto fE
fF:
	fp = 1
	goto fG
fB:
	kD = -2243003720663040
	goto fC
b6:
	CU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = CX
	Fn1867(m, b+7120, b+2704, 68168, 1265376)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = kV
	kW = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = kW
	kX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kU
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = CZ
	Fn1159(m, b+7120, b+2688, b+2672, b+2656)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = C1
	goto b
b7:
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	fu = 72
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(ft<<1)+uint32(_consts[48]))))
	cz = ft * 12
	ba = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[49])))
	rL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[50])))
	if uint32(rL) <= uint32(ba) {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[49]))) = ba + fv
	rM = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(rM+int32(uint32(ba)>>4)))) = uint8(fu)
	al = ba
fI:
	bb = fs + al
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = al + 16
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	kL = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = kL
	kM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kL
	fw = b + 2576
	v = *(*float64)(unsafe.Add(a, uint32(fw)))
	kN = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	kO = kN + -1
	if 3 < uint64(kO) {
		goto A
	}
	switch base.I32_wrap_i64(kO) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto fJ
	}
	kP = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(kP) {
		goto fK
	}
	kQ = kP
fL:
	bS = kQ
as:
	rQ = 0
	rR = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = rR + al
	*(*int32)(unsafe.Add(a, uint32(fA))) = 1
	if bS == 0 {
		goto fM
	}
	kS = bS
fN:
	*(*int64)(unsafe.Add(a, uint32(fA+rQ)+16)) = kS
	*(*int32)(unsafe.Add(a, uint32(bb))) = 1
	kT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = kT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = base.F64_convert_i32_u(al)
	CN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	CO = *(*int64)(unsafe.Add(a, uint32(l2)))
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = CP
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = CO
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = CN
	Fn804(m, b+7120, b+2560, b+2544)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = CR
	goto b8
fH:
	rN = Fn1760(m, fv, fu)
	a = m.M
	al = rN
	goto fI
A:
	bS = kN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto as
fJ:
	if base.F64_ge(v, float64(0)) == 0 {
		goto fO
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto A
	}
fO:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto at
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto at
	}
	fz = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
fP:
	bS = base.I64_extend_i32_u(fz) | -2212217395085312
	goto as
fK:
	kQ = 9221120237041090560
	goto fL
at:
	rO = 0
	fx = Fn1738(m, rO, 4)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = fx + rP
	kR = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(cA))) = base.F64_lt(v, float64(0))
	if uint64(kR) < 4294967296 {
		goto fQ
	}
	fy = 2
fR:
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = fy
	fz = fx
	goto fP
fQ:
	fy = 1
	goto fR
fM:
	kS = -2243003720663040
	goto fN
bF:
	Dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = De
	Df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Dg
	Fn1867(m, b+7296, b+2496, 68168, 1265448)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	lb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = lb
	lc = 4680603957012201472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lb
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Dk
	Fn1159(m, b+7424, b+2480, b+2464, b+2448)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	goto bI
bG:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	fD = 72
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(fC<<1)+uint32(_consts[48]))))
	cB = fC * 12
	bc = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[49])))
	r0 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[50])))
	if uint32(r0) <= uint32(bc) {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[49]))) = bc + fE
	r1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(r1+int32(uint32(bc)>>4)))) = uint8(fD)
	am = bc
fT:
	bd = fB + am
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = am + 16
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	k2 = 4680603957012201472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = k2
	k3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = k2
	fF = b + 2368
	w = *(*float64)(unsafe.Add(a, uint32(fF)))
	k4 = *(*int64)(unsafe.Add(a, uint32(fF)+8))
	k5 = k4 + -1
	if 3 < uint64(k5) {
		goto B
	}
	switch base.I32_wrap_i64(k5) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto fU
	}
	k6 = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(k6) {
		goto fV
	}
	k7 = k6
fW:
	bT = k7
au:
	r5 = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = r6 + am
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 1
	if bT == 0 {
		goto fX
	}
	k9 = bT
fY:
	*(*int64)(unsafe.Add(a, uint32(fJ+r5)+16)) = k9
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	la = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = la
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = base.F64_convert_i32_u(am)
	C8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Da
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = C9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = C8
	Fn804(m, b+7408, b+2352, b+2336)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto bH
fS:
	r2 = Fn1760(m, fE, fD)
	a = m.M
	am = r2
	goto fT
B:
	bT = k4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto au
fU:
	if base.F64_ge(w, float64(0)) == 0 {
		goto fZ
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto B
	}
fZ:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto av
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto av
	}
	fI = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
f0:
	bT = base.I64_extend_i32_u(fI) | -2212217395085312
	goto au
fV:
	k7 = 9221120237041090560
	goto fW
av:
	r3 = 0
	fG = Fn1738(m, r3, 4)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = fG + r4
	k8 = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(cC))) = base.F64_lt(w, float64(0))
	if uint64(k8) < 4294967296 {
		goto f1
	}
	fH = 2
f2:
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = fH
	fI = fG
	goto f0
f1:
	fH = 1
	goto f2
fX:
	k9 = -2243003720663040
	goto fY
bJ:
	DK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = DN
	Fn1867(m, b+7120, b+2320, 68168, 1265520)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = DR
	Fn1867(m, b+7280, b+2304, 85192, 1265592)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = DX
	Fn1159(m, b+7120, b+2288, b+2272, b+2256)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = DZ
	goto bM
bK:
	Dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = DA
	Fn1867(m, b+7120, b+2160, 85192, 1124328)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = DC
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	fM = 72
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(fL<<1)+uint32(_consts[48]))))
	cD = fL * 12
	be = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[49])))
	sh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[50])))
	if uint32(sh) <= uint32(be) {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[49]))) = be + fN
	si = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(si+int32(uint32(be)>>4)))) = uint8(fM)
	an = be
f4:
	bf = fK + an
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = an + 16
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = DE
	fO = b + 2144
	x = *(*float64)(unsafe.Add(a, uint32(fO)))
	ld = *(*int64)(unsafe.Add(a, uint32(fO)+8))
	le = ld + -1
	if 3 < uint64(le) {
		goto C
	}
	switch base.I32_wrap_i64(le) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto f5
	}
	lf = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(lf) {
		goto f6
	}
	lg = lf
f7:
	bU = lg
aw:
	sm = 0
	sn = *(*int32)(unsafe.Add(a, _consts[0]))
	fS = sn + an
	*(*int32)(unsafe.Add(a, uint32(fS))) = 1
	if bU == 0 {
		goto f8
	}
	li = bU
f9:
	*(*int64)(unsafe.Add(a, uint32(fS+sm)+16)) = li
	*(*int32)(unsafe.Add(a, uint32(bf))) = 1
	lj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = lj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = base.F64_convert_i32_u(an)
	DF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	DG = *(*int64)(unsafe.Add(a, uint32(l2)))
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = DH
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = DG
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = DF
	Fn804(m, b+7392, b+2128, b+2112)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto bL
f3:
	sj = Fn1760(m, fN, fM)
	a = m.M
	an = sj
	goto f4
C:
	bU = ld<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto aw
f5:
	if base.F64_ge(x, float64(0)) == 0 {
		goto ga
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto C
	}
ga:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto ax
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto ax
	}
	fR = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
gb:
	bU = base.I64_extend_i32_u(fR) | -2212217395085312
	goto aw
f6:
	lg = 9221120237041090560
	goto f7
ax:
	sk = 0
	fP = Fn1738(m, sk, 4)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = fP + sl
	lh = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = lh
	*(*int32)(unsafe.Add(a, uint32(cE))) = base.F64_lt(x, float64(0))
	if uint64(lh) < 4294967296 {
		goto gc
	}
	fQ = 2
gd:
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = fQ
	fR = fP
	goto gb
gc:
	fQ = 1
	goto gd
f8:
	li = -2243003720663040
	goto f9
bN:
	El = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = El
	Em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Em
	En = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Eo
	Fn1867(m, b+7120, b+2064, 68168, 1265664)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lv
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Es
	Fn1159(m, b+7120, b+2048, b+2032, b+2016)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Eu
	goto bQ
bO:
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	fV = 72
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(fU<<1)+uint32(_consts[48]))))
	cF = fU * 12
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[49])))
	sy = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[50])))
	if uint32(sy) <= uint32(bg) {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[49]))) = bg + fW
	sz = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(sz+int32(uint32(bg)>>4)))) = uint8(fV)
	ao = bg
gf:
	bh = fT + ao
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ao + 16
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	Ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Ed
	fX = b + 1936
	y = *(*float64)(unsafe.Add(a, uint32(fX)))
	lo = *(*int64)(unsafe.Add(a, uint32(fX)+8))
	lp = lo + -1
	if 3 < uint64(lp) {
		goto D
	}
	switch base.I32_wrap_i64(lp) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto gg
	}
	lq = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(lq) {
		goto gh
	}
	lr = lq
gi:
	bV = lr
ay:
	sD = 0
	sE = *(*int32)(unsafe.Add(a, _consts[0]))
	f1 = sE + ao
	*(*int32)(unsafe.Add(a, uint32(f1))) = 1
	if bV == 0 {
		goto gj
	}
	lt = bV
gk:
	*(*int64)(unsafe.Add(a, uint32(f1+sD)+16)) = lt
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1
	lu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = lu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = base.F64_convert_i32_u(ao)
	Ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Eg
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Ef
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Ee
	Fn804(m, b+7120, b+1920, b+1904)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Ei
	goto bP
ge:
	sA = Fn1760(m, fW, fV)
	a = m.M
	ao = sA
	goto gf
D:
	bV = lo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto ay
gg:
	if base.F64_ge(y, float64(0)) == 0 {
		goto gl
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto D
	}
gl:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto az
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto az
	}
	f0 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
gm:
	bV = base.I64_extend_i32_u(f0) | -2212217395085312
	goto ay
gh:
	lr = 9221120237041090560
	goto gi
az:
	sB = 0
	fY = Fn1738(m, sB, 4)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = fY + sC
	ls = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = ls
	*(*int32)(unsafe.Add(a, uint32(cG))) = base.F64_lt(y, float64(0))
	if uint64(ls) < 4294967296 {
		goto gn
	}
	fZ = 2
gp:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = fZ
	f0 = fY
	goto gm
gn:
	fZ = 1
	goto gp
gj:
	lt = -2243003720663040
	goto gk
bR:
	EK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = EN
	Fn1867(m, b+7120, b+1888, 68168, 1265736)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = lL
	lM = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = lM
	lN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lL
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lK
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = EP
	Fn1159(m, b+7120, b+1872, b+1856, b+1840)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ER
	goto b
bS:
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	f4 = 72
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1)+uint32(_consts[48]))))
	cH = f3 * 12
	bi = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
	sN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[50])))
	if uint32(sN) <= uint32(bi) {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49]))) = bi + f5
	sO = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(sO+int32(uint32(bi)>>4)))) = uint8(f4)
	ap = bi
gr:
	bj = f2 + ap
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ap + 16
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	lB = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = lB
	lC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lB
	f6 = b + 1760
	z = *(*float64)(unsafe.Add(a, uint32(f6)))
	lD = *(*int64)(unsafe.Add(a, uint32(f6)+8))
	lE = lD + -1
	if 3 < uint64(lE) {
		goto E
	}
	switch base.I32_wrap_i64(lE) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto gs
	}
	lF = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(lF) {
		goto gt
	}
	lG = lF
gu:
	bW = lG
aA:
	sS = 0
	sT = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = sT + ap
	*(*int32)(unsafe.Add(a, uint32(ga))) = 1
	if bW == 0 {
		goto gv
	}
	lI = bW
gw:
	*(*int64)(unsafe.Add(a, uint32(ga+sS)+16)) = lI
	*(*int32)(unsafe.Add(a, uint32(bj))) = 1
	lJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = lJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = base.F64_convert_i32_u(ap)
	ED = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	EE = *(*int64)(unsafe.Add(a, uint32(l2)))
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = EF
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = EE
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ED
	Fn804(m, b+7120, b+1744, b+1728)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = EH
	goto bT
gq:
	sP = Fn1760(m, f5, f4)
	a = m.M
	ap = sP
	goto gr
E:
	bW = lD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto aA
gs:
	if base.F64_ge(z, float64(0)) == 0 {
		goto gx
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto E
	}
gx:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	f9 = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
gy:
	bW = base.I64_extend_i32_u(f9) | -2212217395085312
	goto aA
gt:
	lG = 9221120237041090560
	goto gu
aB:
	sQ = 0
	f7 = Fn1738(m, sQ, 4)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = f7 + sR
	lH = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = lH
	*(*int32)(unsafe.Add(a, uint32(cI))) = base.F64_lt(z, float64(0))
	if uint64(lH) < 4294967296 {
		goto gz
	}
	f8 = 2
gA:
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = f8
	f9 = f7
	goto gy
gz:
	f8 = 1
	goto gA
gv:
	lI = -2243003720663040
	goto gw
bq:
	E3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = E4
	E5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = E6
	Fn1867(m, b+7296, b+1680, 68168, 1265808)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	l7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = l7
	l8 = 4680606156035457024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l7
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Fa
	Fn1159(m, b+7424, b+1664, b+1648, b+1632)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto bt
br:
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gd = 72
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gc<<1)+uint32(_consts[48]))))
	cJ = gc * 12
	bk = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49])))
	s2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[50])))
	if uint32(s2) <= uint32(bk) {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49]))) = bk + ge
	s3 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(s3+int32(uint32(bk)>>4)))) = uint8(gd)
	aq = bk
gC:
	bl = gb + aq
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aq + 16
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	lS = 4680606156035457024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = lS
	lT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lS
	gf = b + 1552
	A = *(*float64)(unsafe.Add(a, uint32(gf)))
	lU = *(*int64)(unsafe.Add(a, uint32(gf)+8))
	lV = lU + -1
	if 3 < uint64(lV) {
		goto F
	}
	switch base.I32_wrap_i64(lV) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto gD
	}
	lW = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(lW) {
		goto gE
	}
	lX = lW
gF:
	bX = lX
aC:
	s7 = 0
	s8 = *(*int32)(unsafe.Add(a, _consts[0]))
	gj = s8 + aq
	*(*int32)(unsafe.Add(a, uint32(gj))) = 1
	if bX == 0 {
		goto gG
	}
	lZ = bX
gH:
	*(*int64)(unsafe.Add(a, uint32(gj+s7)+16)) = lZ
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	l6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = l6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = base.F64_convert_i32_u(aq)
	EY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	EZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = E0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = EZ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = EY
	Fn804(m, b+7408, b+1536, b+1520)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	goto bs
gB:
	s4 = Fn1760(m, ge, gd)
	a = m.M
	aq = s4
	goto gC
F:
	bX = lU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto aC
gD:
	if base.F64_ge(A, float64(0)) == 0 {
		goto gI
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto F
	}
gI:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto aD
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto aD
	}
	gi = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
gJ:
	bX = base.I64_extend_i32_u(gi) | -2212217395085312
	goto aC
gE:
	lX = 9221120237041090560
	goto gF
aD:
	s5 = 0
	gg = Fn1738(m, s5, 4)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = gg + s6
	lY = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = lY
	*(*int32)(unsafe.Add(a, uint32(cK))) = base.F64_lt(A, float64(0))
	if uint64(lY) < 4294967296 {
		goto gK
	}
	gh = 2
gL:
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = gh
	gi = gg
	goto gJ
gK:
	gh = 1
	goto gL
gG:
	lZ = -2243003720663040
	goto gH
bu:
	FA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = FD
	Fn1867(m, b+7120, b+1504, 68168, 1265880)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = FH
	Fn1867(m, b+7280, b+1488, 85192, 1265952)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = FL
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = FN
	Fn1159(m, b+7120, b+1472, b+1456, b+1440)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = FP
	goto bx
bv:
	Fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Fq
	Fn1867(m, b+7120, b+1344, 85192, 1124760)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Fs
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gm = 72
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(gl<<1)+uint32(_consts[48]))))
	cL = gl * 12
	bm = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	tj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[50])))
	if uint32(tj) <= uint32(bm) {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49]))) = bm + gn
	tk = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(tk+int32(uint32(bm)>>4)))) = uint8(gm)
	ar = bm
gN:
	bn = gk + ar
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ar + 16
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Fu
	gp = b + 1328
	B = *(*float64)(unsafe.Add(a, uint32(gp)))
	l9 = *(*int64)(unsafe.Add(a, uint32(gp)+8))
	ma = l9 + -1
	if 3 < uint64(ma) {
		goto G
	}
	switch base.I32_wrap_i64(ma) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto gO
	}
	mb = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(mb) {
		goto gP
	}
	mc = mb
gQ:
	bY = mc
aE:
	to = 0
	tp = *(*int32)(unsafe.Add(a, _consts[0]))
	gt = tp + ar
	*(*int32)(unsafe.Add(a, uint32(gt))) = 1
	if bY == 0 {
		goto gR
	}
	me = bY
gS:
	*(*int64)(unsafe.Add(a, uint32(gt+to)+16)) = me
	*(*int32)(unsafe.Add(a, uint32(bn))) = 1
	mf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = mf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = base.F64_convert_i32_u(ar)
	Fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Fx
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Fw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Fv
	Fn804(m, b+7392, b+1312, b+1296)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	goto bw
gM:
	tl = Fn1760(m, gn, gm)
	a = m.M
	ar = tl
	goto gN
G:
	bY = l9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aE
gO:
	if base.F64_ge(B, float64(0)) == 0 {
		goto gT
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto G
	}
gT:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto aF
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto aF
	}
	gs = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
gU:
	bY = base.I64_extend_i32_u(gs) | -2212217395085312
	goto aE
gP:
	mc = 9221120237041090560
	goto gQ
aF:
	tm = 0
	gq = Fn1738(m, tm, 4)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = gq + tn
	md = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = md
	*(*int32)(unsafe.Add(a, uint32(cM))) = base.F64_lt(B, float64(0))
	if uint64(md) < 4294967296 {
		goto gV
	}
	gr = 2
gW:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = gr
	gs = gq
	goto gU
gV:
	gr = 1
	goto gW
gR:
	me = -2243003720663040
	goto gS
by:
	Gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Gb
	Gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Gd
	Ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Ge
	Fn1867(m, b+7120, b+1248, 68168, 1266024)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mr
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Gh
	Gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Gi
	Fn1159(m, b+7120, b+1232, b+1216, b+1200)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Gj
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Gk
	goto bB
bz:
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gw = 72
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(gv<<1)+uint32(_consts[48]))))
	cN = gv * 12
	bo = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[49])))
	tA = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[50])))
	if uint32(tA) <= uint32(bo) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[49]))) = bo + gx
	tB = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(tB+int32(uint32(bo)>>4)))) = uint8(gw)
	as = bo
gY:
	bp = gu + as
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = as + 16
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	F2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = F3
	gy = b + 1120
	C = *(*float64)(unsafe.Add(a, uint32(gy)))
	mk = *(*int64)(unsafe.Add(a, uint32(gy)+8))
	ml = mk + -1
	if 3 < uint64(ml) {
		goto H
	}
	switch base.I32_wrap_i64(ml) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto gZ
	}
	mm = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(mm) {
		goto g0
	}
	mn = mm
g1:
	bZ = mn
aG:
	tF = 0
	tG = *(*int32)(unsafe.Add(a, _consts[0]))
	gC = tG + as
	*(*int32)(unsafe.Add(a, uint32(gC))) = 1
	if bZ == 0 {
		goto g2
	}
	mp = bZ
g3:
	*(*int64)(unsafe.Add(a, uint32(gC+tF)+16)) = mp
	*(*int32)(unsafe.Add(a, uint32(bp))) = 1
	mq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = mq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = base.F64_convert_i32_u(as)
	F4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = F5
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = F4
	Fn804(m, b+7120, b+1104, b+1088)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = F8
	goto bA
gX:
	tC = Fn1760(m, gx, gw)
	a = m.M
	as = tC
	goto gY
H:
	bZ = mk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto aG
gZ:
	if base.F64_ge(C, float64(0)) == 0 {
		goto g4
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto H
	}
g4:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto aH
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto aH
	}
	gB = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
g5:
	bZ = base.I64_extend_i32_u(gB) | -2212217395085312
	goto aG
g0:
	mn = 9221120237041090560
	goto g1
aH:
	tD = 0
	gz = Fn1738(m, tD, 4)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = gz + tE
	mo = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = mo
	*(*int32)(unsafe.Add(a, uint32(cO))) = base.F64_lt(C, float64(0))
	if uint64(mo) < 4294967296 {
		goto g6
	}
	gA = 2
g7:
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = gA
	gB = gz
	goto g5
g6:
	gA = 1
	goto g7
g2:
	mp = -2243003720663040
	goto g3
bC:
	GA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = GD
	Fn1867(m, b+7120, b+1072, 68168, 1266096)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = mH
	mI = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = mI
	mJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mG
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = GF
	Fn1159(m, b+7120, b+1056, b+1040, b+1024)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = GH
	goto b
bD:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gF = 72
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[48]))))
	cP = gE * 12
	bq = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[49])))
	tP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[50])))
	if uint32(tP) <= uint32(bq) {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[49]))) = bq + gG
	tQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(tQ+int32(uint32(bq)>>4)))) = uint8(gF)
	at = bq
g9:
	br = gD + at
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = at + 16
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	mx = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = mx
	my = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = my
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mx
	gH = b + 944
	D = *(*float64)(unsafe.Add(a, uint32(gH)))
	mz = *(*int64)(unsafe.Add(a, uint32(gH)+8))
	mA = mz + -1
	if 3 < uint64(mA) {
		goto I
	}
	switch base.I32_wrap_i64(mA) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto ha
	}
	mB = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(mB) {
		goto hb
	}
	mC = mB
hc:
	b0 = mC
aI:
	tU = 0
	tV = *(*int32)(unsafe.Add(a, _consts[0]))
	gL = tV + at
	*(*int32)(unsafe.Add(a, uint32(gL))) = 1
	if b0 == 0 {
		goto hd
	}
	mE = b0
he:
	*(*int64)(unsafe.Add(a, uint32(gL+tU)+16)) = mE
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	mF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = mF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = base.F64_convert_i32_u(at)
	Gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Gv
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Gu
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Gt
	Fn804(m, b+7120, b+928, b+912)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Gx
	goto bE
g8:
	tR = Fn1760(m, gG, gF)
	a = m.M
	at = tR
	goto g9
I:
	b0 = mz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto aI
ha:
	if base.F64_ge(D, float64(0)) == 0 {
		goto hf
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto I
	}
hf:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto aJ
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto aJ
	}
	gK = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
hg:
	b0 = base.I64_extend_i32_u(gK) | -2212217395085312
	goto aI
hb:
	mC = 9221120237041090560
	goto hc
aJ:
	tS = 0
	gI = Fn1738(m, tS, 4)
	a = m.M
	tT = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = gI + tT
	mD = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(cQ))) = base.F64_lt(D, float64(0))
	if uint64(mD) < 4294967296 {
		goto hh
	}
	gJ = 2
hi:
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = gJ
	gK = gI
	goto hg
hh:
	gJ = 1
	goto hi
hd:
	mE = -2243003720663040
	goto he
aP:
	GT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = GT
	GU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = GW
	Fn1867(m, b+7344, b+736, 68168, 1263648)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	mP = 4680589113605226496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = mP
	mQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mR
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = GY
	Fn1159(m, b+7424, b+720, b+704, b+688)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto aS
aQ:
	gN = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gO = 72
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(gN<<1)+uint32(_consts[48]))))
	cR = gN * 12
	bs = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[49])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[50])))
	if uint32(t4) <= uint32(bs) {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[49]))) = bs + gP
	t5 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(t5+int32(uint32(bs)>>4)))) = uint8(gO)
	bt = bs
hk:
	bu = gM + bt
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = -536561674269520
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bt + 16
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	mO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = mO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = base.F64_convert_i32_u(bt)
	GO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	GP = *(*int64)(unsafe.Add(a, uint32(l2)))
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = GQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = GP
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = GO
	Fn804(m, b+7408, b+608, b+592)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	goto aR
hj:
	t6 = Fn1760(m, gP, gO)
	a = m.M
	bt = t6
	goto hk
aT:
	Hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Hq
	Hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Hs
	Fn1867(m, b+7296, b+576, 68168, 1263720)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	Ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Ht
	Hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Hu
	Fn1867(m, b+7280, b+560, 85192, 1263792)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Hz
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = HA
	Fn1159(m, b+7120, b+544, b+528, b+512)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = HB
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = HC
	goto aW
aU:
	He = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Hf
	Fn1867(m, b+7120, b+416, 85192, 1122168)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Hh
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	gS = 72
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(gR<<1)+uint32(_consts[48]))))
	cS = gR * 12
	bv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[49])))
	uh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[50])))
	if uint32(uh) <= uint32(bv) {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[49]))) = bv + gT
	ui = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(ui+int32(uint32(bv)>>4)))) = uint8(gS)
	au = bv
hm:
	bw = gQ + au
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = au + 16
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Hj
	gU = b + 400
	E = *(*float64)(unsafe.Add(a, uint32(gU)))
	mT = *(*int64)(unsafe.Add(a, uint32(gU)+8))
	mU = mT + -1
	if 3 < uint64(mU) {
		goto J
	}
	switch base.I32_wrap_i64(mU) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto hn
	}
	mV = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(mV) {
		goto ho
	}
	mW = mV
hp:
	b1 = mW
aK:
	um = 0
	un = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = un + au
	*(*int32)(unsafe.Add(a, uint32(gY))) = 1
	if b1 == 0 {
		goto hq
	}
	mY = b1
hr:
	*(*int64)(unsafe.Add(a, uint32(gY+um)+16)) = mY
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	mZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = mZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.F64_convert_i32_u(au)
	Hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Hm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Hl
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Hk
	Fn804(m, b+7392, b+384, b+368)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	goto aV
hl:
	uj = Fn1760(m, gT, gS)
	a = m.M
	au = uj
	goto hm
J:
	b1 = mT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto aK
hn:
	if base.F64_ge(E, float64(0)) == 0 {
		goto hs
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto J
	}
hs:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto aL
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto aL
	}
	gX = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
ht:
	b1 = base.I64_extend_i32_u(gX) | -2212217395085312
	goto aK
ho:
	mW = 9221120237041090560
	goto hp
aL:
	uk = 0
	gV = Fn1738(m, uk, 4)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = gV + ul
	mX = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = mX
	*(*int32)(unsafe.Add(a, uint32(cT))) = base.F64_lt(E, float64(0))
	if uint64(mX) < 4294967296 {
		goto hu
	}
	gW = 2
hv:
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = gW
	gX = gV
	goto ht
hu:
	gW = 1
	goto hv
hq:
	mY = -2243003720663040
	goto hr
aX:
	HY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = HZ
	H0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H1
	Fn1867(m, b+7120, b+320, 68168, 1263864)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = na
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = m9
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H5
	Fn1159(m, b+7120, b+304, b+288, b+272)
	a = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = H7
	goto a0
aY:
	g0 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	g1 = 72
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1)+uint32(_consts[48]))))
	cU = g0 * 12
	bx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[49])))
	uy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[50])))
	if uint32(uy) <= uint32(bx) {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[49]))) = bx + g2
	uz = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(uz+int32(uint32(bx)>>4)))) = uint8(g1)
	av = bx
hx:
	by = gZ + av
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = av + 16
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	HP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = HQ
	g3 = b + 192
	F = *(*float64)(unsafe.Add(a, uint32(g3)))
	m2 = *(*int64)(unsafe.Add(a, uint32(g3)+8))
	m3 = m2 + -1
	if 3 < uint64(m3) {
		goto K
	}
	switch base.I32_wrap_i64(m3) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto hy
	}
	m4 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(m4) {
		goto hz
	}
	m5 = m4
hA:
	b2 = m5
aM:
	uD = 0
	uE = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = uE + av
	*(*int32)(unsafe.Add(a, uint32(g7))) = 1
	if b2 == 0 {
		goto hB
	}
	m7 = b2
hC:
	*(*int64)(unsafe.Add(a, uint32(g7+uD)+16)) = m7
	*(*int32)(unsafe.Add(a, uint32(by))) = 1
	m8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = m8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = base.F64_convert_i32_u(av)
	HR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	HS = *(*int64)(unsafe.Add(a, uint32(l2)))
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = HT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = HS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = HR
	Fn804(m, b+7120, b+176, b+160)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = HV
	goto aZ
hw:
	uA = Fn1760(m, g2, g1)
	a = m.M
	av = uA
	goto hx
K:
	b2 = m2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto aM
hy:
	if base.F64_ge(F, float64(0)) == 0 {
		goto hD
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto K
	}
hD:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto aN
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto aN
	}
	g6 = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
hE:
	b2 = base.I64_extend_i32_u(g6) | -2212217395085312
	goto aM
hz:
	m5 = 9221120237041090560
	goto hA
aN:
	uB = 0
	g4 = Fn1738(m, uB, 4)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = g4 + uC
	m6 = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = m6
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.F64_lt(F, float64(0))
	if uint64(m6) < 4294967296 {
		goto hF
	}
	g5 = 2
hG:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = g5
	g6 = g4
	goto hE
hF:
	g5 = 1
	goto hG
hB:
	m7 = -2243003720663040
	goto hC
a1:
	In = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = In
	Io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Iq
	Fn1867(m, b+7120, b+144, 68168, 1263936)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = nh
	ni = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = ni
	nj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ng
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Is
	Fn1159(m, b+7120, b+128, b+112, b+96)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Iu
	goto b
a2:
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	ha = 72
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(g9<<1)+uint32(_consts[48]))))
	cW = g9 * 12
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[49])))
	uN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[50])))
	if uint32(uN) <= uint32(bz) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[49]))) = bz + hb
	uO = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(uO+int32(uint32(bz)>>4)))) = uint8(ha)
	bA = bz
hI:
	bB = g8 + bA
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = -536561674271992
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 2
	hc = 16
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bA + hc
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	nf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = nf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = base.F64_convert_i32_u(bA)
	Ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Ii
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ih
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Ig
	Fn804(m, b+7120, b+hc, b)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Ik
	goto a3
hH:
	uP = Fn1760(m, hb, ha)
	a = m.M
	bA = uP
	goto hI
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var i1, b, eR, eS, c, i2, ba, cK, bb, eT, bc, bd, eU, i3, eV, eW int32
	var cL, be, i4, i5, i6, i7, d, eX, eY, bf, eZ, e0, cM, e1, i8, bg int32
	var cN, bh, e2, bi, bj, e3, i9, e4, e5, cO, bk, ja, jb, jc, jd, e int32
	var e6, e7, bl, e8, e9, cP, fa, je, bm, cQ, bn, fb, bo, bp, fc, jf int32
	var fd, fe, cR, bq, jg, jh, ji, jj, f, ff, fg, br, fh, fi, cS, fj int32
	var jk, jl, fk, cT, bs, fl, bt, bu, fm, jm, fn, fo, cU, bv, jn, jo int32
	var jp, jq, g, fp, fq, bw, fr, cV, cW, fs, bx, cX, by, ft, bz, bA int32
	var fu, jr, fv, fw, cY, bB, js, jt, ju, jv, h, fx, fy, bC, fz, fA int32
	var cZ, fB, jw, fC, c0, bD, fD, bE, bF, fE, jx, fF, fG, c1, bG, jy int32
	var jz, jA, jB, i, fH, fI, bH, fJ, c2, c3, fK, fL, c4, fM, c5, bI int32
	var fN, bJ, bK, fO, jC, fP, fQ, c6, bL, jD, jE, jF, jG, j, fR, fS int32
	var bM, fT, fU, c7, fV, fW, fX, c8, bN, fY, bO, bP, fZ, jH, f0, f1 int32
	var c9, bQ, jI, jJ, jK, jL, k, f2, f3, bR, f4, da, db, f5, f6, f7 int32
	var dc, dd, bS, f8, bT, bU, f9, jM, ga, gb, de, bV, jN, jO, jP, jQ int32
	var l, gc, gd, bW, ge, gf, df, gg, gh, bX, dg, bY, gi, bZ, b0, gj int32
	var jR, gk, gl, dh, b1, jS, jT, jU, jV, n, gm, gn, b2, gp, gq, di int32
	var gr, gs, jW, dj, dk, b3, gt, b4, b5, gu, jX, gv, gw, dl, b6, jY int32
	var jZ, j0, j1, o, gx, gy, b7, gz, dm, gA, gB, gC, dn, b8, gD, j2 int32
	var do, b9, gE, ca, cb, gF, j3, gG, gH, dp, cc, j4, j5, j6, j7, p int32
	var gI, gJ, cd, gK, dq, gL, gM, gN, j8, dr, ds, ce, gO, cf, cg, gP int32
	var j9, gQ, gR, dt, ch, ka, kb, kc, kd, q, gS, gT, ci, gU, du, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, dv, cj, g3, ck, cl, g4, ke, g5, g6 int32
	var dw, cm, kf, kg, kh, ki, r, g7, g8, cn, g9, dx, dy, ha, hb, kj int32
	var hc, dz, co, hd, cp, cq, he, kk, hf, hg, dA, cr, kl, km, kn, ko int32
	var s, hh, hi, cs, hj, dB, dC, hk, hl, hm, hn, ho, dD, ct, hp, cu int32
	var cv, hq, kp, hr, hs, dE, cw, kq, kr, ks, kt, t, ht, hu, cx, hv int32
	var dF, dG, hw, hx, hy, ku, hz, hA, hB, hC, hD, hE, cy, dH, cz, hF int32
	var cA, cB, hG, kv, hH, hI, dI, cC, kw, kx, ky, kz, u, hJ, hK, cD int32
	var hL, hM, dJ, hN, hO, kA, kB, T, U, V, W, kC, hP, hQ, kD, hR int32
	var hS, hT, kE, hU, hV, hW, hX, hY, kF, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, kG, h9, kH, ia, ib, ic, kI, id, kJ, ie, kK, ig, ih int32
	var kL, kM, ii, ij, ik, il, kN, kO, im, in, kP, io, kQ, ip, iq, ir int32
	var kR, is, kS, it, kT, kU, iu, dK, cE, iv, cF, cG, iw, kV, ix, iy int32
	var dL, cH, kW, kX, kY, kZ, v, iz, iA, cI, iB, dM, dN, iC, iD, iE int32
	var iF, k0, iG, k1, k2, k3, k4, k5 int32
	var w, k6, k7, iH, k8, k9, la, lb, lc, x, ld, le, iI, lf, X, y int64
	var lg, lh, iJ, li, lj, lk, ll, lm, Y, Z, ln, lo, lp, lq, z, lr int64
	var ls, aa, A, lt, lu, iK, lv, lw, lx, B, ly, lz, ab, C, lA, lB int64
	var D, lC, lD, ac, E, lE, lF, F, lG, lH, iL, lI, G, lJ, lK, H int64
	var lL, lM, lN, lO, lP, lQ, I, lR, lS, ad, ae, af, ag, J, lT, lU int64
	var iM, lV, lW, lX, lY, lZ, K, l8, l9, ah, ai, L, ma, mb, aj, mc int64
	var md, me, mf, mg, mh, ak, al, am, an, ao, ap, N, mi, mj, iN, mk int64
	var ml, mm, mn, mo, mp, mq, iO, O, iP, P, iQ, Q, R, iR, mr, ms int64
	var mt, mu, mv, mw, mx, my, mz, mA, dO, aq, dP, ar, dQ, mB, mC, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, mM, dR, as, dS, at, dT, au, dU int64
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, dV, av int64
	var dW, aw, dX, ax, dY, ay, dZ, az, d0, m1, m2, m3, m4, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, d1, aA, d2, aB, d3 int64
	var aC, d4, aD, d5, aE, d6, aF, d7, aG, d8, aH, d9, aI, ea, aJ, eb int64
	var nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny int64
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, ec, aK, ed, nJ, nK, nL int64
	var nM, nN, nO, nP, nQ, nR, nS, ee, aL, ef, aM, eg, aN, eh, nT, nU int64
	var nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, ei, aO, ej, iS, n5, n6 int64
	var n7, n8, n9, oa, ob, oc, od, ek, aP, el, oe, of, og, oh, oi, oj int64
	var ok, ol, em, aQ, en, aR, eo, iT, om, on, oo, op, oq, or, os, ot int64
	var ou, ov, ow, ep, ox, oy, oz, oA, oB, oC, oD, oE, eq, aS, er, aT int64
	var es, aU, et, aV, eu, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP int64
	var oQ, oR, oS, oT, oU, ev, oV, oW, oX, oY, oZ, o0, ew, aW, ex, aX int64
	var ey, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, aY, ez, iU, pb, pc int64
	var pd, pe, pf, pg, ph, aZ, eA, a0, eB, a1, eC, iV, pi, pj, pk, pl int64
	var pm, pn, po, a2, eD, iW, pp, pq, pr, a3, eE, iX, ps, pt, pu, pv int64
	var pw, eF, iY, px, py, pz, pA, pB, S, pC, pD, a4, eG, a5, eH, cJ int64
	var pE, pF, pG, pH, pI, pJ, pK, pL, eI, a6, eJ, iZ, pM, pN, pO, pP int64
	var pQ, pR, pS, eK, i0, pT, pU, pV, pW, pX, pY, pZ, eL, a7, eM, p0 int64
	var p1, p2, p3, p4, p5, p6, p7, eN, p8, p9, qa, qb, qc, qd, eO, a8 int64
	var eP, a9, eQ, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn int64
	var qo float64
	_ = j2
	i1 = m.G0
	b = i1 - 4400
	m.G0 = b
	eR = 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(eR)%32))+uint32(_consts[445]))))
	c = *(*int32)(unsafe.Add(a, uint32(eS<<2)+uint32(_consts[446])))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(eS<<(uint(eR)%32))+uint32(_consts[447]))))
	switch i2 + -1 {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	case 8:
		goto ce
	case 9:
		goto cf
	case 10:
		goto cg
	case 11:
		goto ch
	case 12:
		goto ci
	case 13:
		goto cj
	case 14:
		goto ck
	case 15:
		goto cl
	case 16:
		goto cm
	case 17:
		goto cn
	case 18:
		goto co
	case 19:
		goto cp
	case 20:
		goto cq
	case 21:
		goto cr
	case 22:
		goto cs
	case 23:
		goto ct
	case 24:
		goto cu
	case 25:
		goto cv
	case 26:
		goto cw
	case 27:
		goto cx
	case 28:
		goto cy
	case 29:
		goto cz
	case 30:
		goto cA
	case 31:
		goto cB
	case 32:
		goto cC
	case 33:
		goto cD
	default:
	}
	qo = *(*float64)(unsafe.Add(a, uint32(l2)))
	kB = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[449])))
	if 0 < l6 {
		goto cE
	}
	iO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iO
cF:
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iP
cG:
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iQ
cH:
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iR
cI:
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mA
	m.T0[kB].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(l6)<<32|base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(qo)), b+64, b+48, b+32, b+16, b)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
b:
	m.G0 = b + 4400
	return
c:
	if l6 < 2 {
		eP = -2251799813685248
		goto w
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a8) {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = a8
x:
	if l6 < 3 {
		eQ = -2251799813685248
		goto y
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(a9) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = a9
d:
	qe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qn
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = int64(uint64(eO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eO))
	goto c
e:
	p8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qd
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+352, b+336, b+320)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = int64(uint64(eN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eN))
	goto e
f:
	if l6 < 2 {
		eM = -2251799813685248
		goto B
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a7) {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = a7
C:
	p0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p7
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = int64(uint64(eL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eL))
	goto f
g:
	i0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = i0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(g)
	pT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i0
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+512, b+496, b+480, b+464)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = int64(uint64(eK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eK))
	goto g
h:
	if l6 < 2 {
		eJ = -2251799813685248
		goto F
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a6) {
		goto cM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = a6
G:
	iZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = iZ
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(i)
	pM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iZ
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+640, b+624, b+608, b+592)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(eI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(eI))
	goto h
I:
	iu = 4
	if iu < l6 {
		goto cN
	}
	dK = iu
cO:
	if l6 < dK {
		goto cP
	}
	cE = l6
cQ:
	iv = 4
	if iv < cE {
		goto cR
	}
	cF = iv
cS:
	if 16777217 <= cE {
		goto cT
	}
	cG = cF << 3
	iw = cG + 16
	if uint32(iw) < 8193 {
		goto cU
	}
	kV = Fn1760(m, iw, 72)
	a = m.M
	v = kV
J:
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = iA + v
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cF
	iB = v + 16
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(cI))) = l6
	if cG == iz {
		goto cV
	}
	base.MemoryFill(m, iA+iB, int32(0), cG)
cV:
	if 1 <= l6 {
		goto cW
	}
	eG = -2251799813685248
cX:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(eG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(eG))
K:
	if l6 < 2 {
		eH = -2251799813685248
		goto L
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a5) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = a5
M:
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(v)
	pE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pL
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto b
i:
	iY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = iY
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(k)
	px = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iY
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+816, b+800, b+784)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = int64(uint64(eF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(eF))
	goto i
O:
	if 0 < l6 {
		goto cZ
	}
	eE = -2251799813685248
c0:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(eE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(eE))
P:
	iX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = iX
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(l)
	ps = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iX
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+880, b+864, b+848)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto b
Q:
	if 0 < l6 {
		goto c1
	}
	eD = -2251799813685248
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = int64(uint64(eD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(base.I32_wrap_i64(eD))
R:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(o)
	iW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iW
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iW
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pr
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+960, b+944)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto b
S:
	if 0 < l6 {
		goto c3
	}
	eA = -2251799813685248
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = int64(uint64(eA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(eA))
T:
	if l6 < 2 {
		eB = -2251799813685248
		goto U
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a0) {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = a0
V:
	if l6 < 3 {
		eC = -2251799813685248
		goto W
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(a1) {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = a1
X:
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(p)
	iV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = iV
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iV
	po = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = po
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1040, b+1024, b+1008, b+992)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto b
Y:
	if 0 < l6 {
		goto c7
	}
	ez = -2251799813685248
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = int64(uint64(ez)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(ez))
Z:
	iU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = iU
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(q)
	pb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iU
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto b
j:
	if l6 < 2 {
		ex = -2251799813685248
		goto aa
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aW) {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aW
ab:
	if l6 < 3 {
		ey = -2251799813685248
		goto ac
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aX) {
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aX
ad:
	o1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pa
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = int64(uint64(ew)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(base.I32_wrap_i64(ew))
	goto j
k:
	oV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o0
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1296, b+1280, b+1264)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = int64(uint64(ev)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(ev))
	goto k
l:
	if l6 < 2 {
		er = -2251799813685248
		goto ag
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aS) {
		goto db
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aS
ah:
	if l6 < 3 {
		es = -2251799813685248
		goto ai
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aT) {
		goto dc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aT
aj:
	if l6 < 4 {
		et = -2251799813685248
		goto ak
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aU) {
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
al:
	if l6 < 5 {
		eu = -2251799813685248
		goto am
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aV) {
		goto de
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aV
an:
	oF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l4)))
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = oK
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = oU
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1424, l3, b+1408, b+1392, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = int64(uint64(eq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(eq))
	goto l
m:
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l4)))
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oC
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+1488, l3, b+1472, b+1456, b+1440)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto b
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = int64(uint64(ep)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(base.I32_wrap_i64(ep))
	goto m
n:
	if l6 < 2 {
		en = -2251799813685248
		goto aq
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aQ) {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aQ
ar:
	if l6 < 3 {
		eo = -2251799813685248
		goto as
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aR) {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aR
at:
	iT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = iT
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(s)
	om = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iT
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ow
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1648, b+1632, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(em)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(em))
	goto n
o:
	if l6 < 2 {
		el = -2251799813685248
		goto av
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aP) {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aP
aw:
	oe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ol
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = int64(uint64(ek)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(base.I32_wrap_i64(ek))
	goto o
p:
	if l6 < 2 {
		ej = -2251799813685248
		goto ay
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aO) {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aO
az:
	iS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iS
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(t)
	n5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = od
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iS
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1808, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = int64(uint64(ei)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(base.I32_wrap_i64(ei))
	goto p
q:
	if l6 < 2 {
		ef = -2251799813685248
		goto aB
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aL) {
		goto dj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aL
aC:
	if l6 < 3 {
		eg = -2251799813685248
		goto aD
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aM) {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aM
aE:
	if l6 < 4 {
		eh = -2251799813685248
		goto aF
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aN) {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aN
aG:
	nT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = n4
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1968, b+1952, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto b
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(ee)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(ee))
	goto q
r:
	if l6 < 2 {
		ed = -2251799813685248
		goto aI
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aK) {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aK
aJ:
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l4)))
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nO
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = nS
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2048, l3, b+2032, b+2016, b+2000, b+1984)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto b
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = int64(uint64(ec)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(ec))
	goto r
s:
	if l6 < 2 {
		d2 = -2251799813685248
		goto aL
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aA) {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aA
aM:
	if l6 < 3 {
		d3 = -2251799813685248
		goto aN
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aB) {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aB
aO:
	if l6 < 4 {
		d4 = -2251799813685248
		goto aP
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aC) {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aC
aQ:
	if l6 < 5 {
		d5 = -2251799813685248
		goto aR
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aD) {
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aD
aS:
	if l6 < 6 {
		d6 = -2251799813685248
		goto aT
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aE) {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aE
aU:
	if l6 < 7 {
		d7 = -2251799813685248
		goto aV
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aF) {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aF
aW:
	if l6 < 8 {
		d8 = -2251799813685248
		goto aX
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aG) {
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aG
aY:
	if l6 < 9 {
		d9 = -2251799813685248
		goto aZ
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aH) {
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aH
a0:
	if l6 < 10 {
		ea = -2251799813685248
		goto a1
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l7)+72))
	if 18444492273895866367 < uint64(aI) {
		goto dv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aI
a2:
	if l6 < 11 {
		eb = -2251799813685248
		goto a3
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+80))
	if 18444492273895866367 < uint64(aJ) {
		goto dw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aJ
a4:
	nj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nI
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2256, b+2240, b+2224, b+2208, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = int64(uint64(d1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(base.I32_wrap_i64(d1))
	goto s
t:
	if l6 < 2 {
		dW = -2251799813685248
		goto a6
	}
	av = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(av) {
		goto dx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = av
a7:
	if l6 < 3 {
		dX = -2251799813685248
		goto a8
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aw) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aw
a9:
	if l6 < 4 {
		dY = -2251799813685248
		goto ba
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(ax) {
		goto dz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ax
bb:
	if l6 < 5 {
		dZ = -2251799813685248
		goto bc
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(ay) {
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ay
bd:
	if l6 < 6 {
		d0 = -2251799813685248
		goto be
	}
	az = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(az) {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = az
bf:
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = m6
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ni
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2400, l3, b+2384, b+2368, b+2352, b+2336, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto b
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(dV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(dV))
	goto t
u:
	if l6 < 2 {
		dS = -2251799813685248
		goto bh
	}
	as = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(as) {
		goto dC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = as
bi:
	if l6 < 3 {
		dT = -2251799813685248
		goto bj
	}
	at = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(at) {
		goto dD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = at
bk:
	if l6 < 4 {
		dU = -2251799813685248
		goto bl
	}
	au = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(au) {
		goto dE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = au
bm:
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l4)))
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = mS
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = m0
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2512, l3, b+2496, b+2480, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto b
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(dR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(dR))
	goto u
v:
	if l6 < 2 {
		dP = -2251799813685248
		goto bo
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aq) {
		goto dF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aq
bp:
	if l6 < 3 {
		dQ = -2251799813685248
		goto bq
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(ar) {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ar
br:
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l4)))
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mG
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mM
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2608, l3, b+2592, b+2576, b+2560, b+2544, b+2528)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto b
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(dO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(dO))
	goto v
cD:
	cy = 0
	if cy < l6 {
		goto dH
	}
	dH = 4
dI:
	if cy < dH {
		goto dJ
	}
	cz = cy
dK:
	hF = 4
	if hF < cz {
		goto dL
	}
	cA = hF
dM:
	if 16777217 <= cz {
		goto dN
	}
	cB = cA << 3
	hG = cB + 16
	if uint32(hG) < 8193 {
		goto dO
	}
	kv = Fn1760(m, hG, 72)
	a = m.M
	u = kv
bt:
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = hK + u
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cA
	hL = u + 16
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(cD))) = cy
	if cB == hJ {
		goto dP
	}
	base.MemoryFill(m, hK+hL, int32(0), cB)
dP:
	if l6 < 1 {
		goto dQ
	}
	hM = l6
	dJ = l7
dR:
	N = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if 18444492273895866367 < uint64(N) {
		goto dS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = N
bu:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mj
	Fn1842(m, b+4368, u, b+2688)
	a = m.M
	hO = hM + -1
	if hO != 0 {
		hM = hO
		dJ = dJ + 8
		goto dR
	}
dQ:
	iN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iN
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(u)
	mk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l4)))
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = mp
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+2672, b+2656, b+2640, b+2624)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto b
cC:
	if 1 <= l6 {
		goto dT
	}
	dO = -2251799813685248
	goto bs
cB:
	if 1 <= l6 {
		goto dU
	}
	dR = -2251799813685248
	goto bn
cA:
	if 1 <= l6 {
		goto dV
	}
	dV = -2251799813685248
	goto bg
cz:
	if 1 <= l6 {
		goto dW
	}
	d1 = -2251799813685248
	goto a5
cy:
	if 1 <= l6 {
		goto dX
	}
	ec = -2251799813685248
	goto aK
cx:
	if 1 <= l6 {
		goto dY
	}
	ee = -2251799813685248
	goto aH
cw:
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = mh
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1872, l3, b+1856, b+1840)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto b
cv:
	ho = 4
	if ho < l6 {
		goto dZ
	}
	dD = ho
d0:
	if l6 < dD {
		goto d1
	}
	ct = l6
d2:
	hp = 4
	if hp < ct {
		goto d3
	}
	cu = hp
d4:
	if 16777217 <= ct {
		goto d5
	}
	cv = cu << 3
	hq = cv + 16
	if uint32(hq) < 8193 {
		goto d6
	}
	kp = Fn1760(m, hq, 72)
	a = m.M
	t = kp
bv:
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = hu + t
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = ht
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = cu
	hv = t + 16
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(cx))) = l6
	if cv == ht {
		goto d7
	}
	base.MemoryFill(m, hu+hv, int32(0), cv)
d7:
	if 1 <= l6 {
		goto d8
	}
	ei = -2251799813685248
	goto aA
cu:
	if 1 <= l6 {
		goto d9
	}
	ek = -2251799813685248
	goto ax
ct:
	hc = 4
	if hc < l6 {
		goto ea
	}
	dz = hc
eb:
	if l6 < dz {
		goto ec
	}
	co = l6
ed:
	hd = 4
	if hd < co {
		goto ee
	}
	cp = hd
ef:
	if 16777217 <= co {
		goto eg
	}
	cq = cp << 3
	he = cq + 16
	if uint32(he) < 8193 {
		goto eh
	}
	kk = Fn1760(m, he, 72)
	a = m.M
	s = kk
bw:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = hi + s
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = hh
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cp
	hj = s + 16
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(cs))) = l6
	if cq == hh {
		goto ei
	}
	base.MemoryFill(m, hi+hj, int32(0), cq)
ei:
	if 1 <= l6 {
		goto ej
	}
	em = -2251799813685248
	goto au
cs:
	g2 = 4
	if g2 < l6 {
		goto ek
	}
	dv = g2
el:
	if l6 < dv {
		goto em
	}
	cj = l6
en:
	g3 = 4
	if g3 < cj {
		goto eo
	}
	ck = g3
ep:
	if 16777217 <= cj {
		goto eq
	}
	cl = ck << 3
	g4 = cl + 16
	if uint32(g4) < 8193 {
		goto er
	}
	ke = Fn1760(m, g4, 72)
	a = m.M
	r = ke
bx:
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = g8 + r
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = g7
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ck
	g9 = r + 16
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(cn))) = l6
	if cl == g7 {
		goto es
	}
	base.MemoryFill(m, g8+g9, int32(0), cl)
es:
	if l6 < 1 {
		goto et
	}
	dx = 0
	dy = l7
eu:
	J = *(*int64)(unsafe.Add(a, uint32(dy)))
	if 18444492273895866367 < uint64(J) {
		goto ev
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = J
by:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lU
	Fn1834(m, r, dx, b+1552)
	a = m.M
	hb = dx + 1
	if l6 != hb {
		dx = hb
		dy = dy + 8
		goto eu
	}
et:
	iM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = iM
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(r)
	lV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iM
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1536, b+1520, b+1504)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto b
cr:
	if 1 <= l6 {
		goto ew
	}
	ep = -2251799813685248
	goto ap
cq:
	if 1 <= l6 {
		goto ex
	}
	eq = -2251799813685248
	goto ao
cp:
	if 1 <= l6 {
		goto ey
	}
	ev = -2251799813685248
	goto af
co:
	if 1 <= l6 {
		goto ez
	}
	ew = -2251799813685248
	goto ae
cn:
	dr = 0
	if 1 < l6 {
		goto eA
	}
	ds = 4
eB:
	if dr < ds {
		goto eC
	}
	ce = dr
eD:
	gO = 4
	if gO < ce {
		goto eE
	}
	cf = gO
eF:
	if 16777217 <= ce {
		goto eG
	}
	cg = cf << 3
	gP = cg + 16
	if uint32(gP) < 8193 {
		goto eH
	}
	j9 = Fn1760(m, gP, 72)
	a = m.M
	q = j9
bz:
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = gT + q
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = cf
	gU = q + 16
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(ci))) = dr
	if cg == gS {
		goto eI
	}
	base.MemoryFill(m, gT+gU, int32(0), cg)
eI:
	if l6 < 2 {
		goto Y
	}
	du = l7 + 8
	gV = l6 + -1
eJ:
	I = *(*int64)(unsafe.Add(a, uint32(du)))
	if 18444492273895866367 < uint64(I) {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = I
bA:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lS
	Fn1842(m, b+4368, q, b+1168)
	a = m.M
	gX = gV + -1
	if gX != 0 {
		du = du + 8
		gV = gX
		goto eJ
	}
	goto Y
cm:
	lN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lQ
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, l3, b+1088, b+1072)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto b
cl:
	dn = 0
	b8 = 4
	gD = l6 + -3
	j2 = base.B2i32(l6 < b8)
	if l6 < b8 {
		goto eL
	}
	do = gD
eM:
	if dn < do {
		goto eN
	}
	b9 = dn
eO:
	gE = 4
	if gE < b9 {
		goto eP
	}
	ca = gE
eQ:
	if 16777217 <= b9 {
		goto eR
	}
	cb = ca << 3
	gF = cb + 16
	if uint32(gF) < 8193 {
		goto eS
	}
	j3 = Fn1760(m, gF, 72)
	a = m.M
	p = j3
bB:
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = gJ + p
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ca
	gK = p + 16
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(cd))) = dn
	if cb == gI {
		goto eT
	}
	base.MemoryFill(m, gJ+gK, int32(0), cb)
eT:
	if l6 < b8 {
		goto S
	}
	dq = l7 + 24
	gL = gD
eU:
	H = *(*int64)(unsafe.Add(a, uint32(dq)))
	if 18444492273895866367 < uint64(H) {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = H
bC:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lM
	Fn1842(m, b+4368, p, b+1056)
	a = m.M
	gN = gL + -1
	if gN != 0 {
		dq = dq + 8
		gL = gN
		goto eU
	}
	goto S
ck:
	dj = 0
	if 1 < l6 {
		goto eW
	}
	dk = 4
eX:
	if dj < dk {
		goto eY
	}
	b3 = dj
eZ:
	gt = 4
	if gt < b3 {
		goto e0
	}
	b4 = gt
e1:
	if 16777217 <= b3 {
		goto e2
	}
	b5 = b4 << 3
	gu = b5 + 16
	if uint32(gu) < 8193 {
		goto e3
	}
	jX = Fn1760(m, gu, 72)
	a = m.M
	o = jX
bD:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = gy + o
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b4
	gz = o + 16
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(b7))) = dj
	if b5 == gx {
		goto e4
	}
	base.MemoryFill(m, gy+gz, int32(0), b5)
e4:
	if l6 < 2 {
		goto Q
	}
	dm = l7 + 8
	gA = l6 + -1
e5:
	G = *(*int64)(unsafe.Add(a, uint32(dm)))
	if 18444492273895866367 < uint64(G) {
		goto e6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = G
bE:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lK
	Fn1842(m, b+4368, o, b+976)
	a = m.M
	gC = gA + -1
	if gC != 0 {
		dm = dm + 8
		gA = gC
		goto e5
	}
	goto Q
cj:
	bX = 0
	if bX < l6 {
		goto e7
	}
	dg = 4
e8:
	if bX < dg {
		goto e9
	}
	bY = bX
fa:
	gi = 4
	if gi < bY {
		goto fb
	}
	bZ = gi
fc:
	if 16777217 <= bY {
		goto fd
	}
	b0 = bZ << 3
	gj = b0 + 16
	if uint32(gj) < 8193 {
		goto fe
	}
	jR = Fn1760(m, gj, 72)
	a = m.M
	n = jR
bF:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = gn + n
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = bZ
	gp = n + 16
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(b2))) = bX
	if b0 == gm {
		goto ff
	}
	base.MemoryFill(m, gn+gp, int32(0), b0)
ff:
	if l6 < 1 {
		goto fg
	}
	gq = l6
	di = l7
fh:
	F = *(*int64)(unsafe.Add(a, uint32(di)))
	if 18444492273895866367 < uint64(F) {
		goto fi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = F
bG:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lH
	Fn1842(m, b+4368, n, b+928)
	a = m.M
	gs = gq + -1
	if gs != 0 {
		gq = gs
		di = di + 8
		goto fh
	}
fg:
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(n)
	iL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iL
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lI
	m.T0[c].(func(*base.Module, int32, int32))(m, l0, b+912)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto b
ci:
	dc = 0
	if 1 < l6 {
		goto fj
	}
	dd = 4
fk:
	if dc < dd {
		goto fl
	}
	bS = dc
fm:
	f8 = 4
	if f8 < bS {
		goto fn
	}
	bT = f8
fo:
	if 16777217 <= bS {
		goto fp
	}
	bU = bT << 3
	f9 = bU + 16
	if uint32(f9) < 8193 {
		goto fq
	}
	jM = Fn1760(m, f9, 72)
	a = m.M
	l = jM
bH:
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = gd + l
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bT
	ge = l + 16
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(bW))) = dc
	if bU == gc {
		goto fr
	}
	base.MemoryFill(m, gd+ge, int32(0), bU)
fr:
	if l6 < 2 {
		goto O
	}
	gf = l6 + -1
	df = l7 + 8
fs:
	E = *(*int64)(unsafe.Add(a, uint32(df)))
	if 18444492273895866367 < uint64(E) {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = E
bI:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lF
	Fn1842(m, b+4368, l, b+896)
	a = m.M
	gh = gf + -1
	if gh != 0 {
		gf = gh
		df = df + 8
		goto fs
	}
	goto O
ch:
	fX = 4
	if fX < l6 {
		goto fu
	}
	c8 = fX
fv:
	if l6 < c8 {
		goto fw
	}
	bN = l6
fx:
	fY = 4
	if fY < bN {
		goto fy
	}
	bO = fY
fz:
	if 16777217 <= bN {
		goto fA
	}
	bP = bO << 3
	fZ = bP + 16
	if uint32(fZ) < 8193 {
		goto fB
	}
	jH = Fn1760(m, fZ, 72)
	a = m.M
	k = jH
bJ:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = f3 + k
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bO
	f4 = k + 16
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(bR))) = l6
	if bP == f2 {
		goto fC
	}
	base.MemoryFill(m, f3+f4, int32(0), bP)
fC:
	if 1 <= l6 {
		goto fD
	}
	eF = -2251799813685248
	goto N
cg:
	c4 = 0
	fM = l6 + -2
	if 2 < l6 {
		goto fE
	}
	c5 = 4
fF:
	if c4 < c5 {
		goto fG
	}
	bI = c4
fH:
	fN = 4
	if fN < bI {
		goto fI
	}
	bJ = fN
fJ:
	if 16777217 <= bI {
		goto fK
	}
	bK = bJ << 3
	fO = bK + 16
	if uint32(fO) < 8193 {
		goto fL
	}
	jC = Fn1760(m, fO, 72)
	a = m.M
	j = jC
bK:
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = fS + j
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bJ
	fT = j + 16
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(bM))) = c4
	if bK == fR {
		goto fM
	}
	base.MemoryFill(m, fS+fT, int32(0), bK)
fM:
	if l6 < 3 {
		goto I
	}
	fU = fM
	c7 = l7 + 16
fN:
	C = *(*int64)(unsafe.Add(a, uint32(c7)))
	if 18444492273895866367 < uint64(C) {
		goto fO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = C
bL:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lB
	Fn1842(m, b+4368, j, b+768)
	a = m.M
	fW = fU + -1
	if fW != 0 {
		fU = fW
		c7 = c7 + 8
		goto fN
	}
	goto I
cf:
	fC = 4
	if fC < l6 {
		goto fP
	}
	c0 = fC
fQ:
	if l6 < c0 {
		goto fR
	}
	bD = l6
fS:
	fD = 4
	if fD < bD {
		goto fT
	}
	bE = fD
fU:
	if 16777217 <= bD {
		goto fV
	}
	bF = bE << 3
	fE = bF + 16
	if uint32(fE) < 8193 {
		goto fW
	}
	jx = Fn1760(m, fE, 72)
	a = m.M
	i = jx
bM:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = fI + i
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fH
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bE
	fJ = i + 16
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(bH))) = l6
	if bF == fH {
		goto fX
	}
	base.MemoryFill(m, fI+fJ, int32(0), bF)
fX:
	if 1 <= l6 {
		goto fY
	}
	eI = -2251799813685248
	goto H
ce:
	bx = 0
	if bx < l6 {
		goto fZ
	}
	cX = 4
f0:
	if bx < cX {
		goto f1
	}
	by = bx
f2:
	ft = 4
	if ft < by {
		goto f3
	}
	bz = ft
f4:
	if 16777217 <= by {
		goto f5
	}
	bA = bz << 3
	fu = bA + 16
	if uint32(fu) < 8193 {
		goto f6
	}
	jr = Fn1760(m, fu, 72)
	a = m.M
	h = jr
bN:
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = fy + h
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bz
	fz = h + 16
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(bC))) = bx
	if bA == fx {
		goto f7
	}
	base.MemoryFill(m, fy+fz, int32(0), bA)
f7:
	if l6 < 1 {
		goto f8
	}
	fA = l6
	cZ = l7
f9:
	A = *(*int64)(unsafe.Add(a, uint32(cZ)))
	if 18444492273895866367 < uint64(A) {
		goto ga
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = A
bO:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lu
	Fn1842(m, b+4368, h, b+576)
	a = m.M
	fB = fA + -1
	if fB != 0 {
		fA = fB
		cZ = cZ + 8
		goto f9
	}
f8:
	iK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = iK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(h)
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iK
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+560, b+544)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto b
cd:
	fk = 4
	if fk < l6 {
		goto gb
	}
	cT = fk
gc:
	if l6 < cT {
		goto gd
	}
	bs = l6
ge:
	fl = 4
	if fl < bs {
		goto gf
	}
	bt = fl
gg:
	if 16777217 <= bs {
		goto gh
	}
	bu = bt << 3
	fm = bu + 16
	if uint32(fm) < 8193 {
		goto gi
	}
	jm = Fn1760(m, fm, 72)
	a = m.M
	g = jm
bP:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = fq + g
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = fp
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bt
	fr = g + 16
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(bw))) = l6
	if bu == fp {
		goto gj
	}
	base.MemoryFill(m, fq+fr, int32(0), bu)
gj:
	if 1 <= l6 {
		goto gk
	}
	eK = -2251799813685248
	goto E
cc:
	ln = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lq
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+448, b+432)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto b
cb:
	if 1 <= l6 {
		goto gl
	}
	eL = -2251799813685248
	goto D
ca:
	if 1 <= l6 {
		goto gm
	}
	eN = -2251799813685248
	goto A
b9:
	bm = 0
	if bm < l6 {
		goto gn
	}
	cQ = 4
gp:
	if bm < cQ {
		goto gq
	}
	bn = bm
gr:
	fb = 4
	if fb < bn {
		goto gs
	}
	bo = fb
gt:
	if 16777217 <= bn {
		goto gu
	}
	bp = bo << 3
	fc = bp + 16
	if uint32(fc) < 8193 {
		goto gv
	}
	jf = Fn1760(m, fc, 72)
	a = m.M
	f = jf
bQ:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	br = fg + f
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bo
	fh = f + 16
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(br))) = bm
	if bp == ff {
		goto gw
	}
	base.MemoryFill(m, fg+fh, int32(0), bp)
gw:
	if l6 < 1 {
		goto gx
	}
	fi = l6
	cS = l7
gy:
	y = *(*int64)(unsafe.Add(a, uint32(cS)))
	if 18444492273895866367 < uint64(y) {
		goto gz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = y
bR:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lh
	Fn1842(m, b+4368, f, b+304)
	a = m.M
	fj = fi + -1
	if fj != 0 {
		fi = fj
		cS = cS + 8
		goto gy
	}
gx:
	iJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = iJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = base.F64_convert_i32_u(f)
	li = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iJ
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+288, b+272, b+256)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto b
b8:
	if 1 <= l6 {
		goto gA
	}
	eO = -2251799813685248
	goto z
b7:
	bg = 0
	if bg < l6 {
		goto gB
	}
	cN = 4
gC:
	if bg < cN {
		goto gD
	}
	bh = bg
gE:
	e2 = 4
	if e2 < bh {
		goto gF
	}
	bi = e2
gG:
	if 16777217 <= bh {
		goto gH
	}
	bj = bi << 3
	e3 = bj + 16
	if uint32(e3) < 8193 {
		goto gI
	}
	i9 = Fn1760(m, e3, 72)
	a = m.M
	e = i9
bS:
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = e7 + e
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = e6
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bi
	e8 = e + 16
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(bl))) = bg
	if bj == e6 {
		goto gJ
	}
	base.MemoryFill(m, e7+e8, int32(0), bj)
gJ:
	if l6 < 1 {
		goto gK
	}
	e9 = l6
	cP = l7
gL:
	x = *(*int64)(unsafe.Add(a, uint32(cP)))
	if 18444492273895866367 < uint64(x) {
		goto gM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = x
bT:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = le
	Fn1842(m, b+4368, e, b+160)
	a = m.M
	fa = e9 + -1
	if fa != 0 {
		e9 = fa
		cP = cP + 8
		goto gL
	}
gK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.F64_convert_i32_u(e)
	iI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iI
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lf
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, l3, b+144)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto b
b6:
	ba = 0
	if ba < l6 {
		goto gN
	}
	cK = 4
gO:
	if ba < cK {
		goto gP
	}
	bb = ba
gQ:
	eT = 4
	if eT < bb {
		goto gR
	}
	bc = eT
gS:
	if 16777217 <= bb {
		goto gT
	}
	bd = bc << 3
	eU = bd + 16
	if uint32(eU) < 8193 {
		goto gU
	}
	i3 = Fn1760(m, eU, 72)
	a = m.M
	d = i3
bU:
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = eY + d
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	eZ = d + 16
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bf))) = ba
	if bd == eX {
		goto gV
	}
	base.MemoryFill(m, eY+eZ, int32(0), bd)
gV:
	if l6 < 1 {
		goto gW
	}
	e0 = l6
	cM = l7
gX:
	w = *(*int64)(unsafe.Add(a, uint32(cM)))
	if 18444492273895866367 < uint64(w) {
		goto gY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = w
bV:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k7
	Fn1842(m, b+4368, d, b+128)
	a = m.M
	e1 = e0 + -1
	if e1 != 0 {
		e0 = e1
		cM = cM + 8
		goto gX
	}
gW:
	iH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = iH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_convert_i32_u(d)
	k8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iH
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+112, b+96, b+80)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	goto b
gN:
	cK = l6
	goto gO
gP:
	bb = cK
	goto gQ
gR:
	bc = bb
	goto gS
gT:
	Fn1827(m, base.I64_extend_i32_u(bc))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd+23)>>3))+uint32(_consts[448]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(eV<<1)+uint32(_consts[48]))))
	cL = eV * 12
	be = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[50])))
	if !(uint32(i4) <= uint32(be)) {
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49]))) = be + eW
		i5 = *(*int32)(unsafe.Add(a, _consts[51]))
		i6 = 72
		*(*uint8)(unsafe.Add(a, uint32(i5+int32(uint32(be)>>4)))) = uint8(i6)
		d = be
		goto bU
	}
	i7 = Fn1760(m, eW, 72)
	a = m.M
	d = i7
	goto bU
gY:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto bV
a:
	return
gB:
	cN = l6
	goto gC
gD:
	bh = cN
	goto gE
gF:
	bi = bh
	goto gG
gH:
	Fn1827(m, base.I64_extend_i32_u(bi))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bj+23)>>3))+uint32(_consts[448]))))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(e4<<1)+uint32(_consts[48]))))
	cO = e4 * 12
	bk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[49])))
	ja = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[50])))
	if !(uint32(ja) <= uint32(bk)) {
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[49]))) = bk + e5
		jb = *(*int32)(unsafe.Add(a, _consts[51]))
		jc = 72
		*(*uint8)(unsafe.Add(a, uint32(jb+int32(uint32(bk)>>4)))) = uint8(jc)
		e = bk
		goto bS
	}
	jd = Fn1760(m, e5, 72)
	a = m.M
	e = jd
	goto bS
gM:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto bT
gA:
	X = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(X)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = X
		goto c
	}
	if X&4398046511104 == 0 {
		eO = X
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
	goto c
gn:
	cQ = l6
	goto gp
gq:
	bn = cQ
	goto gr
gs:
	bo = bn
	goto gt
gu:
	Fn1827(m, base.I64_extend_i32_u(bo))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bp+23)>>3))+uint32(_consts[448]))))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(fd<<1)+uint32(_consts[48]))))
	cR = fd * 12
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[49])))
	jg = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[50])))
	if !(uint32(jg) <= uint32(bq)) {
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[49]))) = bq + fe
		jh = *(*int32)(unsafe.Add(a, _consts[51]))
		ji = 72
		*(*uint8)(unsafe.Add(a, uint32(jh+int32(uint32(bq)>>4)))) = uint8(ji)
		f = bq
		goto bQ
	}
	jj = Fn1760(m, fe, 72)
	a = m.M
	f = jj
	goto bQ
gz:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto bR
gm:
	Y = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(Y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Y
		goto e
	}
	if Y&4398046511104 == 0 {
		eN = Y
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
	goto e
gl:
	Z = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(Z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Z
		goto f
	}
	if Z&4398046511104 == 0 {
		eL = Z
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
	goto f
gb:
	cT = l6
	goto gc
gd:
	bs = cT
	goto ge
gf:
	bt = bs
	goto gg
gh:
	Fn1827(m, base.I64_extend_i32_u(bt))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu+23)>>3))+uint32(_consts[448]))))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn<<1)+uint32(_consts[48]))))
	cU = fn * 12
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[49])))
	jn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[50])))
	if !(uint32(jn) <= uint32(bv)) {
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[49]))) = bv + fo
		jo = *(*int32)(unsafe.Add(a, _consts[51]))
		jp = 72
		*(*uint8)(unsafe.Add(a, uint32(jo+int32(uint32(bv)>>4)))) = uint8(jp)
		g = bv
		goto bP
	}
	jq = Fn1760(m, fo, 72)
	a = m.M
	g = jq
	goto bP
gk:
	cV = 0
	cW = l7
gZ:
	z = *(*int64)(unsafe.Add(a, uint32(cW)))
	if 18444492273895866367 < uint64(z) {
		goto g0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = z
bW:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ls
	Fn1834(m, g, cV, b+528)
	a = m.M
	fs = cV + 1
	if l6 != fs {
		cV = fs
		cW = cW + 8
		goto gZ
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(aa) {
		goto g1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = aa
	goto g
g0:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto bW
g1:
	if aa&4398046511104 == 0 {
		eK = aa
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
	goto g
fZ:
	cX = l6
	goto f0
f1:
	by = cX
	goto f2
f3:
	bz = by
	goto f4
f5:
	Fn1827(m, base.I64_extend_i32_u(bz))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bA+23)>>3))+uint32(_consts[448]))))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(fv<<1)+uint32(_consts[48]))))
	cY = fv * 12
	bB = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[49])))
	js = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[50])))
	if !(uint32(js) <= uint32(bB)) {
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[49]))) = bB + fw
		jt = *(*int32)(unsafe.Add(a, _consts[51]))
		ju = 72
		*(*uint8)(unsafe.Add(a, uint32(jt+int32(uint32(bB)>>4)))) = uint8(ju)
		h = bB
		goto bN
	}
	jv = Fn1760(m, fw, 72)
	a = m.M
	h = jv
	goto bN
ga:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto bO
fP:
	c0 = l6
	goto fQ
fR:
	bD = c0
	goto fS
fT:
	bE = bD
	goto fU
fV:
	Fn1827(m, base.I64_extend_i32_u(bE))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF+23)>>3))+uint32(_consts[448]))))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(fF<<1)+uint32(_consts[48]))))
	c1 = fF * 12
	bG = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[49])))
	jy = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[50])))
	if !(uint32(jy) <= uint32(bG)) {
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[49]))) = bG + fG
		jz = *(*int32)(unsafe.Add(a, _consts[51]))
		jA = 72
		*(*uint8)(unsafe.Add(a, uint32(jz+int32(uint32(bG)>>4)))) = uint8(jA)
		i = bG
		goto bM
	}
	jB = Fn1760(m, fG, 72)
	a = m.M
	i = jB
	goto bM
fY:
	c2 = l7
	c3 = 0
g2:
	B = *(*int64)(unsafe.Add(a, uint32(c2)))
	if 18444492273895866367 < uint64(B) {
		goto g3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = B
bX:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lz
	Fn1834(m, i, c3, b+656)
	a = m.M
	fK = c3 + 1
	if l6 != fK {
		c2 = c2 + 8
		c3 = fK
		goto g2
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ab) {
		goto g4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ab
	goto h
g3:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto bX
g4:
	if ab&4398046511104 == 0 {
		eI = ab
		goto H
	}
	fL = b + 4080
	*(*int64)(unsafe.Add(a, uint32(fL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(fL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
	goto h
fE:
	c5 = fM
	goto fF
fG:
	bI = c5
	goto fH
fI:
	bJ = bI
	goto fJ
fK:
	Fn1827(m, base.I64_extend_i32_u(bJ))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bK+23)>>3))+uint32(_consts[448]))))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(fP<<1)+uint32(_consts[48]))))
	c6 = fP * 12
	bL = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[49])))
	jD = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[50])))
	if !(uint32(jD) <= uint32(bL)) {
		*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[49]))) = bL + fQ
		jE = *(*int32)(unsafe.Add(a, _consts[51]))
		jF = 72
		*(*uint8)(unsafe.Add(a, uint32(jE+int32(uint32(bL)>>4)))) = uint8(jF)
		j = bL
		goto bK
	}
	jG = Fn1760(m, fQ, 72)
	a = m.M
	j = jG
	goto bK
fO:
	if C&4398046511104 != 0 {
		fV = b + 4032
		*(*int64)(unsafe.Add(a, uint32(fV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto bL
fu:
	c8 = l6
	goto fv
fw:
	bN = c8
	goto fx
fy:
	bO = bN
	goto fz
fA:
	Fn1827(m, base.I64_extend_i32_u(bO))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bP+23)>>3))+uint32(_consts[448]))))
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(f0<<1)+uint32(_consts[48]))))
	c9 = f0 * 12
	bQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[49])))
	jI = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	if !(uint32(jI) <= uint32(bQ)) {
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[49]))) = bQ + f1
		jJ = *(*int32)(unsafe.Add(a, _consts[51]))
		jK = 72
		*(*uint8)(unsafe.Add(a, uint32(jJ+int32(uint32(bQ)>>4)))) = uint8(jK)
		k = bQ
		goto bJ
	}
	jL = Fn1760(m, f1, 72)
	a = m.M
	k = jL
	goto bJ
fD:
	da = l7
	db = 0
g5:
	D = *(*int64)(unsafe.Add(a, uint32(da)))
	if 18444492273895866367 < uint64(D) {
		goto g6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = D
bY:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lD
	Fn1834(m, k, db, b+832)
	a = m.M
	f6 = db + 1
	if l6 != f6 {
		da = da + 8
		db = f6
		goto g5
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ac) {
		goto g7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ac
	goto i
g6:
	if D&4398046511104 != 0 {
		f5 = b + 3936
		*(*int64)(unsafe.Add(a, uint32(f5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(f5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto bY
g7:
	if ac&4398046511104 == 0 {
		eF = ac
		goto N
	}
	f7 = b + 3920
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(f7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
	goto i
fj:
	dd = l6 + -1
	goto fk
fl:
	bS = dd
	goto fm
fn:
	bT = bS
	goto fo
fp:
	Fn1827(m, base.I64_extend_i32_u(bT))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bU+23)>>3))+uint32(_consts[448]))))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(ga<<1)+uint32(_consts[48]))))
	de = ga * 12
	bV = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[49])))
	jN = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[50])))
	if !(uint32(jN) <= uint32(bV)) {
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[49]))) = bV + gb
		jO = *(*int32)(unsafe.Add(a, _consts[51]))
		jP = 72
		*(*uint8)(unsafe.Add(a, uint32(jO+int32(uint32(bV)>>4)))) = uint8(jP)
		l = bV
		goto bH
	}
	jQ = Fn1760(m, gb, 72)
	a = m.M
	l = jQ
	goto bH
ft:
	if E&4398046511104 != 0 {
		gg = b + 3888
		*(*int64)(unsafe.Add(a, uint32(gg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto bI
e7:
	dg = l6
	goto e8
e9:
	bY = dg
	goto fa
fb:
	bZ = bY
	goto fc
fd:
	Fn1827(m, base.I64_extend_i32_u(bZ))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b0+23)>>3))+uint32(_consts[448]))))
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(gk<<1)+uint32(_consts[48]))))
	dh = gk * 12
	b1 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[49])))
	jS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[50])))
	if !(uint32(jS) <= uint32(b1)) {
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[49]))) = b1 + gl
		jT = *(*int32)(unsafe.Add(a, _consts[51]))
		jU = 72
		*(*uint8)(unsafe.Add(a, uint32(jT+int32(uint32(b1)>>4)))) = uint8(jU)
		n = b1
		goto bF
	}
	jV = Fn1760(m, gl, 72)
	a = m.M
	n = jV
	goto bF
fi:
	if F&4398046511104 != 0 {
		gr = b + 3840
		*(*int64)(unsafe.Add(a, uint32(gr)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gr))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto bG
eW:
	dk = l6 + -1
	goto eX
eY:
	b3 = dk
	goto eZ
e0:
	b4 = b3
	goto e1
e2:
	Fn1827(m, base.I64_extend_i32_u(b4))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b5+23)>>3))+uint32(_consts[448]))))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(gv<<1)+uint32(_consts[48]))))
	dl = gv * 12
	b6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[49])))
	jY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[50])))
	if !(uint32(jY) <= uint32(b6)) {
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[49]))) = b6 + gw
		jZ = *(*int32)(unsafe.Add(a, _consts[51]))
		j0 = 72
		*(*uint8)(unsafe.Add(a, uint32(jZ+int32(uint32(b6)>>4)))) = uint8(j0)
		o = b6
		goto bD
	}
	j1 = Fn1760(m, gw, 72)
	a = m.M
	o = j1
	goto bD
e6:
	if G&4398046511104 != 0 {
		gB = b + 3808
		*(*int64)(unsafe.Add(a, uint32(gB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto bE
eL:
	do = b8
	goto eM
eN:
	b9 = do
	goto eO
eP:
	ca = b9
	goto eQ
eR:
	Fn1827(m, base.I64_extend_i32_u(ca))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cb+23)>>3))+uint32(_consts[448]))))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<1)+uint32(_consts[48]))))
	dp = gG * 12
	cc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[49])))
	j4 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[50])))
	if !(uint32(j4) <= uint32(cc)) {
		*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[49]))) = cc + gH
		j5 = *(*int32)(unsafe.Add(a, _consts[51]))
		j6 = 72
		*(*uint8)(unsafe.Add(a, uint32(j5+int32(uint32(cc)>>4)))) = uint8(j6)
		p = cc
		goto bB
	}
	j7 = Fn1760(m, gH, 72)
	a = m.M
	p = j7
	goto bB
eV:
	if H&4398046511104 != 0 {
		gM = b + 3760
		*(*int64)(unsafe.Add(a, uint32(gM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto bC
eA:
	ds = l6 + -1
	goto eB
eC:
	ce = ds
	goto eD
eE:
	cf = ce
	goto eF
eG:
	Fn1827(m, base.I64_extend_i32_u(cf))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cg+23)>>3))+uint32(_consts[448]))))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(gQ<<1)+uint32(_consts[48]))))
	dt = gQ * 12
	ch = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[49])))
	ka = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[50])))
	if !(uint32(ka) <= uint32(ch)) {
		*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[49]))) = ch + gR
		kb = *(*int32)(unsafe.Add(a, _consts[51]))
		kc = 72
		*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(ch)>>4)))) = uint8(kc)
		q = ch
		goto bz
	}
	kd = Fn1760(m, gR, 72)
	a = m.M
	q = kd
	goto bz
eK:
	if I&4398046511104 != 0 {
		gW = b + 3680
		*(*int64)(unsafe.Add(a, uint32(gW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto bA
ez:
	ad = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ad
		goto j
	}
	if ad&4398046511104 == 0 {
		ew = ad
		goto ae
	}
	gY = b + 3632
	*(*int64)(unsafe.Add(a, uint32(gY)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(gY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	goto j
ey:
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ae)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ae
		goto k
	}
	if ae&4398046511104 == 0 {
		ev = ae
		goto af
	}
	gZ = b + 3584
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(gZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
	goto k
ex:
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(af)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3568)) = af
		goto l
	}
	if af&4398046511104 == 0 {
		eq = af
		goto ao
	}
	g0 = b + 3568
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(g0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	goto l
ew:
	ag = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ag)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ag
		goto m
	}
	if ag&4398046511104 == 0 {
		ep = ag
		goto ap
	}
	g1 = b + 3488
	*(*int64)(unsafe.Add(a, uint32(g1)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(g1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
	goto m
ek:
	dv = l6
	goto el
em:
	cj = dv
	goto en
eo:
	ck = cj
	goto ep
eq:
	Fn1827(m, base.I64_extend_i32_u(ck))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cl+23)>>3))+uint32(_consts[448]))))
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(g5<<1)+uint32(_consts[48]))))
	dw = g5 * 12
	cm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[49])))
	kf = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[50])))
	if !(uint32(kf) <= uint32(cm)) {
		*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[49]))) = cm + g6
		kg = *(*int32)(unsafe.Add(a, _consts[51]))
		kh = 72
		*(*uint8)(unsafe.Add(a, uint32(kg+int32(uint32(cm)>>4)))) = uint8(kh)
		r = cm
		goto bx
	}
	ki = Fn1760(m, g6, 72)
	a = m.M
	r = ki
	goto bx
ev:
	if J&4398046511104 != 0 {
		ha = b + 3472
		*(*int64)(unsafe.Add(a, uint32(ha)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ha))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto by
ea:
	dz = l6
	goto eb
ec:
	co = dz
	goto ed
ee:
	cp = co
	goto ef
eg:
	Fn1827(m, base.I64_extend_i32_u(cp))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cq+23)>>3))+uint32(_consts[448]))))
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(hf<<1)+uint32(_consts[48]))))
	dA = hf * 12
	cr = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[49])))
	kl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[50])))
	if !(uint32(kl) <= uint32(cr)) {
		*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[49]))) = cr + hg
		km = *(*int32)(unsafe.Add(a, _consts[51]))
		kn = 72
		*(*uint8)(unsafe.Add(a, uint32(km+int32(uint32(cr)>>4)))) = uint8(kn)
		s = cr
		goto bw
	}
	ko = Fn1760(m, hg, 72)
	a = m.M
	s = ko
	goto bw
ej:
	dB = 0
	dC = l7
g8:
	K = *(*int64)(unsafe.Add(a, uint32(dC)))
	if 18444492273895866367 < uint64(K) {
		goto g9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = K
bZ:
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = l9
	Fn1834(m, s, dB, b+1664)
	a = m.M
	hl = dB + 1
	if l6 != hl {
		dB = hl
		dC = dC + 8
		goto g8
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ah) {
		goto ha
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ah
	goto n
g9:
	if K&4398046511104 != 0 {
		hk = b + 3440
		*(*int64)(unsafe.Add(a, uint32(hk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto bZ
ha:
	if ah&4398046511104 == 0 {
		em = ah
		goto au
	}
	hm = b + 3424
	*(*int64)(unsafe.Add(a, uint32(hm)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ah)), float64(2.251799813685248e+15))
	goto n
d9:
	ai = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ai
		goto o
	}
	if ai&4398046511104 == 0 {
		ek = ai
		goto ax
	}
	hn = b + 3360
	*(*int64)(unsafe.Add(a, uint32(hn)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ai)), float64(2.251799813685248e+15))
	goto o
dZ:
	dD = l6
	goto d0
d1:
	ct = dD
	goto d2
d3:
	cu = ct
	goto d4
d5:
	Fn1827(m, base.I64_extend_i32_u(cu))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cv+23)>>3))+uint32(_consts[448]))))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(hr<<1)+uint32(_consts[48]))))
	dE = hr * 12
	cw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[49])))
	kq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[50])))
	if !(uint32(kq) <= uint32(cw)) {
		*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[49]))) = cw + hs
		kr = *(*int32)(unsafe.Add(a, _consts[51]))
		ks = 72
		*(*uint8)(unsafe.Add(a, uint32(kr+int32(uint32(cw)>>4)))) = uint8(ks)
		t = cw
		goto bv
	}
	kt = Fn1760(m, hs, 72)
	a = m.M
	t = kt
	goto bv
d8:
	dF = 0
	dG = l7
hb:
	L = *(*int64)(unsafe.Add(a, uint32(dG)))
	if 18444492273895866367 < uint64(L) {
		goto hc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = L
b0:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mb
	Fn1834(m, t, dF, b+1824)
	a = m.M
	hx = dF + 1
	if l6 != hx {
		dF = hx
		dG = dG + 8
		goto hb
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(aj) {
		goto hd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aj
	goto p
hc:
	if L&4398046511104 != 0 {
		hw = b + 3328
		*(*int64)(unsafe.Add(a, uint32(hw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto b0
hd:
	if aj&4398046511104 == 0 {
		ei = aj
		goto aA
	}
	hy = b + 3312
	*(*int64)(unsafe.Add(a, uint32(hy)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aj)), float64(2.251799813685248e+15))
	goto p
dY:
	ak = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ak
		goto q
	}
	if ak&4398046511104 == 0 {
		ee = ak
		goto aH
	}
	hz = b + 3264
	*(*int64)(unsafe.Add(a, uint32(hz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ak)), float64(2.251799813685248e+15))
	goto q
dX:
	al = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(al)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3200)) = al
		goto r
	}
	if al&4398046511104 == 0 {
		ec = al
		goto aK
	}
	hA = b + 3200
	*(*int64)(unsafe.Add(a, uint32(hA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(al)), float64(2.251799813685248e+15))
	goto r
dW:
	am = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3168)) = am
		goto s
	}
	if am&4398046511104 == 0 {
		d1 = am
		goto a5
	}
	hB = b + 3168
	*(*int64)(unsafe.Add(a, uint32(hB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(am)), float64(2.251799813685248e+15))
	goto s
dV:
	an = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2992)) = an
		goto t
	}
	if an&4398046511104 == 0 {
		dV = an
		goto bg
	}
	hC = b + 2992
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(an)), float64(2.251799813685248e+15))
	goto t
dU:
	ao = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ao
		goto u
	}
	if ao&4398046511104 == 0 {
		dR = ao
		goto bn
	}
	hD = b + 2896
	*(*int64)(unsafe.Add(a, uint32(hD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	goto u
dT:
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ap
		goto v
	}
	if ap&4398046511104 == 0 {
		dO = ap
		goto bs
	}
	hE = b + 2832
	*(*int64)(unsafe.Add(a, uint32(hE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ap)), float64(2.251799813685248e+15))
	goto v
dH:
	dH = l6
	goto dI
dJ:
	cz = dH
	goto dK
dL:
	cA = cz
	goto dM
dN:
	Fn1827(m, base.I64_extend_i32_u(cA))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cB+23)>>3))+uint32(_consts[448]))))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(hH<<1)+uint32(_consts[48]))))
	dI = hH * 12
	cC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[49])))
	kw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[50])))
	if !(uint32(kw) <= uint32(cC)) {
		*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[49]))) = cC + hI
		kx = *(*int32)(unsafe.Add(a, _consts[51]))
		ky = 72
		*(*uint8)(unsafe.Add(a, uint32(kx+int32(uint32(cC)>>4)))) = uint8(ky)
		u = cC
		goto bt
	}
	kz = Fn1760(m, hI, 72)
	a = m.M
	u = kz
	goto bt
dS:
	if N&4398046511104 != 0 {
		hN = b + 2784
		*(*int64)(unsafe.Add(a, uint32(hN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto bu
he:
	V = b + 2720
	Q = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(Q) {
		goto hf
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(V))) = Q
b1:
	if l6 == 3 {
		goto cH
	}
	W = b + 2704
	R = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(R) {
		goto hg
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(W))) = R
b2:
	goto cI
hh:
	U = b + 2736
	P = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(P) {
		goto hi
	}
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(U))) = P
b3:
	if 2 < uint32(l6) {
		goto he
	}
	goto cG
cE:
	T = b + 2752
	O = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(O) {
		goto hj
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(T))) = O
b4:
	if l6 != 1 {
		goto hh
	}
	goto cF
hj:
	if O&4398046511104 != 0 {
		Fn1739(m, T, O)
		a = m.M
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto b4
hi:
	if P&4398046511104 != 0 {
		Fn1739(m, U, P)
		a = m.M
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto b3
hf:
	if Q&4398046511104 != 0 {
		Fn1739(m, V, Q)
		a = m.M
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto b1
hg:
	if R&4398046511104 != 0 {
		Fn1739(m, W, R)
		a = m.M
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto b2
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(dP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(dP))
	goto bp
dF:
	if aq&4398046511104 == 0 {
		dP = aq
		goto bo
	}
	hP = b + 2816
	*(*int64)(unsafe.Add(a, uint32(hP)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aq)), float64(2.251799813685248e+15))
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = int64(uint64(dQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(base.I32_wrap_i64(dQ))
	goto br
dG:
	if ar&4398046511104 == 0 {
		dQ = ar
		goto bq
	}
	hQ = b + 2800
	*(*int64)(unsafe.Add(a, uint32(hQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ar)), float64(2.251799813685248e+15))
	goto br
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = int64(uint64(dS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(base.I32_wrap_i64(dS))
	goto bi
dC:
	if as&4398046511104 == 0 {
		dS = as
		goto bh
	}
	hR = b + 2880
	*(*int64)(unsafe.Add(a, uint32(hR)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(as)), float64(2.251799813685248e+15))
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = int64(uint64(dT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(base.I32_wrap_i64(dT))
	goto bk
dD:
	if at&4398046511104 == 0 {
		dT = at
		goto bj
	}
	hS = b + 2864
	*(*int64)(unsafe.Add(a, uint32(hS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(at)), float64(2.251799813685248e+15))
	goto bk
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(dU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(dU))
	goto bm
dE:
	if au&4398046511104 == 0 {
		dU = au
		goto bl
	}
	hT = b + 2848
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(au)), float64(2.251799813685248e+15))
	goto bm
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = int64(uint64(dW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(dW))
	goto a7
dx:
	if av&4398046511104 == 0 {
		dW = av
		goto a6
	}
	hU = b + 2976
	*(*int64)(unsafe.Add(a, uint32(hU)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(av)), float64(2.251799813685248e+15))
	goto a7
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(dX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(dX))
	goto a9
dy:
	if aw&4398046511104 == 0 {
		dX = aw
		goto a8
	}
	hV = b + 2960
	*(*int64)(unsafe.Add(a, uint32(hV)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aw)), float64(2.251799813685248e+15))
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = int64(uint64(dY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(base.I32_wrap_i64(dY))
	goto bb
dz:
	if ax&4398046511104 == 0 {
		dY = ax
		goto ba
	}
	hW = b + 2944
	*(*int64)(unsafe.Add(a, uint32(hW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ax)), float64(2.251799813685248e+15))
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(dZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(dZ))
	goto bd
dA:
	if ay&4398046511104 == 0 {
		dZ = ay
		goto bc
	}
	hX = b + 2928
	*(*int64)(unsafe.Add(a, uint32(hX)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ay)), float64(2.251799813685248e+15))
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(d0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(d0))
	goto bf
dB:
	if az&4398046511104 == 0 {
		d0 = az
		goto be
	}
	hY = b + 2912
	*(*int64)(unsafe.Add(a, uint32(hY)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(az)), float64(2.251799813685248e+15))
	goto bf
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(d2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(d2))
	goto aM
dn:
	if aA&4398046511104 == 0 {
		d2 = aA
		goto aL
	}
	hZ = b + 3152
	*(*int64)(unsafe.Add(a, uint32(hZ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aA)), float64(2.251799813685248e+15))
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(d3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(d3))
	goto aO
do:
	if aB&4398046511104 == 0 {
		d3 = aB
		goto aN
	}
	h0 = b + 3136
	*(*int64)(unsafe.Add(a, uint32(h0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = int64(uint64(d4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(base.I32_wrap_i64(d4))
	goto aQ
dp:
	if aC&4398046511104 == 0 {
		d4 = aC
		goto aP
	}
	h1 = b + 3120
	*(*int64)(unsafe.Add(a, uint32(h1)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(d5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(d5))
	goto aS
dq:
	if aD&4398046511104 == 0 {
		d5 = aD
		goto aR
	}
	h2 = b + 3104
	*(*int64)(unsafe.Add(a, uint32(h2)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(d6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(d6))
	goto aU
dr:
	if aE&4398046511104 == 0 {
		d6 = aE
		goto aT
	}
	h3 = b + 3088
	*(*int64)(unsafe.Add(a, uint32(h3)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aE)), float64(2.251799813685248e+15))
	goto aU
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = int64(uint64(d7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(base.I32_wrap_i64(d7))
	goto aW
ds:
	if aF&4398046511104 == 0 {
		d7 = aF
		goto aV
	}
	h4 = b + 3072
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aF)), float64(2.251799813685248e+15))
	goto aW
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = int64(uint64(d8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(base.I32_wrap_i64(d8))
	goto aY
dt:
	if aG&4398046511104 == 0 {
		d8 = aG
		goto aX
	}
	h5 = b + 3056
	*(*int64)(unsafe.Add(a, uint32(h5)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = int64(uint64(d9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(d9))
	goto a0
du:
	if aH&4398046511104 == 0 {
		d9 = aH
		goto aZ
	}
	h6 = b + 3040
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(ea)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(ea))
	goto a2
dv:
	if aI&4398046511104 == 0 {
		ea = aI
		goto a1
	}
	h7 = b + 3024
	*(*int64)(unsafe.Add(a, uint32(h7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = int64(uint64(eb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(eb))
	goto a4
dw:
	if aJ&4398046511104 == 0 {
		eb = aJ
		goto a3
	}
	h8 = b + 3008
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
	goto a4
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(ed)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(ed))
	goto aJ
dm:
	if aK&4398046511104 == 0 {
		ed = aK
		goto aI
	}
	h9 = b + 3184
	*(*int64)(unsafe.Add(a, uint32(h9)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(h9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
	goto aJ
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(ef)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(ef))
	goto aC
dj:
	if aL&4398046511104 == 0 {
		ef = aL
		goto aB
	}
	ia = b + 3248
	*(*int64)(unsafe.Add(a, uint32(ia)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ia))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(eg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(eg))
	goto aE
dk:
	if aM&4398046511104 == 0 {
		eg = aM
		goto aD
	}
	ib = b + 3232
	*(*int64)(unsafe.Add(a, uint32(ib)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ib))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = int64(uint64(eh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(eh))
	goto aG
dl:
	if aN&4398046511104 == 0 {
		eh = aN
		goto aF
	}
	ic = b + 3216
	*(*int64)(unsafe.Add(a, uint32(ic)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ic))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	goto aG
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = int64(uint64(ej)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(base.I32_wrap_i64(ej))
	goto az
di:
	if aO&4398046511104 == 0 {
		ej = aO
		goto ay
	}
	id = b + 3296
	*(*int64)(unsafe.Add(a, uint32(id)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(id))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
	goto az
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = int64(uint64(el)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(base.I32_wrap_i64(el))
	goto aw
dh:
	if aP&4398046511104 == 0 {
		el = aP
		goto av
	}
	ie = b + 3344
	*(*int64)(unsafe.Add(a, uint32(ie)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ie))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
	goto aw
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = int64(uint64(en)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(en))
	goto ar
df:
	if aQ&4398046511104 == 0 {
		en = aQ
		goto aq
	}
	ig = b + 3408
	*(*int64)(unsafe.Add(a, uint32(ig)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ig))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aQ)), float64(2.251799813685248e+15))
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = int64(uint64(eo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(base.I32_wrap_i64(eo))
	goto at
dg:
	if aR&4398046511104 == 0 {
		eo = aR
		goto as
	}
	ih = b + 3392
	*(*int64)(unsafe.Add(a, uint32(ih)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ih))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
	goto at
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(er)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(er))
	goto ah
db:
	if aS&4398046511104 == 0 {
		er = aS
		goto ag
	}
	ii = b + 3552
	*(*int64)(unsafe.Add(a, uint32(ii)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ii))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aS)), float64(2.251799813685248e+15))
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = int64(uint64(es)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(base.I32_wrap_i64(es))
	goto aj
dc:
	if aT&4398046511104 == 0 {
		es = aT
		goto ai
	}
	ij = b + 3536
	*(*int64)(unsafe.Add(a, uint32(ij)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ij))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aT)), float64(2.251799813685248e+15))
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(et)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(et))
	goto al
dd:
	if aU&4398046511104 == 0 {
		et = aU
		goto ak
	}
	ik = b + 3520
	*(*int64)(unsafe.Add(a, uint32(ik)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ik))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aU)), float64(2.251799813685248e+15))
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = int64(uint64(eu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(eu))
	goto an
de:
	if aV&4398046511104 == 0 {
		eu = aV
		goto am
	}
	il = b + 3504
	*(*int64)(unsafe.Add(a, uint32(il)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(il))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aV)), float64(2.251799813685248e+15))
	goto an
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(ex)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(ex))
	goto ab
c9:
	if aW&4398046511104 == 0 {
		ex = aW
		goto aa
	}
	im = b + 3616
	*(*int64)(unsafe.Add(a, uint32(im)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(im))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aW)), float64(2.251799813685248e+15))
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = int64(uint64(ey)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(ey))
	goto ad
da:
	if aX&4398046511104 == 0 {
		ey = aX
		goto ac
	}
	in = b + 3600
	*(*int64)(unsafe.Add(a, uint32(in)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(in))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aX)), float64(2.251799813685248e+15))
	goto ad
c7:
	aY = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aY)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aY
		goto Z
	}
	if aY&4398046511104 == 0 {
		ez = aY
		goto c8
	}
	io = b + 3664
	*(*int64)(unsafe.Add(a, uint32(io)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(io))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aY)), float64(2.251799813685248e+15))
	goto Z
c3:
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aZ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aZ
		goto T
	}
	if aZ&4398046511104 == 0 {
		eA = aZ
		goto c4
	}
	ip = b + 3744
	*(*int64)(unsafe.Add(a, uint32(ip)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ip))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aZ)), float64(2.251799813685248e+15))
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(eB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(eB))
	goto V
c5:
	if a0&4398046511104 == 0 {
		eB = a0
		goto U
	}
	iq = b + 3728
	*(*int64)(unsafe.Add(a, uint32(iq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(eC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(eC))
	goto X
c6:
	if a1&4398046511104 == 0 {
		eC = a1
		goto W
	}
	ir = b + 3712
	*(*int64)(unsafe.Add(a, uint32(ir)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ir))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
	goto X
c1:
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(a2)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3792)) = a2
		goto R
	}
	if a2&4398046511104 == 0 {
		eD = a2
		goto c2
	}
	is = b + 3792
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(is))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a2)), float64(2.251799813685248e+15))
	goto R
cZ:
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(a3)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3872)) = a3
		goto P
	}
	if a3&4398046511104 == 0 {
		eE = a3
		goto c0
	}
	it = b + 3872
	*(*int64)(unsafe.Add(a, uint32(it)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(it))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a3)), float64(2.251799813685248e+15))
	goto P
cN:
	dK = l6
	goto cO
cP:
	cE = dK
	goto cQ
cR:
	cF = cE
	goto cS
cT:
	Fn1827(m, base.I64_extend_i32_u(cF))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cG+23)>>3))+uint32(_consts[448]))))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(ix<<1)+uint32(_consts[48]))))
	dL = ix * 12
	cH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[49])))
	kW = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[50])))
	if !(uint32(kW) <= uint32(cH)) {
		*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[49]))) = cH + iy
		kX = *(*int32)(unsafe.Add(a, _consts[51]))
		kY = 72
		*(*uint8)(unsafe.Add(a, uint32(kX+int32(uint32(cH)>>4)))) = uint8(kY)
		v = cH
		goto J
	}
	kZ = Fn1760(m, iy, 72)
	a = m.M
	v = kZ
	goto J
cW:
	dM = l7
	dN = 0
hk:
	S = *(*int64)(unsafe.Add(a, uint32(dM)))
	if 18444492273895866367 < uint64(S) {
		goto hl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = S
b5:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = pD
	Fn1834(m, v, dN, b+752)
	a = m.M
	iD = dN + 1
	if l6 != iD {
		dM = dM + 8
		dN = iD
		goto hk
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(a4) {
		goto hm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = a4
	goto K
hl:
	if S&4398046511104 != 0 {
		iC = b + 4016
		*(*int64)(unsafe.Add(a, uint32(iC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(iC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto b5
hm:
	if a4&4398046511104 == 0 {
		eG = a4
		goto cX
	}
	iE = b + 4000
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a4)), float64(2.251799813685248e+15))
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = int64(uint64(eH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(eH))
	goto M
cY:
	if a5&4398046511104 == 0 {
		eH = a5
		goto L
	}
	iF = b + 3984
	*(*int64)(unsafe.Add(a, uint32(iF)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a5)), float64(2.251799813685248e+15))
	goto M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = int64(uint64(eJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(base.I32_wrap_i64(eJ))
	goto G
cM:
	if a6&4398046511104 == 0 {
		eJ = a6
		goto F
	}
	iG = b + 4064
	*(*int64)(unsafe.Add(a, uint32(iG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a6)), float64(2.251799813685248e+15))
	goto G
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = int64(uint64(eM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eM))
	goto C
cL:
	if a7&4398046511104 == 0 {
		eM = a7
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a7)), float64(2.251799813685248e+15))
	goto C
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = int64(uint64(eP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eP))
	goto x
cJ:
	if a8&4398046511104 == 0 {
		eP = a8
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a8)), float64(2.251799813685248e+15))
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = int64(uint64(eQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eQ))
	goto d
cK:
	if a9&4398046511104 == 0 {
		eQ = a9
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a9)), float64(2.251799813685248e+15))
	goto d
	goto d
}
