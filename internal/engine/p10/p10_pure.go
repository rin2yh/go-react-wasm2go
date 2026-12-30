package p10

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p9"
	"unsafe"
)

func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, gl, b, cm, h, g, i, k, l, o, p, s, v, aw, bc, bd int32
	var be, cn, gm, gn, co, cp, bw, bf, gp, gq, gr, gs, x, gt, bg, cq int32
	var cr, gu, cs, gv, ct, cu, gw, Q, E, gx, cv, gy, cw, cx, gz, gA int32
	var gB, cy, gC, cz, cA, gD, gE, gF, bx, cB, by, ax, gG, cC, cD, cE int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, cF, cG, gR, gS, cH, bz int32
	var bA, a5, cI, gT, gU, cJ, gV, cK, gW, cL, cM, d, e, c, f, cN int32
	var gX, gY, cO, gZ, cP, g0, cQ, cR, bB, bh, g1, g2, g3, g4, bi, g5 int32
	var g6, bj, cS, cT, cU, bk, g7, g8, cV, g9, ha, ap, hb, a6, bC, cW int32
	var bD, hc, hd, he, bE, bF, bG, hf, hg, cX, cY, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, cZ, c0, bH, bl, ht, hu, hv, hw, bm int32
	var hx, hy, bn, c1, c2, c3, bo, hz, hA, c4, hB, hC, aq, hD, a7, bI int32
	var c5, bJ, hE, hF, hG, bK, bL, bM, hH, hI, c6, c7, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, c8, am, ay, hT, hU, X, hV, hW, hX, hY int32
	var bN, aV, az, hZ, h0, h1, c9, h2, h3, h4, h5, ar, h6, h7, h8, h9 int32
	var j, aA, bO, da, V, Y, ia, ib, ic, id, ie, bP, aW, aB, ig, ih int32
	var ii, db, ij, ik, il, im, an, bp, in, io, ip, n, iq, ir, is, dc int32
	var dd, it, iu, iv, de, df, iw, ix, iy, iz, bQ, iA, iB, iC, bR, R int32
	var aC, bS, aX, aD, iD, iE, iF, dg, iG, iH, iI, iJ, F, bT, as, aE int32
	var iK, iL, iM, dh, iN, iO, iP, iQ, Z, di, dj, iR, q, r, B, S int32
	var iS, iT, iU, iV, dk, bU, aF, aY, dl, bV, iW, iX, iY, dm, iZ, i0 int32
	var i1, i2, t, bW, aG, aZ, i3, i4, i5, dn, i6, i7, i8, i9, a8, u int32
	var do, dp, ja, a9, a0, jb, at, dq, dr, jc, bq, bX, C, aa, bY, jd int32
	var je, ds, bZ, a1, aH, dt, du, b0, jf, jg, jh, ji, jj, jk, jl, jm int32
	var y, dv, b1, a2, aI, dw, dx, b2, jn, jo, jp, jq, jr, js, jt, ju int32
	var D, dy, dz, jv, z, A, dA, b3, a3, aJ, ao, dB, dC, b4, jw, jx int32
	var jy, jz, jA, jB, jC, T, jD, b5, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, dD, jQ, jR, b6, jS, jT, jU, G, H, I, J, K int32
	var L, N, O, jV, jW, ab, ac, ad, ae, af, ag, ah, ai, aj, dE, dF int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int32
	var dG, dH, b7, dI, dJ, kd, b8, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr int32
	var w, dK, dL, ks, kt, dM, ku, kv, dN, kw, kx, ky, kz, dO, dP, dQ int64
	var kA, dR, dS, dT, br, kB, dU, dV, kC, dW, kD, kE, kF, dX, dY, dZ int64
	var d0, kG, kH, kI, kJ, kK, kL, d1, d2, d3, d4, b9, kM, kN, kO, kP int64
	var kQ, d5, d6, ca, kR, kS, kT, kU, kV, d7, d8, kW, d9, kX, kY, kZ int64
	var ea, eb, k0, k1, k2, k3, k4, k5, ec, ed, k6, k7, ee, ef, k8, k9 int64
	var eg, eh, la, lb, ei, lc, ld, ej, le, lf, ek, el, lg, lh, em, en int64
	var li, lj, cb, eo, bs, ep, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int64
	var lu, aK, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, eq, er, lN, es, lO, lP, lQ, lR, lS, et, eu, lT int64
	var lU, ev, lV, lW, ew, ex, ey, ez, lX, lY, lZ, l4, l5, l6, l7, l8 int64
	var l9, ma, mb, mc, cc, aL, md, me, mf, mg, mh, mi, mj, mk, ml, mm int64
	var mn, mo, mp, mq, mr, ms, mt, mu, eA, eB, mv, eC, mw, mx, my, mz int64
	var mA, eD, eE, mB, mC, eF, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, eG, eH, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, eI, eJ int64
	var mZ, m0, m1, m2, m3, m4, eK, m5, m6, m7, m8, m9, eL, na, nb, nc int64
	var aM, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, eM, eN, nv, eO, nw, nx, ny, nz, nA, nB, nC, aN, nD int64
	var cd, eP, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR int64
	var nS, nT, nU, au, eQ, nV, nW, nX, nY, eR, nZ, n0, n1, n2, n3, eS int64
	var n4, n5, n6, n7, n8, aO, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, oo, op, oq, eT, eU, or, eV, os, ot, ou, ov int64
	var ow, ox, oy, ce, aP, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ int64
	var oK, oL, oM, oN, oO, oP, oQ, eW, eX, oR, eY, oS, oT, oU, oV, oW int64
	var eZ, e0, oX, oY, oZ, o0, e1, cf, e2, o1, o2, e3, o3, o4, o5, o6 int64
	var o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, e4, aQ, e5, e6, pi int64
	var pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py int64
	var pz, pA, pB, pC, pD, pE, e7, aR, e8, e9, pF, pG, pH, pI, pJ, pK int64
	var pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, fa int64
	var fb, p0, p1, p2, p3, fc, aS, fd, fe, p4, ff, p5, p6, p7, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, bt, fg, fh, qs, qt, fi, qu, fj, fk, qv, qw, qx, qy, qz int64
	var qA, fl, fm, qB, qC, qD, qE, bu, fn, qF, qG, fo, fp, qH, qI, qJ int64
	var qK, cg, qL, qM, qN, qO, qP, fq, fr, fs, ft, qQ, qR, qS, qT, qU int64
	var qV, fu, qW, qX, qY, qZ, q0, fv, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, rd, re, rf, rg, rh, fw, fx, fy, ri, rj, rk, rl int64
	var rm, rn, ro, fz, rp, rq, rr, rs, bv, fA, rt, ru, rv, rw, fB, fC int64
	var rx, ry, ch, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI int64
	var rJ, rK, fD, fE, fF, ci, fG, fH, fI, fJ, fK, rL, fL, fM, fN, fO float64
	var rM, fP, fQ, fR, fS, rN, fT, U, rO, fU, fV, fW, rP, cj, rQ, rR float64
	var ba, fX, fY, rS, fZ, f0, f1, f2, rT, W, rU, ck, aT, rV, f3, rW float64
	var rX, rY, rZ, av, f4, cl, ak, a4, r0, r1, r2, bb, f5, f6, r3, r4 float64
	var r5, r6, r7, r8, al, r9, aU, sa, sb, f7, f8, sc, sd, f9, ga, gb float64
	var gc, se, sf, sg, gd, sh, ge, gf, gg, gh, gi, gj, gk float64
	_, _, _, _, _, _, _, _, _ = gS, gT, hT, hU, h8, ia, iq, jM, jV
	P = 0
	gl = m.G0
	b = gl - 6912
	m.G0 = b
	cm = -1
	h = P
	g = P
	i = P
	k = P
	l = P
	o = P
	p = P
	s = P
	v = P
	aw = P
	bc = P
	bd = P
	be = P
	cn = P
aS:
	if cm == 1 {
		d = aw
		e = bc
		c = bd
		f = be
		cN = cn
		goto X
	}
	if 33030144 <= uint32(b+4704) {
		goto Y
	}
	gm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gm-(b+4704)) < 131073 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = be
	Fn935(m, b+4704)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
Y:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = be
	co = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[52]))))
	bw = co * 12
	bf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[53])))
	gp = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[54])))
	if uint32(gp) <= uint32(bf) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[53]))) = bf + cp
	gq = *(*int32)(unsafe.Add(a, _consts[55]))
	gr = 37
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(bf)>>4)))) = uint8(gr)
	x = bf
aU:
	gt = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(gt+x))) = l1
	bg = x + 32
	cq = 0
aV:
	cr = 0
	gu = *(*int32)(unsafe.Add(a, _consts[56]))
	cs = gu + bg
	*(*uint8)(unsafe.Add(a, uint32(cs+-16))) = uint8(cr)
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(cs+-24))) = dK
	gv = *(*int32)(unsafe.Add(a, _consts[56]))
	ct = gv + bg
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(ct+-8))) = dK
	cu = cq + 2
	if 2 != cu {
		bg = bg + 32
		cq = cu
		goto aV
	}
	gw = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(gw+x)+4)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	E = Q + x
	rJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = rJ
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+32)) = uint8(dL)
	if uint32(base.I32_wrap_i64(dL)) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	gx = 0
	cv = *(*int32)(unsafe.Add(a, _consts[57]))
	if cv == gx {
		goto p
	}
	if uint32(x) < uint32(cv) {
		goto aW
	}
	gy = *(*int32)(unsafe.Add(a, _consts[58]))
	cw = int32(uint32(x) >> 5)
	cx = gy + cw&134217472 + cw&224
	ks = *(*int64)(unsafe.Add(a, uint32(cx)))
	kt = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if ks&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(kt^-1) == 0 {
		goto p
	}
aW:
	gz = *(*int32)(unsafe.Add(a, _consts[59]))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(x)>>9)))) = uint8(gA)
p:
	rK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = rK
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(dM)
	if uint32(base.I32_wrap_i64(dM)) < 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	gB = 0
	cy = *(*int32)(unsafe.Add(a, _consts[57]))
	if cy == gB {
		goto q
	}
	if uint32(x) < uint32(cy) {
		goto aX
	}
	gC = *(*int32)(unsafe.Add(a, _consts[58]))
	cz = int32(uint32(x) >> 5)
	cA = gC + cz&134217472 + cz&224
	ku = *(*int64)(unsafe.Add(a, uint32(cA)))
	kv = *(*int64)(unsafe.Add(a, uint32(cA)+16))
	if ku&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(kv^-1) == 0 {
		goto q
	}
aX:
	gD = *(*int32)(unsafe.Add(a, _consts[59]))
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(gD+int32(uint32(x)>>9)))) = uint8(gE)
q:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(dN+-1) {
		goto aY
	}
	fD = *(*float64)(unsafe.Add(a, uint32(l2)))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto Z
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
aa:
	m.G0 = b + 6912
	return
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rI
	goto aa
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
	goto ac
aZ:
	rF = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rG
	goto ac
a:
	kc = int32(m.ExcTag)
	rE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if kc == 0 {
		goto a0
	}
	m.ExcPending = 1
a1:
	return
X:
	if cN != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[60]))
	cO = Fn2512(m, gX, 6)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[56]))
	cP = cO + gZ
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(cP))) = gY + 157
	*(*int64)(unsafe.Add(a, uint32(d))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	fK = base.F64_convert_i32_u(cO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fK
	g0 = 2
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[52]))))
	bB = cQ * 12
	bh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[53])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[54])))
	if uint32(g1) <= uint32(bh) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[53]))) = bh + cR
	g2 = *(*int32)(unsafe.Add(a, _consts[55]))
	g3 = 7
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(bh)>>4)))) = uint8(g3)
	bi = bh
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(bi)
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[56]))
	bj = g6 + bi
	*(*uint16)(unsafe.Add(a, uint32(bj)+2)) = uint16(g0)
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(g5)
	*(*int64)(unsafe.Add(a, uint32(bj)+4)) = 65536
	cS = bi + 16
	cT = 2147483647
	if uint32(cS) < uint32(cT) {
		goto a5
	}
	cU = cT
a6:
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cU
	rL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bk = c + base.I32_trunc_sat_f64_u(rL)
	g7 = 6
	*(*uint8)(unsafe.Add(a, uint32(bk)+16)) = uint8(g7)
	*(*float64)(unsafe.Add(a, uint32(bk)+24)) = fK
	g8 = 1
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(g8)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if cV != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	g9 = 0
	ha = m.G0
	ap = ha - 32
	m.G0 = ap
	hb = *(*int32)(unsafe.Add(a, _consts[56]))
	a6 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[62])))
	bC = Fn2603(m, a6, a6)
	a = m.M
	cW = a6 << 3
	if cW == g9 {
		goto a8
	}
	bD = *(*int32)(unsafe.Add(a, _consts[56]))
	hc = *(*int32)(unsafe.Add(a, uint32(bD+bC)+4))
	base.MemoryCopy(m, bD+hc, bD+91192, cW)
a8:
	if a6 < 1 {
		goto a9
	}
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[56]))
	bE = 91192
	bF = hd
	bG = he
ba:
	dU = *(*int64)(unsafe.Add(a, uint32(bG+bE)))
	if dU&-8796093022208 != -1618481116086272 {
		cX = bG
		goto bb
	}
	hf = Fn2612(m, base.I32_wrap_i64(dU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ap)+16)) = base.F64_convert_i32_u(hf)
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = dV
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = dV
	kC = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(ap))) = kC
	Fn2609(m, bC, bF, ap)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, _consts[56]))
	cX = hg
bb:
	cY = bF + 1
	if a6 != cY {
		bE = bE + 8
		bF = cY
		bG = cX
		goto ba
	}
a9:
	m.G0 = ap + 32
	dW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = dW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dW
	Fn1487(m, b+4312, b+2576, 1059416, b+2560)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
bc:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dY
	Fn2643(m, b+4688, b+2544, 91144, 1059488)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d)))
	if hj != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	Fn2532(m, 42, 67560)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto ab
aT:
	gs = Fn2534(m, cp, 37)
	a = m.M
	x = gs
	goto aU
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	fF = base.F64_convert_i32_u(bx)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fF
	cB = Q + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+528)))
	ci = *(*float64)(unsafe.Add(a, uint32(cB)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(by) & 255
	ax = b + 4696
	if 1 < uint32((by+-1)&255) {
		goto be
	}
	fG = float64(0)
	if base.F64_gt(ci, fG)|base.F64_lt(ci, fG) == 1 {
		goto i
	}
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	fH = base.F64_convert_i32_u(cC)
	cD = cC
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fH
	cE = Q + cD
	gH = 2
	*(*uint8)(unsafe.Add(a, uint32(cE)+528)) = uint8(gH)
	*(*int64)(unsafe.Add(a, uint32(cE)+520)) = 4607182418800017408
	gI = *(*int32)(unsafe.Add(a, _consts[67]))
	if gI != 0 {
		fI = float64(57576)
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	gJ = Fn1342(m)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	fI = base.F64_convert_i32_u(gJ)
bh:
	dO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fI
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dP
	dQ = 4680990985105178624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dO
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dP
	Fn1170(m, b+4672, b+2656, b+2640, 597382131)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, _consts[67]))
	if gM != 0 {
		fJ = float64(57576)
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	gN = Fn1342(m)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	fJ = base.F64_convert_i32_u(gN)
bi:
	dR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fJ
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dS
	dT = 4680990985105178624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = dT
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dR
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = br
	Fn1173(m, b+4344, b+2624, b+2608, b+2592, 597382131)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = 0
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	cG = cF + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gQ
	gR = *(*int32)(unsafe.Add(a, _consts[75]))
	if cF < gR {
		cK = cG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	gS = 0
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	bz = *(*int32)(unsafe.Add(a, _consts[75]))
	if cH <= bz {
		cI = bz
		goto bj
	}
	bA = bz
bk:
	if bA != 0 {
		goto bl
	}
	a5 = 8
bm:
	if a5 < cH {
		bA = a5
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = a5
	cI = a5
bj:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[76]))
	cJ = Fn931(m, gU, cI*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = cJ
	if cJ != 0 {
		goto bn
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if dN == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kx
	gF = Fn2518(m, b+2688)
	a = m.M
	if gF == 0 {
		goto i
	}
	goto Z
be:
	if by&255 == 0 {
		fH = fF
		cD = bx
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kz
	gG = Fn2518(m, b+2672)
	a = m.M
	if gG != 0 {
		goto i
	}
	goto bf
ad:
	gW = *(*int32)(unsafe.Add(a, _consts[76]))
	cL = gW + cK*164 + -164
	cM = b + 2708
	if cM == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	d = ax
	e = E
	c = Q
	f = x
	cN = 0
	goto X
bn:
	gV = *(*int32)(unsafe.Add(a, _consts[74]))
	cK = gV
	goto ad
bl:
	a5 = bA << 1
	goto bm
bo:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(dE)
	dF = c + dE
	jX = 2
	*(*uint8)(unsafe.Add(a, uint32(dF)+528)) = uint8(jX)
	*(*int64)(unsafe.Add(a, uint32(dF)+520)) = 0
	jY = *(*int32)(unsafe.Add(a, _consts[67]))
	if jY != 0 {
		ge = float64(57576)
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	jZ = Fn1342(m)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ge = base.F64_convert_i32_u(jZ)
bp:
	fw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ge
	fx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fx
	fy = 4680990985105178624
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fw
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fx
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rk
	Fn1173(m, b+2760, b+144, b+128, b+112, 597382131)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if j2 != 1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b))) = rm
	Fn2530(m, b)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto ab
b:
	jV = 0
	jW = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = jW + -1
	ab = G
	ac = g
	ad = H
	ae = I
	af = J
	ag = K
	ah = L
	ai = N
	aj = O
	goto s
j:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	aA = base.I32_wrap_i64(ez)
	bO = aA & -129
	rP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	da = base.I32_trunc_sat_f64_u(rP)
	V = c + da
	cj = base.F64_convert_i32_u(da)
	Y = s
br:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lY
	ia = base.B2i32(aA != 72)
	if aA != 72 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	ib = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(ib)
bt:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if l7 != 1 {
		goto ae
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if l8 != 1 {
		goto ae
	}
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	rR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_lt(rQ, rR) != 0 {
		goto af
	}
	n = Y
t:
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mK
	iq = base.B2i32(bs&4294967295 != 72)
	if bs&4294967295 != 72 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	ir = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(ir)
bv:
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if eH != 1 {
		goto bw
	}
	if eG != 1 {
		goto d
	}
	if base.F64_ne(fZ, f0) != 0 {
		goto d
	}
e:
	if bs&4294967295 != 72 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	ix = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(ix)
	bQ = b + 4584
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	rT = *(*float64)(unsafe.Add(a, uint32(bQ)))
	W = base.F64_add(rT, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = W
	if ez&4294967295 != 72 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	iA = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(iA)
	bR = b + 4568
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	rU = *(*float64)(unsafe.Add(a, uint32(bR)))
	ck = base.F64_add(rU, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
	if base.F64_ge(W, float64(1)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	if base.F64_ge(ck, float64(0)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	R = o
	aC = p
	aT = ck
bz:
	if ay != 72 {
		goto bA
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto bB
	}
	aX = aC
	aD = base.I32_trunc_sat_f64_u(W)
bC:
	if 2147483646 < uint32(aD) {
		goto ai
	}
	if base.F64_ne(W, base.F64_convert_i32_u(aD)) != 0 {
		goto ai
	}
	iD = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(iD) <= uint32(aD) {
		goto u
	}
	iE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(iE) <= uint32(aD) {
		goto u
	}
	iF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(c+iF+aD<<3)))
	if aM == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(aM) {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aM
v:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eN
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nv
	if base.I32_wrap_i64(eN) != 0 {
		goto bE
	}
	eO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eO
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eO
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = nw
	Fn1614(m, b+3656, b+1424, aD)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ny
bE:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nA
	F = aX
w:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nC
	if aA != 72 {
		goto bF
	}
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	as = R
	aE = base.I32_trunc_sat_f64_u(aT)
bG:
	if 2147483646 < uint32(aE) {
		goto ak
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(aE)) != 0 {
		goto ak
	}
	iK = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(iK) <= uint32(aE) {
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(iL) <= uint32(aE) {
		goto k
	}
	iM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(c+iM+aE<<3)))
	if aN == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(aN) {
		goto bH
	}
	Z = as
	au = 1
	av = base.F64_reinterpret_i64(aN)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = av
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if eQ != 1 {
		goto bI
	}
	if au != 1 {
		goto g
	}
	if base.F64_ne(f4, av) != 0 {
		goto g
	}
	q = Z
	r = F
	ak = W
c:
	B = k
	S = l
	a4 = ak
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4607182418800017408
	eR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = eR
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if nZ != eR {
		goto bK
	}
	r0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ge(r0, float64(1)) != 0 {
		goto al
	}
	G = h
	H = i
	I = B
	J = S
	K = q
	L = r
	N = n
	O = j
	goto b
a2:
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = h9 + -1
	ex = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ex
	ey = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 1
	ab = h
	ac = g
	ad = i
	ae = k
	af = l
	ag = o
	ah = p
	ai = s
	aj = v
	goto s
a3:
	g4 = Fn2534(m, cR, 7)
	a = m.M
	bi = g4
	goto a4
a5:
	cU = cS
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(bk)+6)) = uint16(cV)
	goto bc
bd:
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = dZ
	d0 = 4680999781198200832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dZ
	Fn1562(m, b+4296, b+2528, 91200, b+2512, 1147040, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kL
	Fn2643(m, b+4264, b+2496, 91144, 1059560)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d2
	d3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = d3
	d4 = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d3
	Fn1172(m, b+4600, b+2480, b+2464)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b9
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kM
	if 1 < uint64(b9+-1) {
		goto bL
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	fM = float64(0)
	if base.F64_gt(fL, fM)|base.F64_lt(fL, fM) == 1 {
		goto am
	}
x:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ca
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = kR
	if 1 < uint64(ca+-1) {
		goto bM
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto an
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = k5
	Fn2643(m, b+4152, b+2304, 91144, 1059776)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ed
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k7
	Fn1724(m, b+4552, b+2288, b+2272)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ee
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ee
	Fn1714(m, b+4536, b+2256, b+2240)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = eg
	eh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eg
	Fn1714(m, b+4520, b+2224, b+2208)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if 1 < uint64(ei+-1) {
		goto bN
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto ao
	}
	G = h
	H = i
	I = k
	J = l
	K = o
	L = p
	N = s
	O = v
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kQ
	Fn2643(m, b+4232, b+2432, 6264, 1147112)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d5
	goto x
bL:
	if b9 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = kO
	ho = Fn2518(m, b+2448)
	a = m.M
	if ho == 0 {
		goto x
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kV
	Fn2643(m, b+4584, b+2400, 91144, 1059632)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	hs = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[52]))))
	bH = cZ * 12
	bl = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53])))
	ht = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[54])))
	if uint32(ht) <= uint32(bl) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53]))) = bl + c0
	hu = *(*int32)(unsafe.Add(a, _consts[55]))
	hv = 7
	*(*uint8)(unsafe.Add(a, uint32(hu+int32(uint32(bl)>>4)))) = uint8(hv)
	bm = bl
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(bm)
	hx = 0
	hy = *(*int32)(unsafe.Add(a, _consts[56]))
	bn = hy + bm
	*(*uint16)(unsafe.Add(a, uint32(bn)+2)) = uint16(hs)
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(hx)
	*(*int64)(unsafe.Add(a, uint32(bn)+4)) = 65536
	c1 = bm + 16
	c2 = 2147483647
	if uint32(c1) < uint32(c2) {
		goto bQ
	}
	c3 = c2
bR:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = c3
	rM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bo = c + base.I32_trunc_sat_f64_u(rM)
	hz = 195
	*(*uint8)(unsafe.Add(a, uint32(bo)+16)) = uint8(hz)
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = 4680999781198200832
	hA = 1
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(hA)
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if c4 != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	hB = 0
	hC = m.G0
	aq = hC - 32
	m.G0 = aq
	hD = *(*int32)(unsafe.Add(a, _consts[56]))
	a7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[100])))
	bI = Fn2603(m, a7, a7)
	a = m.M
	c5 = a7 << 3
	if c5 == hB {
		goto bT
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[56]))
	hE = *(*int32)(unsafe.Add(a, uint32(bJ+bI)+4))
	base.MemoryCopy(m, bJ+hE, bJ+91232, c5)
bT:
	if a7 < 1 {
		goto bU
	}
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[56]))
	bK = 91232
	bL = hF
	bM = hG
bV:
	d7 = *(*int64)(unsafe.Add(a, uint32(bM+bK)))
	if d7&-8796093022208 != -1618481116086272 {
		c6 = bM
		goto bW
	}
	hH = Fn2612(m, base.I32_wrap_i64(d7))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aq)+16)) = base.F64_convert_i32_u(hH)
	d8 = 72
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = d8
	kW = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(aq))) = kW
	Fn2609(m, bI, bL, aq)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, _consts[56]))
	c6 = hI
bW:
	c7 = bL + 1
	if a7 != c7 {
		bK = bK + 8
		bL = c7
		bM = c6
		goto bV
	}
bU:
	m.G0 = aq + 32
	d9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d9
	Fn1487(m, b+4200, b+2384, 1059704, b+2368)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
bX:
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ea
	eb = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ea
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = k3
	Fn1171(m, b+4168, b+2352, b+2336, b+2320)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto y
bM:
	if ca == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = kT
	hq = Fn2518(m, b+2416)
	a = m.M
	if hq == 0 {
		goto y
	}
	goto an
bO:
	hw = Fn2534(m, c0, 7)
	a = m.M
	bm = hw
	goto bP
bQ:
	c3 = c1
	goto bR
bS:
	*(*uint16)(unsafe.Add(a, uint32(bo)+6)) = uint16(c4)
	goto bX
ao:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(ej+-1) {
		goto bY
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto ap
	}
	G = h
	H = i
	I = k
	J = l
	K = o
	L = p
	N = s
	O = v
	goto b
bN:
	if ei == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ld
	hP = Fn2518(m, b+2192)
	a = m.M
	if hP == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	goto ao
ap:
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ek
	el = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = el
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ek
	Fn1736(m, b+4504, b+2160, b+2144)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = em
	en = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = em
	Fn1736(m, b+4488, b+2128, b+2112)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cb
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cb
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	rN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	c8 = base.I32_trunc_sat_f64_u(rN)
	am = c + c8
	fT = base.F64_convert_i32_u(c8)
	ay = base.I32_wrap_i64(bs)
	hT = base.B2i32(ay != 72)
	hU = base.B2i32(ay&-129 != 67)
	X = v
	ep = cb
	U = float64(0)
bZ:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ll
	if ay != 72 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	hV = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(hV)
b1:
	if ep != 1 {
		goto aq
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if lq != 1 {
		goto aq
	}
	rO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_lt(U, rO) == 0 {
		j = X
		goto j
	}
b2:
	if ay != 72 {
		goto b3
	}
	if base.F64_gt(U, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	aV = X
	az = base.I32_trunc_sat_f64_u(U)
b4:
	if 2147483646 < uint32(az) {
		goto as
	}
	if base.F64_ne(U, base.F64_convert_i32_u(az)) != 0 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(hZ) <= uint32(az) {
		goto z
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(h0) <= uint32(az) {
		goto z
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c+h1+az<<3)))
	if aK == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(aK) {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = aK
A:
	er = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = er
	lN = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lN
	if base.I32_wrap_i64(er) != 0 {
		goto b6
	}
	es = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = es
	*(*float64)(unsafe.Add(a, uint32(b)+4024)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = es
	lO = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = lO
	Fn1614(m, b+4040, b+1952, az)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lQ
b6:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lS
	ar = aV
B:
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = et
	eu = 4680999781198200832
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = et
	Fn1737(m, b+3960, b+1936, b+1920)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	if 1 < uint64(ev+-1) {
		goto b7
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+3960))
	fV = float64(0)
	if base.F64_gt(fU, fV)|base.F64_lt(fU, fV) == 1 {
		j = ar
		goto j
	}
at:
	ew = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ew
	fW = base.F64_add(U, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fW
	X = ar
	ep = ew
	U = fW
	goto bZ
bY:
	if ej == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lf
	hQ = Fn2518(m, b+2176)
	a = m.M
	if hQ == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	goto ap
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ln
	Fn1721(m, b+4072, b+2096)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lp
	goto b1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lu
	hX = Fn2637(m, b+2080, b+2064)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if hX != -1 {
		j = X
		goto j
	}
	goto b2
z:
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eq
	goto A
b3:
	if ay&-129 != 67 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lE
	Fn1117(m, b+3992, b+2016, b+2000)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lG
	ar = X
	goto B
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(U, float64(0)) != 0 {
		goto b9
	}
	bN = 0
ca:
	aV = bN
	az = bN
	goto b4
b9:
	bN = -1
	goto ca
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ly
	Fn1714(m, b+4008, b+1984, b+1968)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lA
	ar = aV
	goto B
b5:
	if aK&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		c9 = b + 4056
		*(*int64)(unsafe.Add(a, uint32(c9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4056)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto A
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lK
	Fn1714(m, b+3976, b+2048, b+2032)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lM
	ar = X
	goto B
b7:
	if ev == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lW
	h7 = Fn2518(m, b+1904)
	a = m.M
	if h7 != 0 {
		j = ar
		goto j
	}
	goto at
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = l4
	Fn1721(m, b+3928, b+1888)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l6
	goto bt
af:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if aA != 72 {
		goto cb
	}
	if cc != 1 {
		goto C
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_gt(ba, float64(-1)) == 0 {
		goto au
	}
	if base.F64_lt(ba, float64(4.294967296e+09)) == 0 {
		goto au
	}
	aW = Y
	aB = base.I32_trunc_sat_f64_u(ba)
cc:
	if 2147483646 < uint32(aB) {
		goto av
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(aB)) != 0 {
		goto av
	}
	ig = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(ig) <= uint32(aB) {
		goto D
	}
	ih = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(ih) <= uint32(aB) {
		goto D
	}
	ii = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(c+ii+aB<<3)))
	if aL == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(aL) {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aL
E:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eB
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mv
	if base.I32_wrap_i64(eB) != 0 {
		goto ce
	}
	eC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = eC
	*(*float64)(unsafe.Add(a, uint32(b)+3880)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eC
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mw
	Fn1614(m, b+3896, b+1744, aB)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = my
ce:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mA
	an = aW
	bp = 1
F:
	eD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = eD
	eE = 4680999781198200832
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eD
	Fn1737(m, b+3816, b+1728, b+1712)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	if 1 < uint64(eF+-1) {
		goto cf
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+3816))
	fY = float64(0)
	if base.F64_gt(fX, fY)|base.F64_lt(fX, fY) == 1 {
		n = an
		goto t
	}
aw:
	if bp != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mG
	Fn1032(m, b+3784, b+160)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mI
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	rS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_add(rS, float64(1))
	Y = an
	goto br
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mc
	id = Fn2637(m, b+1872, b+1856)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if id != -1 {
		n = Y
		goto t
	}
	goto af
D:
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eA
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ms
	Fn1714(m, b+3832, b+1808, b+1792)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mu
	an = Y
	bp = base.B2i32(base.I32_wrap_i64(cc) == 1)
	goto F
cb:
	if bO != 67 {
		goto C
	}
	if cc != 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mm
	Fn1117(m, b+3848, b+1840, b+1824)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mo
	an = Y
	bp = 1
	goto F
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(ba, float64(0)) != 0 {
		goto ch
	}
	bP = 0
ci:
	aW = bP
	aB = bP
	goto cc
ch:
	bP = -1
	goto ci
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mg
	Fn1714(m, b+3864, b+1776, b+1760)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mi
	an = aW
	bp = 1
	goto F
cd:
	if aL&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		db = b + 3912
		*(*int64)(unsafe.Add(a, uint32(db)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(db))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3912)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto E
cf:
	if eF == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mE
	io = Fn2518(m, b+1696)
	a = m.M
	if io != 0 {
		n = an
		goto t
	}
	goto aw
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mM
	Fn1721(m, b+3768, b+1680)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mO
	goto bv
d:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mU
	if aA != 72 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	iu = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(iu)
ck:
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if eJ != 1 {
		goto cl
	}
	if eI != 1 {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.F64_eq(f1, f2) != 0 {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
bw:
	dc = base.I32_wrap_i64(eG)
	dd = base.I32_wrap_i64(eH)
	if dd&-129 != 67 {
		goto cm
	}
	if dc&-129 == 67 {
		goto cn
	}
cm:
	if dd != dc {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fZ) != base.I32_trunc_sat_f64_u(f0) {
		goto d
	}
	goto e
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mS
	it = Fn2625(m, b+1664, b+1648)
	a = m.M
	if it != 0 {
		goto e
	}
	goto d
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mW
	Fn1721(m, b+3752, b+1632)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mY
	goto ck
cl:
	de = base.I32_wrap_i64(eI)
	df = base.I32_wrap_i64(eJ)
	if df&-129 != 67 {
		goto co
	}
	if de&-129 == 67 {
		goto cp
	}
co:
	if df != de {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.I32_trunc_sat_f64_u(f1) == base.I32_trunc_sat_f64_u(f2) {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = m2
	iw = Fn2625(m, b+1616, b+1600)
	a = m.M
	if iw == 0 {
		q = o
		r = p
		ak = U
		goto c
	}
	goto e
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = m4
	Fn1721(m, b+3736, b+1584)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eK
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = m5
	if eK == 1 {
		bQ = b + 4584
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = m7
	Fn1032(m, b+3720, b+1568)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	bQ = b + 3720
	goto ag
by:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = m9
	Fn1721(m, b+3704, b+1552)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eL
	na = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = na
	if eL == 1 {
		bR = b + 4568
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nc
	Fn1032(m, b+3688, b+1536)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	bR = b + 3688
	goto ah
cq:
	q = Z
	r = F
	ak = W
	goto c
u:
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = eM
	goto v
bA:
	if ay&-129 != 67 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nm
	Fn1117(m, b+3608, b+1488, b+1472)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = no
	F = aC
	goto w
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(W, float64(0)) != 0 {
		goto cs
	}
	bS = 0
ct:
	aX = bS
	aD = bS
	goto bC
cs:
	bS = -1
	goto ct
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ng
	Fn1714(m, b+3624, b+1456, b+1440)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ni
	F = aX
	goto w
bD:
	if aM&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		dg = b + 3672
		*(*int64)(unsafe.Add(a, uint32(dg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3672)) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto v
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ns
	Fn1714(m, b+3592, b+1520, b+1504)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nu
	F = aC
	goto w
bF:
	if bO != 67 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nO
	Fn1117(m, b+3512, b+1376, b+1360)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	rY = *(*float64)(unsafe.Add(a, uint32(b)+3512))
	Z = R
	au = nP
	av = rY
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(aT, float64(0)) != 0 {
		goto cv
	}
	bT = 0
cw:
	as = bT
	aE = bT
	goto bG
cv:
	bT = -1
	goto cw
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nJ
	Fn1714(m, b+3528, b+1344, b+1328)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	rX = *(*float64)(unsafe.Add(a, uint32(b)+3528))
	Z = as
	au = nK
	av = rX
	goto f
k:
	eP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = eP
	*(*float64)(unsafe.Add(a, uint32(b)+3544)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eP
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nE
	Fn1614(m, b+3560, b+1312, aE)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	rW = *(*float64)(unsafe.Add(a, uint32(b)+3560))
	Z = as
	au = nF
	av = rW
	goto f
bH:
	if aN&4398046511104 == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	dh = b + 3576
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(dh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	rV = *(*float64)(unsafe.Add(a, uint32(b)+3576))
	cd = nD
	f3 = rV
cy:
	if base.I32_wrap_i64(cd) != 0 {
		Z = as
		au = cd
		av = f3
		goto f
	}
	goto k
cx:
	cd = int64(uint64(aN)>>43) & 255
	f3 = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto cy
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = nT
	Fn1714(m, b+3496, b+1408, b+1392)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	rZ = *(*float64)(unsafe.Add(a, uint32(b)+3496))
	Z = R
	au = nU
	av = rZ
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	cl = base.F64_add(aT, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cl
	if base.F64_ge(cl, float64(0)) != 0 {
		R = Z
		aC = F
		aT = cl
		goto bz
	}
	goto cq
bI:
	di = base.I32_wrap_i64(au)
	dj = base.I32_wrap_i64(eQ)
	if dj&-129 != 67 {
		goto cz
	}
	if di&-129 == 67 {
		goto cA
	}
cz:
	if dj != di {
		goto g
	}
	if base.I32_trunc_sat_f64_u(f4) != base.I32_trunc_sat_f64_u(av) {
		goto g
	}
	q = Z
	r = F
	ak = W
	goto c
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nY
	iR = Fn2625(m, b+1296, b+1280)
	a = m.M
	if iR != 0 {
		q = Z
		r = F
		ak = W
		goto c
	}
	goto g
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 0
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = eS
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if n4 != eS {
		goto cB
	}
	r1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_ge(r1, float64(0)) != 0 {
		goto ax
	}
	G = h
	H = i
	I = B
	J = S
	K = q
	L = r
	N = n
	O = j
	goto b
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n3
	iS = Fn2637(m, b+1264, b+1248)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if 0 < iS {
		G = h
		H = i
		I = B
		J = S
		K = q
		L = r
		N = n
		O = j
		goto b
	}
	goto al
ax:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if dk != 72 {
		goto cC
	}
	if base.F64_gt(a4, float64(-1)) == 0 {
		goto ay
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) == 0 {
		goto ay
	}
	aF = base.I32_trunc_sat_f64_u(a4)
	aY = S
cD:
	if 2147483646 < uint32(aF) {
		goto az
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(aF)) != 0 {
		goto az
	}
	r2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	dl = base.I32_trunc_sat_f64_u(r2)
	bV = c + dl
	iW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(iW) <= uint32(aF) {
		goto G
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if uint32(iX) <= uint32(aF) {
		goto G
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(c+iY+aF<<3)))
	if aO == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(aO) {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aO
H:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eU
	or = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = or
	if base.I32_wrap_i64(eU) != 0 {
		goto cF
	}
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3448)) = base.F64_convert_i32_u(dl)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eV
	os = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = os
	Fn1614(m, b+3464, b+1104, aF)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ou
cF:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ow
	t = aY
I:
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oy
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if aA != 72 {
		goto cG
	}
	if ce != 1 {
		goto J
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_gt(bb, float64(-1)) == 0 {
		goto aA
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) == 0 {
		goto aA
	}
	aG = base.I32_trunc_sat_f64_u(bb)
	aZ = B
cH:
	if 2147483646 < uint32(aG) {
		goto aB
	}
	if base.F64_ne(bb, base.F64_convert_i32_u(aG)) != 0 {
		goto aB
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(i3) <= uint32(aG) {
		goto K
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(i4) <= uint32(aG) {
		goto K
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(c+i5+aG<<3)))
	if aP == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(aP) {
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aP
L:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eX
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oR
	if base.I32_wrap_i64(eX) != 0 {
		goto cJ
	}
	eY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eY
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eY
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oS
	Fn1614(m, b+3368, b+992, aG)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oU
cJ:
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oW
	a8 = 1
	u = aZ
M:
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if e0 != 1 {
		goto cK
	}
	if eZ != 1 {
		goto l
	}
	if base.F64_eq(f5, f6) != 0 {
		goto N
	}
l:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if e1 != 1 {
		goto aC
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ne(r3, float64(1)) != 0 {
		goto aC
	}
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cf
	e2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e2
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o2
	a9 = b + 912
	a0 = b + 896
	jb = m.G0
	at = jb - 32
	m.G0 = at
	e3 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if e3 != cf {
		goto cL
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	r4 = *(*float64)(unsafe.Add(a, uint32(a9)))
	r5 = *(*float64)(unsafe.Add(a, uint32(a0)))
	bq = base.B2i32(o3 == 1) & base.F64_eq(r4, r5)
O:
	m.G0 = at + 32
	if bq != 0 {
		G = h
		H = i
		I = u
		J = t
		K = q
		L = r
		N = n
		O = j
		goto b
	}
aC:
	bX = a8
	C = h
	aa = i
	bY = base.B2i32(base.I32_wrap_i64(e1) == 1)
aD:
	if bY&1 != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o9
	Fn1032(m, b+3272, b+880)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = pb
cM:
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	r8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	al = base.F64_add(r8, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	if bX&1 != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = pf
	Fn1032(m, b+3256, b+864)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ph
cN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	r9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	aU = base.F64_add(r9, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aU
	if base.F64_lt(aU, float64(0)) != 0 {
		z = C
		A = aa
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if ds != 72 {
		goto cO
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aE
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aE
	}
	a1 = aa
	aH = base.I32_trunc_sat_f64_u(al)
cP:
	if 2147483646 < uint32(aH) {
		goto aF
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aH)) != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	dt = base.I32_trunc_sat_f64_u(sa)
	du = *(*int32)(unsafe.Add(a, _consts[56]))
	b0 = du + dt
	jf = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(jf) <= uint32(aH) {
		goto cQ
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(aH) < uint32(jg) {
		goto cR
	}
cQ:
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e4
m:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if ji != 0 {
		goto cS
	}
	e6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3224)) = base.F64_convert_i32_u(dt)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e6
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = pi
	Fn1614(m, b+3240, b+752, aH)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pk
cS:
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pm
	y = a1
P:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pE
	dv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if dv != 72 {
		goto cT
	}
	if base.F64_gt(aU, float64(-1)) == 0 {
		goto aG
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) == 0 {
		goto aG
	}
	a2 = C
	aI = base.I32_trunc_sat_f64_u(aU)
cU:
	if 2147483646 < uint32(aI) {
		goto aH
	}
	if base.F64_ne(aU, base.F64_convert_i32_u(aI)) != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	dw = base.I32_trunc_sat_f64_u(sb)
	dx = *(*int32)(unsafe.Add(a, _consts[56]))
	b2 = dx + dw
	jn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(jn) <= uint32(aI) {
		goto cV
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if uint32(aI) < uint32(jo) {
		goto cW
	}
cV:
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e7
n:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if jq != 0 {
		goto cX
	}
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = base.F64_convert_i32_u(dw)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e9
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pF
	Fn1614(m, b+3176, b+640, aI)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pH
cX:
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pJ
	D = a2
Q:
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if fb != 1 {
		goto cY
	}
	if fa != 1 {
		z = D
		A = y
		goto h
	}
	if base.F64_eq(f7, f8) != 0 {
		goto R
	}
	z = D
	A = y
h:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if dA != 72 {
		goto cZ
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aI
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aI
	}
	a3 = g
	aJ = base.I32_trunc_sat_f64_u(al)
c0:
	if 2147483646 < uint32(aJ) {
		goto aJ
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aJ)) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ao = b + 3112
	sc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	dB = base.I32_trunc_sat_f64_u(sc)
	dC = *(*int32)(unsafe.Add(a, _consts[56]))
	b4 = dC + dB
	jw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(jw) <= uint32(aJ) {
		goto c1
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if uint32(aJ) < uint32(jx) {
		goto c2
	}
c1:
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(ao))) = fc
o:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fe
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = p4
	if base.I32_wrap_i64(fe) != 0 {
		goto c3
	}
	ff = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = base.F64_convert_i32_u(dB)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ff
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p5
	Fn1614(m, b+3096, b+432, aJ)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = p7
c3:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = p9
	T = a3
S:
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bt
	fg = 4681006378267967488
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bt
	fh = 4681007477779595264
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	Fn1725(m, b+3016, b+416, b+400, b+384)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fi
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qu
	b5 = base.I32_wrap_i64(fi)
	if b5 < 6 {
		goto T
	}
	sd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.B2i32(b5 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(sd) == 0) != 0 {
		goto T
	}
	if b5|128 == 195 {
		goto T
	}
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fj
	fk = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fj
	Fn1158(m, b+2968, b+368, b+352)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qy
c4:
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fl
	fm = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fm
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qC
	Fn1199(m, b+4408, b+336, b+320)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qE
	Fn2643(m, b+2920, b+304, 91200, 1147184)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bu
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bu
	if 1 < uint64(bu+-1) {
		goto c5
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	ga = float64(0)
	if base.F64_gt(f9, ga)|base.F64_lt(f9, ga) == 1 {
		goto aK
	}
U:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cg
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qL
	if 1 < uint64(cg+-1) {
		goto c6
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	gc = float64(0)
	if base.F64_gt(gb, gc)|base.F64_lt(gb, gc) == 1 {
		goto aL
	}
V:
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = jN + -1
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	ab = z
	ac = T
	ad = A
	ae = u
	af = t
	ag = q
	ah = r
	ai = n
	aj = j
	goto s
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = n8
	iU = Fn2637(m, b+1232, b+1216)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if 0 < iU {
		G = h
		H = i
		I = B
		J = S
		K = q
		L = r
		N = n
		O = j
		goto b
	}
	goto ax
G:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eT
	goto H
cC:
	if dk&-129 != 67 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = oi
	Fn1117(m, b+3416, b+1168, b+1152)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ok
	t = S
	goto I
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(a4, float64(0)) != 0 {
		goto c8
	}
	bU = 0
c9:
	aF = bU
	aY = bU
	goto cD
c8:
	bU = -1
	goto c9
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = oc
	Fn1714(m, b+3432, b+1136, b+1120)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oe
	t = aY
	goto I
cE:
	if aO&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		dm = b + 3480
		*(*int64)(unsafe.Add(a, uint32(dm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3480)) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto H
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = oo
	Fn1714(m, b+3400, b+1200, b+1184)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oq
	t = S
	goto I
K:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eW
	goto L
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = oO
	Fn1714(m, b+3304, b+1056, b+1040)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oQ
	a8 = base.B2i32(base.I32_wrap_i64(ce) == 1)
	u = B
	goto M
cG:
	if bO != 67 {
		goto J
	}
	if ce != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = oI
	Fn1117(m, b+3320, b+1088, b+1072)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oK
	a8 = 1
	u = B
	goto M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(bb, float64(0)) != 0 {
		goto da
	}
	bW = 0
db:
	aG = bW
	aZ = bW
	goto cH
da:
	bW = -1
	goto db
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = oC
	Fn1714(m, b+3336, b+1024, b+1008)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oE
	a8 = 1
	u = aZ
	goto M
cI:
	if aP&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		dn = b + 3384
		*(*int64)(unsafe.Add(a, uint32(dn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3384)) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto L
N:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if jS == 1 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q7
	Fn1032(m, b+2824, b+944)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = q9
dc:
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	sg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	gd = base.F64_add(sg, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gd
	if a8 != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = rd
	Fn1032(m, b+2808, b+928)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rf
dd:
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	sh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_add(sh, float64(-1))
	B = u
	S = t
	a4 = gd
	goto bJ
cK:
	do = base.I32_wrap_i64(eZ)
	dp = base.I32_wrap_i64(e0)
	if dp&-129 != 67 {
		goto de
	}
	if do&-129 == 67 {
		goto df
	}
de:
	if dp != do {
		goto l
	}
	if base.I32_trunc_sat_f64_u(f5) != base.I32_trunc_sat_f64_u(f6) {
		goto l
	}
	goto N
df:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o0
	ja = Fn2625(m, b+976, b+960)
	a = m.M
	if ja != 0 {
		goto N
	}
	goto l
cL:
	dq = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dr = base.I32_wrap_i64(e3)
	if dr&-129 != 67 {
		goto dg
	}
	if dq&-129 == 67 {
		o4 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = o4
		o5 = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = o5
		o6 = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(at))) = o6
		o7 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = o7
		jc = Fn2625(m, at+16, at)
		a = m.M
		bq = jc
		goto O
	}
dg:
	if dr != dq {
		bq = 0
		goto O
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(a9)))
	r7 = *(*float64)(unsafe.Add(a, uint32(a0)))
	bq = base.B2i32(base.I32_trunc_sat_f64_u(r6) == base.I32_trunc_sat_f64_u(r7))
	goto O
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 4607182418800017408
	fu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = fu
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if qW != fu {
		goto dh
	}
	se = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ge(se, float64(1)) != 0 {
		goto aM
	}
	G = D
	H = y
	I = u
	J = t
	K = q
	L = r
	N = n
	O = j
	goto b
cO:
	if ds&-129 != 67 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = pu
	Fn1117(m, b+3208, b+816, b+800)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pw
	y = aa
	goto P
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto dj
	}
	bZ = 0
dk:
	a1 = bZ
	aH = bZ
	goto cP
dj:
	bZ = -1
	goto dk
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pq
	Fn1714(m, b+4472, b+784, b+768)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	y = a1
	goto P
cR:
	jh = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(du+jh+aH<<3)))
	if aQ == 0 {
		e5 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = e5
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e5
		goto m
	}
	if !(18444492273895866367 < uint64(aQ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aQ
		goto m
	}
	if aQ&4398046511104 != 0 {
		Fn2513(m, b+4456, aQ)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto m
di:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pA
	Fn1714(m, b+3192, b+848, b+832)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pC
	y = aa
	goto P
cT:
	if dv&-129 != 67 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pR
	Fn1117(m, b+3144, b+704, b+688)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pT
	D = C
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(aU, float64(0)) != 0 {
		goto dm
	}
	b1 = 0
dn:
	a2 = b1
	aI = b1
	goto cU
dm:
	b1 = -1
	goto dn
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pN
	Fn1714(m, b+4440, b+672, b+656)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	D = a2
	goto Q
cW:
	jp = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(dx+jp+aI<<3)))
	if aR == 0 {
		e8 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e8
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e8
		goto n
	}
	if !(18444492273895866367 < uint64(aR)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aR
		goto n
	}
	if aR&4398046511104 != 0 {
		Fn2513(m, b+4424, aR)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto n
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pX
	Fn1714(m, b+3128, b+736, b+720)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pZ
	D = C
	goto Q
cY:
	dy = base.I32_wrap_i64(fa)
	dz = base.I32_wrap_i64(fb)
	if dz&-129 != 67 {
		goto do
	}
	if dy&-129 == 67 {
		goto dp
	}
do:
	if dz != dy {
		z = D
		A = y
		goto h
	}
	if base.I32_trunc_sat_f64_u(f7) != base.I32_trunc_sat_f64_u(f8) {
		z = D
		A = y
		goto h
	}
	goto R
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p3
	jv = Fn2625(m, b+624, b+608)
	a = m.M
	if jv != 0 {
		goto R
	}
	z = D
	A = y
	goto h
cZ:
	if dA&-129 != 67 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qj
	Fn1117(m, b+3048, b+496, b+480)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ql
	T = g
	goto S
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto dr
	}
	b3 = 0
ds:
	a3 = b3
	aJ = b3
	goto c0
dr:
	b3 = -1
	goto ds
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qd
	Fn1714(m, b+3064, b+464, b+448)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = qf
	T = a3
	goto S
c2:
	jy = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(dC+jy+aJ<<3)))
	if aS == 0 {
		fd = 0
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = fd
		*(*int64)(unsafe.Add(a, uint32(ao))) = fd
		goto o
	}
	if !(18444492273895866367 < uint64(aS)) {
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(ao))) = aS
		goto o
	}
	if aS&4398046511104 != 0 {
		Fn2513(m, ao, aS)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto o
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qp
	Fn1714(m, b+3032, b+528, b+512)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = qr
	T = g
	goto S
T:
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qA
	goto c4
aK:
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fo
	fp = 4681008027535409152
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fo
	Fn1737(m, b+2904, b+272, b+256)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qK
	goto U
c5:
	if bu == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qG
	jH = Fn2518(m, b+288)
	a = m.M
	if jH == 0 {
		goto U
	}
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qP
	Fn2643(m, b+2872, b+224, 91200, 1147256)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fr
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fs
	ft = 4681008027535409152
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fq
	Fn1725(m, b+2856, b+208, b+192, b+176)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = qT
	goto V
c6:
	if cg == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qN
	jJ = Fn2518(m, b+240)
	a = m.M
	if jJ == 0 {
		goto V
	}
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 0
	fv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = fv
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if q1 != fv {
		goto dt
	}
	dD = 1
	sf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_ge(sf, float64(0)) != 0 {
		bX = dD
		C = D
		aa = y
		bY = dD
		goto aD
	}
	G = D
	H = y
	I = u
	J = t
	K = q
	L = r
	N = n
	O = j
	goto b
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q0
	jO = Fn2637(m, b+592, b+576)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if 0 < jO {
		G = D
		H = y
		I = u
		J = t
		K = q
		L = r
		N = n
		O = j
		goto b
	}
	goto aM
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q5
	jQ = Fn2637(m, b+560, b+544)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	b6 = 1
	if jQ < b6 {
		bX = b6
		C = D
		aa = y
		bY = b6
		goto aD
	}
	G = D
	H = y
	I = u
	J = t
	K = q
	L = r
	N = n
	O = j
	goto b
bq:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if j4 == 2 {
		rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rn
		ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ro
		goto aa
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(fz+-1) {
		goto du
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) == 1 {
		goto aN
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(d))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 0
dv:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ch
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rz
	if 1 < uint64(ch+-1) {
		goto dw
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) == 1 {
		goto aP
	}
	goto r
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rs
	Fn2643(m, b+2744, b+80, 91200, 1147328)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bv
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bv
	if 1 < uint64(bv+-1) {
		goto dx
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	gi = float64(0)
	if base.F64_gt(gh, gi)|base.F64_lt(gh, gi) != 1 {
		goto W
	}
aQ:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ry
	goto dv
du:
	if fz == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rq
	j5 = Fn2518(m, b+96)
	a = m.M
	if j5 == 0 {
		goto aO
	}
	goto aN
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rw
	Fn2643(m, b+2728, b+48, 320, 1147400)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fB
	goto aQ
dx:
	if bv == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ru
	j7 = Fn2518(m, b+64)
	a = m.M
	if j7 != 0 {
		goto aQ
	}
	goto W
aP:
	ka = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rD
	Fn230(m, b+2712, ka, b+16)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto aZ
dw:
	if ch == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rB
	j9 = Fn2518(m, b+32)
	a = m.M
	if j9 == 0 {
		goto r
	}
	goto aP
a0:
	dG = int32(rE)
	m.G0 = b
	dH = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = b + 2708
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dJ == 0 {
		goto aR
	}
	if dI == 0 {
		goto aR
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if kd == dI {
		goto dy
	}
	b8 = 0
dz:
	if b8 != 0 {
		ke = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		kf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		kj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		kk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		kl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		km = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		kn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		kq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		cm = b8
		h = kp
		g = kq
		i = ko
		k = kn
		l = km
		o = kl
		p = kk
		s = kj
		v = ki
		aw = kh
		bc = kg
		bd = kf
		be = ke
		cn = dH
		goto aS
	}
	Fn21(m, b7, dH)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	b8 = dJ
	goto dz
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var nx, b, ny, nz, Y, c, g, nA, nB, nC, d1, nD, nE, nF, nG, nH int32
	var nI, d2, nJ, nK, nL, nM, nN, nO, nP, d3, d4, nQ, nR, d5, nS, nT int32
	var nU, nV, nW, d6, nX, nY, nZ, n0, n1, n2, d7, n3, n4, n5, d8, n6 int32
	var n7, n8, d9, n9, oa, ob, oc, ea, bc, eb, bE, od, oe, of, og, oh int32
	var oi, bF, oj, ec, ok, ol, om, on, oo, op, ed, ee, cq, bG, cr, oq int32
	var cs, ef, or, os, aj, ak, ct, ot, ou, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, oE, cu, oF, oG, oH, oI, oJ, oK, r, eg, eh, oL, cv, oM int32
	var ei, ej, ek, aE, el, cw, oN, oO, oP, oQ, oR, oS, oT, al, j, oU int32
	var oV, oW, em, oX, oY, en, oZ, o0, o1, eo, o2, o3, o4, ep, o5, o6 int32
	var o7, eq, o8, o9, pa, er, pb, pc, pd, es, pe, et, eu, ev, cx, bH int32
	var pf, pg, ph, a7, bI, ew, pi, ex, pj, cy, ey, ez, pk, pl, eA, eB int32
	var pm, eC, pn, cz, eD, eE, po, eF, pp, pq, pr, ps, pt, pu, eG, pv int32
	var eH, pw, eI, px, py, pz, pA, pB, pC, pD, bJ, pE, pF, pG, pH, cA int32
	var eJ, aF, eK, cB, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT int32
	var pU, pV, pW, eL, bd, eM, bK, pX, pY, pZ, p0, p1, p2, bL, p3, eN int32
	var p4, p5, p6, p7, p8, p9, eO, eP, cC, bM, cD, qa, cE, eQ, qb, qc int32
	var am, an, cF, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, cG int32
	var qp, qq, qr, qs, qt, qu, s, eR, eS, qv, cH, qw, eT, eU, eV, aG int32
	var eW, cI, qx, qy, qz, qA, qB, qC, qD, qE, qF, eX, qG, qH, e, eY int32
	var cJ, qI, qJ, qK, eZ, qL, e0, qM, qN, qO, qP, e1, qQ, e2, qR, e3 int32
	var qS, qT, qU, e4, be, e5, bN, qV, qW, qX, qY, qZ, q0, bO, q1, e6 int32
	var q2, q3, q4, q5, q6, q7, e7, e8, cK, bP, cL, q8, cM, e9, q9, ra int32
	var ao, ap, cN, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, cO int32
	var rn, ro, rp, rq, rr, rs, t, fa, fb, rt, cP, ru, fc, fd, fe, aH int32
	var ff, cQ, rv, rw, rx, ry, rz, rA, rB, fg, rC, bf, Z, rD, rE, rF int32
	var fh, rG, rH, rI, fi, rJ, rK, rL, fj, rM, rN, rO, fk, rP, fl, fm int32
	var fn, cR, bQ, rQ, rR, rS, bg, bR, rT, fo, rU, cS, fp, fq, rV, rW int32
	var fr, rX, rY, rZ, r0, fs, r1, ft, r2, fu, r3, r4, r5, fv, bh, fw int32
	var bS, r6, r7, r8, r9, sa, sb, bT, sc, fx, sd, se, sf, sg, sh, si int32
	var fy, fz, cT, bU, cU, sj, cV, fA, sk, sl, aq, ar, cW, sm, sn, so int32
	var sp, sq, sr, ss, st, su, sv, sw, sx, cX, sy, sz, sA, sB, sC, sD int32
	var u, fB, fC, sE, cY, sF, fD, fE, fF, aI, fG, cZ, sG, sH, sI, sJ int32
	var sK, sL, sM, sN, sO, sP, sQ, fH, sR, fI, sS, fJ, sT, c0, sU, sV int32
	var sW, c1, sX, fK, sY, c2, sZ, s0, s1, s2, fL, bi, fM, bV, s3, s4 int32
	var s5, s6, s7, s8, bW, s9, fN, ta, tb, tc, td, te, tf, fO, fP, c3 int32
	var bX, c4, tg, c5, fQ, th, ti, as, at, c6, tj, tk, tl, tm, tn, to int32
	var tp, tq, tr, ts, tt, tu, c7, tv, tw, tx, ty, tz, tA, v, fR, fS int32
	var tB, c8, tC, fT, fU, fV, aJ, fW, fX, c9, tD, tE, tF, tG, tH, tI int32
	var tJ, tK, bj, aa, tL, tM, tN, fY, tO, tP, tQ, fZ, tR, tS, tT, f0 int32
	var tU, tV, tW, f1, tX, tY, f2, tZ, f3, t0, f4, t1, t2, t3, f5, t4 int32
	var f6, t5, t6, t7, t8, t9, f7, ua, f8, ub, f9, ga, gb, da, bY, uc int32
	var ud, ue, a8, bZ, gc, uf, gd, ug, db, ge, gf, uh, ui, gg, gh, uj int32
	var gi, uk, dc, gj, gk, ul, gl, um, un, uo, up, uq, ur, gm, bk, gn int32
	var b0, us, ut, uu, uv, uw, ux, b1, uy, gp, uz, uA, uB, uC, uD, uE int32
	var gq, gr, dd, b2, de, uF, df, gs, uG, uH, au, av, dg, uI, uJ, uK int32
	var uL, uM, uN, uO, uP, uQ, uR, uS, uT, dh, uU, uV, uW, uX, uY, uZ int32
	var w, gt, gu, u0, di, u1, gv, gw, gx, aK, gy, dj, u2, u3, u4, u5 int32
	var u6, u7, u8, u9, va, vb, gz, vc, gA, vd, gB, gC, gD, gE, dk, b3 int32
	var ve, vf, vg, a9, b4, gF, vh, gG, vi, dl, gH, gI, vj, vk, gJ, gK int32
	var vl, gL, vm, dm, gM, gN, vn, gO, vo, vp, vq, vr, vs, vt, gP, vu int32
	var vv, gQ, vw, ab, gR, bl, gS, b5, vx, vy, vz, vA, vB, vC, b6, vD int32
	var gT, vE, vF, vG, vH, vI, vJ, gU, gV, dn, b7, do, vK, dp, gW, aw int32
	var ax, dq, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, dr, vX int32
	var vY, vZ, v0, v1, x, gX, gY, v2, ds, v3, gZ, g0, g1, aL, g2, dt int32
	var v4, v5, v6, v7, v8, v9, wa, g3, wb, g4, D, O, g5, bm, g6, b8 int32
	var wc, wd, we, wf, wg, wh, b9, wi, wj, wk, wl, wm, wn, wo, g7, du int32
	var ca, dv, wp, g8, dw, wq, wr, ay, az, dx, ws, wt, wu, wv, ww, wx int32
	var wy, wz, wA, wB, wC, wD, dy, wE, wF, wG, wH, wI, wJ, y, g9, ha int32
	var wK, dz, wL, hb, hc, hd, aM, he, dA, wM, wN, wO, wP, wQ, wR, wS int32
	var hf, wT, hg, wU, hh, wV, hi int32
	var d, hj, hk, wW, wX, hl, hm, wY, wZ, hn, ho, w0, w1, hp, hq, w2 int64
	var w3, hr, hs, w4, w5, ht, hu, w6, w7, hv, hw, w8, w9, hx, hy, xa int64
	var xb, hz, hA, xc, xd, hB, hC, xe, xf, hD, hE, xg, xh, hF, hG, xi int64
	var xj, hH, hI, xk, xl, hJ, hK, xm, xn, hL, hM, xo, xp, hN, hO, xq int64
	var xr, hP, hQ, xs, xt, hR, hS, xu, xv, hT, hU, xw, xx, hV, hW, xy int64
	var xz, hX, hY, xA, xB, hZ, h0, xC, xD, ba, aN, xE, h1, h2, xF, xG int64
	var xH, xI, xJ, xK, f, aO, h3, h4, xL, xM, xN, xO, xP, xQ, h5, xR int64
	var xS, xT, xU, xV, xW, dB, dC, xX, xY, xZ, x0, dD, x1, x2, x3, x4 int64
	var x5, bn, h6, x6, x7, x8, x9, ya, yb, aP, yc, yd, ye, yf, yg, yh int64
	var yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, h7, h8, yv int64
	var h9, yw, yx, yy, yz, yA, yB, yC, ia, ib, yD, yE, ic, yF, yG, id int64
	var yH, yI, ie, yJ, yK, ig, yL, yM, ih, yN, yO, ii, yP, yQ, ij, yR int64
	var yS, ik, yT, yU, il, im, yV, yW, in, io, ip, iq, ir, is, it, iu int64
	var cb, iv, yX, yY, iw, ix, iy, iz, iA, cc, iB, aA, iC, iD, iE, yZ int64
	var iF, iG, E, y0, y1, iH, y2, y3, iI, y4, y5, iJ, y6, y7, iK, P int64
	var iL, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, h int64
	var iM, iN, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, zy, zz int64
	var iO, iP, zA, zB, iQ, iR, zC, zD, iS, iT, zE, zF, iU, iV, zG, zH int64
	var iW, iX, zI, zJ, iY, iZ, zK, zL, zM, i0, i1, zN, zO, zP, zQ, zR int64
	var zS, zT, zU, zV, aQ, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6 int64
	var z7, z8, z9, Aa, Ab, Ac, Ad, i2, i3, Ae, i4, Af, Ag, Ah, Ai, Aj int64
	var Ak, Al, Am, An, Ao, Ap, i5, i6, Aq, Ar, i7, i8, As, At, i9, ja int64
	var Au, Av, jb, jc, Aw, Ax, jd, je, Ay, Az, jf, jg, AA, AB, jh, ji int64
	var AC, AD, jj, AE, jk, AF, AG, AH, AI, AJ, AK, z, aR, jl, jm, AL int64
	var AM, AN, AO, AP, AQ, jn, AR, AS, AT, AU, AV, AW, dE, dF, AX, AY int64
	var AZ, A0, dG, A1, A2, A3, A4, A5, bo, jo, A6, A7, A8, A9, Ba, Bb int64
	var aS, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq int64
	var Br, Bs, Bt, Bu, jp, jq, Bv, jr, Bw, Bx, By, Bz, BA, BB, BC, bp int64
	var BD, BE, BF, BG, dH, BH, BI, BJ, BK, BL, BM, js, aT, jt, ju, BN int64
	var BO, BP, BQ, BR, jv, BS, dI, BT, BU, BV, BW, BX, BY, BZ, Q, jw int64
	var B0, B1, B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb, F, jx, jy, Cc int64
	var Cd, jz, jA, Ce, Cf, dJ, cd, jB, Cg, jC, Ch, Ci, Cj, Ck, Cl, Cm int64
	var i, aU, jD, jE, Cn, Co, Cp, Cq, Cr, Cs, jF, Ct, Cu, Cv, Cw, Cx int64
	var Cy, dK, dL, Cz, CA, CB, CC, dM, CD, CE, CF, CG, CH, bq, jG, CI int64
	var CJ, CK, CL, CM, CN, aV, CO, CP, CQ, CR, CS, CT, CU, CV, CW, CX int64
	var CY, CZ, C0, C1, C2, C3, C4, C5, C6, jH, jI, C7, jJ, C8, C9, Da int64
	var Db, Dc, Dd, De, br, Df, jK, Dg, Dh, jL, Di, Dj, jM, Dk, Dl, jN int64
	var Dm, Dn, jO, Do, Dp, jP, Dq, Dr, jQ, Ds, Dt, jR, jS, jT, jU, jV int64
	var jW, jX, jY, ce, jZ, aB, j0, j1, j2, Du, j3, j4, G, Dv, Dw, R int64
	var j5, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, k, DJ, DK int64
	var DL, DM, DN, DO, DP, DQ, j6, j7, DR, DS, j8, j9, DT, DU, dN, cf int64
	var ka, DV, kb, DW, DX, DY, DZ, D0, D1, l, aW, kc, kd, D2, D3, D4 int64
	var D5, D6, D7, ke, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, dO, dP, Eg, Eh int64
	var Ei, Ej, dQ, Ek, El, Em, En, Eo, bs, kf, Ep, Eq, Er, Es, Et, Eu int64
	var aX, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI, EJ int64
	var EK, EL, EM, EN, kg, kh, EO, ki, EP, EQ, ER, ES, ET, EU, EV, dR int64
	var EW, EX, EY, EZ, E0, E1, E2, E3, E4, S, kj, E5, E6, E7, E8, E9 int64
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, A, Fl, Fm, Fn, Fo int64
	var Fp, Fq, kk, Fr, Fs, Ft, Fu, Fv, Fw, kl, km, Fx, Fy, cg, kn, Fz int64
	var FA, FB, FC, FD, ko, FE, FF, kp, FG, FH, ch, kq, FI, FJ, FK, FL int64
	var FM, FN, FO, kr, ks, FP, FQ, kt, ku, FR, FS, kv, kw, kx, FT, ky int64
	var FU, FV, FW, FX, n, aY, kz, kA, FY, FZ, F0, F1, F2, F3, kB, F4 int64
	var F5, F6, F7, F8, F9, Ga, Gb, kC, kD, Gc, Gd, Ge, Gf, kE, Gg, Gh int64
	var Gi, Gj, bt, kF, Gk, Gl, Gm, Gn, kG, aZ, kH, kI, Go, Gp, Gq, Gr int64
	var Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, GH int64
	var GI, GJ, GK, GL, GM, GN, dS, GO, kJ, GP, GQ, kK, kL, GR, GS, kM int64
	var kN, GT, GU, kO, kP, GV, GW, kQ, T, kR, GX, GY, GZ, G1, G2, G3 int64
	var G4, G5, G6, G7, G8, G9, o, dT, kS, Ha, Hb, Hc, Hd, He, Hf, Hg int64
	var Hh, kT, U, kU, kV, kW, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr int64
	var kX, kY, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, V, kZ, k0, k1 int64
	var HC, HD, HE, HF, HG, HH, HI, HJ, HK, HL, k2, k3, k4, k5, k6, k7 int64
	var k8, ci, k9, HM, HN, la, lb, lc, ld, le, cj, lf, aC, lg, lh, li int64
	var HO, lj, lk, H, HP, HQ, ll, lm, HR, HS, ln, lo, HT, HU, lp, lq int64
	var HV, HW, lr, HX, ls, HY, HZ, H0, H1, H2, H3, I, a0, lt, lu, H4 int64
	var H5, H6, H7, H8, H9, lv, Ia, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij int64
	var Ik, Il, dU, Im, In, Io, Ip, Iq, bu, lw, Ir, Is, It, Iu, Iv, Iw int64
	var a1, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ, IK, IL int64
	var IM, IN, IO, IP, lx, ly, IQ, lz, IR, IS, IT, IU, IV, IW, IX, dV int64
	var IY, IZ, I0, I1, I2, W, lA, I3, I4, I5, I6, I7, I8, I9, Ja, Jb int64
	var Jc, Jd, Je, L, lB, lC, lD, lE, lF, lG, lH, ck, lI, Jf, Jg, lJ int64
	var lK, lL, lM, lN, cl, lO, aD, lP, lQ, lR, Jh, lS, lT, J, Ji, Jj int64
	var lU, lV, Jk, Jl, lW, lX, Jm, Jn, Jo, Jp, lY, Jq, Jr, lZ, Js, l5 int64
	var Jt, Ju, Jv, Jw, Jx, Jy, a2, l6, l7, Jz, JA, JB, JC, JD, JE, l8 int64
	var JF, JG, dW, JH, JI, l9, ma, JJ, JK, JL, JM, cm, mb, JN, JO, JP int64
	var JQ, bv, mc, JR, JS, JT, JU, JV, a3, JW, JX, JY, JZ, J0, J1, J2 int64
	var J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, md, me, Ke, mf, Kf int64
	var Kg, Kh, Ki, Kj, Kk, Kl, mg, Km, Kn, Ko, Kp, Kq, cn, Kr, Ks, Kt int64
	var Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, mh, KD, mi, KE, KF, KG, KH int64
	var KI, KJ, K, a4, mj, mk, KK, KL, KM, KN, KO, KP, ml, KQ, KR, KS int64
	var KT, KU, KV, mm, mn, KW, KX, KY, KZ, co, mo, K0, K1, K2, K3, bw int64
	var mp, K4, K5, K6, K7, K8, K9, a5, La, Lb, Lc, Ld, Le, Lf, Lg, Lh int64
	var Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, mq, mr, Lt, ms, Lu int64
	var Lv, Lw, Lx, Ly, Lz, LA, dX, LB, LC, LD, X, mt, LE, LF, LG, LH int64
	var LI, LJ, LK, LL, LM, LN, LO, LP, N, mu int64
	var LQ, LR, LS, mv, mw, mx, my, LT, LU, LV, mz, LW, bx, LX, LY, LZ float64
	var ac, ad, dY, a6, mA, L0, mB, L2, mC, L3, L5, mD, mE, mF, mG, Ma float64
	var Mb, Mc, mH, Md, by, Me, Mf, mI, mJ, Mg, Mh, mK, mL, mM, Mi, Mj float64
	var mN, mO, mP, mQ, Mk, Ml, Mm, mR, Mn, bz, Mo, Mp, Mq, ae, Mr, Ms float64
	var mS, mT, mU, mV, Mt, Mu, Mv, mW, Mw, bA, Mx, My, mX, mY, Mz, mZ float64
	var m0, MA, m1, m2, MB, MC, m3, m4, B, C, m5, m6, m7, m8, MD, ME float64
	var MF, m9, MG, bB, MH, MI, MJ, p, q, cp, na, nb, nc, nd, af, ag float64
	var MK, ML, ne, nf, ng, nh, MM, MN, MO, ni, MP, bC, MQ, MR, ah, ai float64
	var dZ, nj, MS, MT, nk, nl, bb, nm, nn, MU, MV, no, MW, MX, MY, np float64
	var d0, MZ, nq, nr, ns, nt, nu, nv, M0, M1, M2, nw, M3, bD, M4, M5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = of, om, pZ, p6, qX, q4, rC, r8, sf, s5, tc, uu, uB, vz, vG, we
	_ = wl
	nx = m.G0
	b = nx - 11968
	m.G0 = b
	if 33030144 <= uint32(b+9920) {
		goto aQ
	}
	ny = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ny-(b+9920)) < 131073 {
		goto aQ
	}
	Fn935(m, b+9920)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
aQ:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = d
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	LQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = c + base.I32_trunc_sat_f64_u(LQ)
	nA = *(*int32)(unsafe.Add(a, uint32(g)))
	switch nA + -1 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	case 3:
		goto bU
	case 4:
		goto bV
	case 5:
		goto bW
	case 6:
		goto bX
	case 7:
		goto bY
	default:
	}
b:
	Jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Jp
	Fn755(m, b+7360, b+832)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if 1 < uint64(lY+-1) {
		goto bZ
	}
	dZ = float64(0)
	gP = *(*int32)(unsafe.Add(a, _consts[56]))
	nj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if base.F64_gt(nj, dZ)|base.F64_lt(nj, dZ) != 1 {
		O = gP
		d0 = dZ
		goto X
	}
	ab = gP
b0:
	lZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lZ
	Js = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Js
	gR = 0
	l5 = lZ & 4294967295
	if l5 != 7 {
		b6 = gR
		goto Y
	}
	MS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bl = base.I32_trunc_sat_f64_u(MS)
	gS = ab + bl
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(gS)+6)))
	if b5 == 0 {
		b6 = bl
		goto Y
	}
	Jt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Jt
	Ju = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Ju
	vx = Fn1189(m, b+800)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	if vx != 0 {
		b6 = bl
		goto Y
	}
	vz = 0
	vA = *(*int32)(unsafe.Add(a, _consts[56]))
	vB = *(*int32)(unsafe.Add(a, _consts[150]))
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(vA+vB+b5*24)+22)))
	if vC == 0 {
		goto b1
	}
	b6 = bl
Y:
	Jv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Jw
	Fn1036(m, b+9120, b+784)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Jy
	MT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	gT = base.I32_trunc_sat_f64_u(MT)
	vE = *(*int32)(unsafe.Add(a, uint32(ab+gT)))
	gU = gR
	gV = gT
	dn = b6
	b7 = 65536
	do = vE
b2:
	vK = *(*int32)(unsafe.Add(a, _consts[153]))
	if do == 0 {
		goto c
	}
	dp = ab + gV
	gW = ab + dn
	aw = gU + ab + 9
	ax = 0
	dq = ab
b3:
	if b7 != 65536 {
		goto b4
	}
	vL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(vL) <= uint32(ax) {
		goto Z
	}
	vM = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if uint32(vM) <= uint32(ax) {
		goto Z
	}
	vN = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	a2 = *(*int64)(unsafe.Add(a, uint32(dq+vN)))
	if a2 == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(a2) {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = a2
aa:
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = JA
b6:
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(gW)+6)))
	if b7 == vQ {
		goto y
	}
	if l5 != 7 {
		goto b7
	}
	vR = *(*int32)(unsafe.Add(a, _consts[153]))
	if vR == vK {
		goto y
	}
b7:
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = JD
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = JE
	Fn1554(m, b+7344, b+768, b+752)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if 1 < uint64(l8+-1) {
		goto b8
	}
	nk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	nl = float64(0)
	if base.F64_gt(nk, nl)|base.F64_lt(nk, nl) == 1 {
		goto y
	}
n:
	g4 = ax + 1
	if do != g4 {
		aw = aw + 12
		ax = g4
		dq = dq + 8
		goto b3
	}
c:
	mu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mu
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu
	m.G0 = b + 11968
	return
a:
	return
X:
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mh
	KD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = KD
	g5 = 0
	mi = mh & 4294967295
	if mi != 7 {
		b9 = g5
		goto ab
	}
	MZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bm = base.I32_trunc_sat_f64_u(MZ)
	g6 = O + bm
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g6)+6)))
	if b8 == 0 {
		b9 = bm
		goto ab
	}
	KE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = KE
	KF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = KF
	wc = Fn1189(m, b+416)
	a = m.M
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	if wc != 0 {
		b9 = bm
		goto ab
	}
	we = 0
	wf = *(*int32)(unsafe.Add(a, _consts[56]))
	wg = *(*int32)(unsafe.Add(a, _consts[150]))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(wf+wg+b8*24)+22)))
	if wh == 0 {
		goto b9
	}
	b9 = bm
ab:
	KG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = KG
	KH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = KH
	Fn1036(m, b+9120, b+400)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = KJ
	nq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	wj = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(nq))))
	g7 = g5
	du = b9
	ca = 65536
	dv = wj
	nr = nq
ca:
	wp = *(*int32)(unsafe.Add(a, _consts[153]))
	if dv == 0 {
		goto c
	}
	g8 = O + du
	dw = O + base.I32_trunc_sat_f64_u(nr)
	wq = 0
	wr = *(*int32)(unsafe.Add(a, _consts[60]))
	ay = g7 + O + 9
	az = wq
	dx = O
	K = 0
cb:
	if ca != 65536 {
		goto cc
	}
	ws = *(*int32)(unsafe.Add(a, uint32(dw)))
	if uint32(ws) <= uint32(az) {
		goto ac
	}
	wt = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if uint32(wt) <= uint32(az) {
		goto ac
	}
	wu = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	a4 = *(*int64)(unsafe.Add(a, uint32(dx+wu)))
	if a4 == 0 {
		goto ac
	}
	if 18444492273895866367 < uint64(a4) {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = a4
ad:
	KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = KL
ce:
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(g8)+6)))
	if ca == wx {
		goto z
	}
	if mi != 7 {
		goto cf
	}
	wy = *(*int32)(unsafe.Add(a, _consts[153]))
	if wy == wp {
		goto z
	}
cf:
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = KN
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = KP
	Fn1554(m, b+7296, b+384, b+368)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	if 1 < uint64(ml+-1) {
		goto cg
	}
	ns = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	nt = float64(0)
	if base.F64_gt(ns, nt)|base.F64_lt(ns, nt) == 1 {
		goto z
	}
	N = K
l:
	hi = az + 1
	if dv != hi {
		ay = ay + 12
		az = hi
		dx = dx + 8
		K = N
		goto cb
	}
	goto c
g:
	O = D
	d0 = float64(0)
	goto X
aR:
	lW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = lW
	lX = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = lW
	Jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Jn
	Fn289(m, b+9120, l1, b+5440, b+5424)
	a = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	D = c
	goto g
ch:
	lU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = lU
	lV = 4665051914793123840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = lV
	Jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = Jk
	Jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = lU
	vr = Fn2625(m, b+5472, b+5456)
	a = m.M
	if vr == 0 {
		goto b
	}
	goto aR
h:
	lr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lr
	HX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = HX
	gm = 0
	ls = lr & 4294967295
	if ls != 7 {
		b1 = gm
		goto ae
	}
	MK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bk = base.I32_trunc_sat_f64_u(MK)
	gn = c + bk
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(gn)+6)))
	if b0 == 0 {
		b1 = bk
		goto ae
	}
	HY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = HZ
	us = Fn1189(m, b+2704)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	if us != 0 {
		b1 = bk
		goto ae
	}
	uu = 0
	uv = *(*int32)(unsafe.Add(a, _consts[56]))
	uw = *(*int32)(unsafe.Add(a, _consts[150]))
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(uv+uw+b0*24)+22)))
	if ux == 0 {
		goto ci
	}
	b1 = bk
ae:
	H0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = H1
	Fn1036(m, b+9120, b+2688)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = H3
	ML = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	gp = base.I32_trunc_sat_f64_u(ML)
	uz = *(*int32)(unsafe.Add(a, uint32(c+gp)))
	gq = gm
	gr = gp
	dd = b1
	b2 = 65536
	de = uz
cj:
	uF = *(*int32)(unsafe.Add(a, _consts[153]))
	if de == 0 {
		goto c
	}
	df = c + gr
	gs = c + dd
	uG = 0
	uH = *(*int32)(unsafe.Add(a, _consts[60]))
	au = gq + c + 9
	av = uG
	dg = c
	I = 0
ck:
	if b2 != 65536 {
		goto cl
	}
	uI = *(*int32)(unsafe.Add(a, uint32(df)))
	if uint32(uI) <= uint32(av) {
		goto af
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if uint32(uJ) <= uint32(av) {
		goto af
	}
	uK = *(*int32)(unsafe.Add(a, uint32(df)+4))
	a0 = *(*int64)(unsafe.Add(a, uint32(dg+uK)))
	if a0 == 0 {
		goto af
	}
	if 18444492273895866367 < uint64(a0) {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = a0
ag:
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = H5
cn:
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+6)))
	if b2 == uN {
		goto A
	}
	if ls != 7 {
		goto co
	}
	uO = *(*int32)(unsafe.Add(a, _consts[153]))
	if uO == uF {
		goto A
	}
co:
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = H9
	Fn1554(m, b+7584, b+2672, b+2656)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	if 1 < uint64(lv+-1) {
		goto cp
	}
	ne = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	nf = float64(0)
	if base.F64_gt(ne, nf)|base.F64_lt(ne, nf) == 1 {
		goto A
	}
	L = I
m:
	gB = av + 1
	if de != gB {
		au = au + 12
		av = gB
		dg = dg + 8
		I = L
		goto ck
	}
	goto c
ah:
	ln = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ln
	lo = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ln
	HT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = HU
	Fn289(m, b+9120, l1, b+2896, b+2880)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	lp = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = lp
	lq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = lq
	HV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = HW
	Fn289(m, b+9120, l1, b+2864, b+2848)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	goto h
cq:
	ll = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ll
	lm = 4674738612233830400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = lm
	HR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = HS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ll
	up = Fn2625(m, b+4656, b+4640)
	a = m.M
	if up == 0 {
		goto b
	}
	goto ah
cr:
	kr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = kr
	ks = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kr
	FP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = FQ
	Fn289(m, b+9120, l1, b+2032, b+2016)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	kt = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = kt
	ku = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ku
	FR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = FS
	Fn289(m, b+9120, l1, b+2000, b+1984)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	kv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = kv
	kw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = kx
	FT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = FT
	fL = 0
	ky = kx & 4294967295
	if ky != 7 {
		bW = fL
		goto ai
	}
	MB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bi = base.I32_trunc_sat_f64_u(MB)
	fM = c + bi
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(fM)+6)))
	if bV == 0 {
		bW = bi
		goto ai
	}
	FU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = FV
	s3 = Fn1189(m, b+1968)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	if s3 != 0 {
		bW = bi
		goto ai
	}
	s5 = 0
	s6 = *(*int32)(unsafe.Add(a, _consts[56]))
	s7 = *(*int32)(unsafe.Add(a, _consts[150]))
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(s6+s7+bV*24)+22)))
	if s8 == 0 {
		goto cs
	}
	bW = bi
ai:
	FW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = FX
	Fn1036(m, b+9840, b+1952)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	MC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fN = base.I32_trunc_sat_f64_u(MC)
	ta = *(*int32)(unsafe.Add(a, uint32(c+fN)))
	fO = fL
	fP = fN
	c3 = bW
	bX = 65536
	c4 = ta
ct:
	tg = *(*int32)(unsafe.Add(a, _consts[153]))
	if c4 != 0 {
		goto cu
	}
	m3 = float64(0)
	dT = 0
	cp = m3
	na = m3
cv:
	kS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = kS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = na
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cp
	nb = float64(0)
	if base.F64_gt(cp, nb)|base.F64_lt(cp, nb) == 1 {
		goto cw
	}
	kX = dT
cx:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if 1 < uint64(kY+-1) {
		goto cy
	}
	nc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nd = float64(0)
	if base.F64_gt(nc, nd)|base.F64_lt(nc, nd) == 1 {
		goto aS
	}
	goto c
cz:
	j6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = j6
	j7 = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = j7
	DR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = DS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = j6
	r4 = Fn2625(m, b+5408, b+5392)
	a = m.M
	if r4 == 0 {
		goto cq
	}
	j8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = j8
	j9 = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = j8
	DT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = DU
	Fn289(m, b+9120, l1, b+5376, b+5360)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dN
	cf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cf
	ka = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ka
	DV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = DV
	fv = 0
	kb = ka & 4294967295
	if kb != cf {
		bT = fv
		goto aj
	}
	Mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bh = base.I32_trunc_sat_f64_u(Mr)
	fw = c + bh
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(fw)+6)))
	if bS == 0 {
		bT = bh
		goto aj
	}
	DW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = DX
	r6 = Fn1189(m, b+5344)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if r6 != 0 {
		bT = bh
		goto aj
	}
	r8 = 0
	r9 = *(*int32)(unsafe.Add(a, _consts[56]))
	sa = *(*int32)(unsafe.Add(a, _consts[150]))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(r9+sa+bS*24)+22)))
	if sb == 0 {
		goto cA
	}
	bT = bh
aj:
	DY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = DZ
	Fn1036(m, b+9120, b+5328)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = D1
	Ms = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fx = base.I32_trunc_sat_f64_u(Ms)
	sd = *(*int32)(unsafe.Add(a, uint32(c+fx)))
	fy = fv
	fz = fx
	cT = bT
	bU = 65536
	cU = sd
cB:
	sj = *(*int32)(unsafe.Add(a, _consts[153]))
	if cU == 0 {
		goto cC
	}
	cV = c + fz
	fA = c + cT
	sk = 0
	sl = *(*int32)(unsafe.Add(a, _consts[60]))
	aq = fy + c + 9
	ar = sk
	cW = c
	l = 0
cD:
	if bU != 65536 {
		goto cE
	}
	sm = *(*int32)(unsafe.Add(a, uint32(cV)))
	if uint32(sm) <= uint32(ar) {
		goto ak
	}
	sn = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if uint32(sn) <= uint32(ar) {
		goto ak
	}
	so = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	aW = *(*int64)(unsafe.Add(a, uint32(cW+so)))
	if aW == 0 {
		goto ak
	}
	if 18444492273895866367 < uint64(aW) {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aW
al:
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = D3
cG:
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if bU == sr {
		goto B
	}
	if kb != 7 {
		goto cH
	}
	ss = *(*int32)(unsafe.Add(a, _consts[153]))
	if ss == sj {
		goto B
	}
cH:
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = D7
	Fn1554(m, b+8272, b+5312, b+5296)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if 1 < uint64(ke+-1) {
		goto cI
	}
	mS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	mT = float64(0)
	if base.F64_gt(mS, mT)|base.F64_lt(mS, mT) == 1 {
		goto B
	}
	A = l
i:
	fJ = ar + 1
	if cU != fJ {
		aq = aq + 12
		ar = fJ
		cW = cW + 8
		l = A
		goto cD
	}
cC:
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Fq
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if 1 < uint64(kk+-1) {
		goto cJ
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mY = float64(0)
	c0 = base.F64_gt(mX, mY) | base.F64_lt(mX, mY)
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_s(c0)
	sU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if sU == 0 {
		goto cK
	}
	Ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = Fw
	Fn1562(m, b+9824, b+4848, 92168, b+4832, 1202408, 1)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kl == 0 {
		goto aU
	}
	if kl != 7 {
		goto cL
	}
	Mz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Mz) == 0 {
		goto aU
	}
cL:
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if 1 < uint64(km+-1) {
		goto cM
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	m0 = float64(0)
	c1 = base.F64_gt(mZ, m0) | base.F64_lt(mZ, m0)
aV:
	cg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cg
	kn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_s(c1)
	Fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = FB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = cg
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = FD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = cg
	Fn167(m, b+9856, l1, b+4800, b+4784, b+4768, b+4752)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	goto c
cN:
	jx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = jx
	jy = 4681147115756322816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = jy
	Cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = Cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = jx
	qT = Fn2625(m, b+7120, b+7104)
	a = m.M
	if qT == 0 {
		goto b
	}
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = jz
	jA = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = jz
	Ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = Cf
	Fn289(m, b+9120, l1, b+7088, b+7072)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dJ
	cd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cd
	jB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = jB
	Cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Cg
	e4 = 0
	jC = jB & 4294967295
	if jC != cd {
		bO = e4
		goto am
	}
	Mi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	be = base.I32_trunc_sat_f64_u(Mi)
	e5 = c + be
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e5)+6)))
	if bN == 0 {
		bO = be
		goto am
	}
	Ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = Ci
	qV = Fn1189(m, b+7056)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if qV != 0 {
		bO = be
		goto am
	}
	qX = 0
	qY = *(*int32)(unsafe.Add(a, _consts[56]))
	qZ = *(*int32)(unsafe.Add(a, _consts[150]))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(qY+qZ+bN*24)+22)))
	if q0 == 0 {
		goto cO
	}
	bO = be
am:
	Cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Ck
	Fn1036(m, b+9120, b+7040)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Cm
	Mj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	e6 = base.I32_trunc_sat_f64_u(Mj)
	q2 = *(*int32)(unsafe.Add(a, uint32(c+e6)))
	e7 = e4
	e8 = e6
	cK = bO
	bP = 65536
	cL = q2
cP:
	q8 = *(*int32)(unsafe.Add(a, _consts[153]))
	if cL == 0 {
		goto cQ
	}
	cM = c + e8
	e9 = c + cK
	q9 = 0
	ra = *(*int32)(unsafe.Add(a, _consts[60]))
	ao = e7 + c + 9
	ap = q9
	cN = c
	i = 0
cR:
	if bP != 65536 {
		goto cS
	}
	rb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if uint32(rb) <= uint32(ap) {
		goto an
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if uint32(rc) <= uint32(ap) {
		goto an
	}
	rd = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aU = *(*int64)(unsafe.Add(a, uint32(cN+rd)))
	if aU == 0 {
		goto an
	}
	if 18444492273895866367 < uint64(aU) {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aU
ao:
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Co
cU:
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+6)))
	if bP == rg {
		goto C
	}
	if jC != 7 {
		goto cV
	}
	rh = *(*int32)(unsafe.Add(a, _consts[153]))
	if rh == q8 {
		goto C
	}
cV:
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = Cs
	Fn1554(m, b+8144, b+7024, b+7008)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	if 1 < uint64(jF+-1) {
		goto cW
	}
	mN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	mO = float64(0)
	if base.F64_gt(mN, mO)|base.F64_lt(mN, mO) == 1 {
		goto C
	}
	k = i
f:
	fu = ap + 1
	if cL != fu {
		ao = ao + 12
		ap = fu
		cN = cN + 8
		i = k
		goto cR
	}
cQ:
	DJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = DQ
	Fn754(m, b+9120, l1, b+6336, b+6320, b+6304, b+6288)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	goto c
cX:
	jh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = jh
	ji = 4681440685360939008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = ji
	AC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = AD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = jh
	pW = Fn2625(m, b+6048, b+6032)
	a = m.M
	if pW == 0 {
		goto ch
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = jj
	AE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = AE
	eL = 0
	jk = jj & 4294967295
	if jk != 7 {
		bL = eL
		goto ap
	}
	L3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bd = base.I32_trunc_sat_f64_u(L3)
	eM = c + bd
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if bK == 0 {
		bL = bd
		goto ap
	}
	AF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = AG
	pX = Fn1189(m, b+6016)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	if pX != 0 {
		bL = bd
		goto ap
	}
	pZ = 0
	p0 = *(*int32)(unsafe.Add(a, _consts[56]))
	p1 = *(*int32)(unsafe.Add(a, _consts[150]))
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(p0+p1+bK*24)+22)))
	if p2 == 0 {
		goto cY
	}
	bL = bd
ap:
	AH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = AI
	Fn1036(m, b+9120, b+6000)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = AK
	L5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eN = base.I32_trunc_sat_f64_u(L5)
	p4 = *(*int32)(unsafe.Add(a, uint32(c+eN)))
	eO = eL
	eP = eN
	cC = bL
	bM = 65536
	cD = p4
cZ:
	qa = *(*int32)(unsafe.Add(a, _consts[153]))
	if cD == 0 {
		goto c
	}
	cE = c + eP
	eQ = c + cC
	qb = 0
	qc = *(*int32)(unsafe.Add(a, _consts[60]))
	am = eO + c + 9
	an = qb
	cF = c
	z = 0
c0:
	if bM != 65536 {
		goto c1
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cE)))
	if uint32(qd) <= uint32(an) {
		goto aq
	}
	qe = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if uint32(qe) <= uint32(an) {
		goto aq
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(cF+qf)))
	if aR == 0 {
		goto aq
	}
	if 18444492273895866367 < uint64(aR) {
		goto c2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aR
ar:
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = AM
c3:
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if bM == qi {
		goto D
	}
	if jk != 7 {
		goto c4
	}
	qj = *(*int32)(unsafe.Add(a, _consts[153]))
	if qj == qa {
		goto D
	}
c4:
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = AQ
	Fn1554(m, b+7856, b+5984, b+5968)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	if 1 < uint64(jn+-1) {
		goto c5
	}
	mD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	mE = float64(0)
	if base.F64_gt(mD, mE)|base.F64_lt(mD, mE) == 1 {
		goto D
	}
	F = z
k:
	e3 = an + 1
	if cD != e3 {
		am = am + 12
		an = e3
		cF = cF + 8
		z = F
		goto c0
	}
	goto c
c6:
	i7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = i7
	i8 = 4681441784872566784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = i8
	As = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = As
	At = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = At
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = i7
	pR = Fn2625(m, b+6208, b+6192)
	a = m.M
	if pR == 0 {
		goto b
	}
	i9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = i9
	ja = 4680872237849378816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = i9
	Au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = Av
	Fn289(m, b+9120, l1, b+6176, b+6160)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	jb = 4680879934430773248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = jb
	jc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = jc
	Aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = Ax
	Fn289(m, b+9120, l1, b+6144, b+6128)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	jd = 4680876635895889920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = jd
	je = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = je
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = je
	Ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = Az
	Fn289(m, b+9120, l1, b+6112, b+6096)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	jf = 4680886531500539904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = jf
	jg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = jg
	AA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = AB
	Fn289(m, b+9120, l1, b+6080, b+6064)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	D = c
	goto g
c7:
	i5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = i5
	i6 = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = i6
	Aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = Ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = i5
	pQ = Fn2625(m, b+6240, b+6224)
	a = m.M
	if pQ == 0 {
		goto b
	}
	goto aR
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 0
	bJ = c + l1
	dY = base.F64_convert_i32_u(l1)
	a6 = float64(0)
c8:
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = zM
	i0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = i0
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+1968)))
	mA = *(*float64)(unsafe.Add(a, uint32(bJ)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = i1
	if i1 != 72 {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 1
	pE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mA))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(pE)
da:
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if zR != 1 {
		goto db
	}
	L0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if base.F64_lt(a6, L0) != 0 {
		goto aX
	}
dc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dY
	O = c
	d0 = dY
	goto X
dd:
	iY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = iY
	iZ = 4681434088291172352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = iZ
	zK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = zL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = iY
	pD = Fn2625(m, b+4496, b+4480)
	a = m.M
	if pD == 0 {
		goto b
	}
	goto aW
de:
	iS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = iS
	iT = 4681436287314427904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = iT
	zE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = zF
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iS
	pA = Fn2625(m, b+3216, b+3200)
	a = m.M
	if pA == 0 {
		goto b
	}
	iU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = iU
	iV = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = iU
	zG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = zH
	Fn289(m, b+9120, l1, b+3184, b+3168)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	iW = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = iW
	iX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iX
	zI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = zJ
	Fn289(m, b+9120, l1, b+3152, b+3136)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	D = c
	goto g
df:
	iQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = iQ
	iR = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = iR
	zC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iQ
	pz = Fn2625(m, b+2928, b+2912)
	a = m.M
	if pz == 0 {
		goto b
	}
	goto ah
dg:
	iO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = iO
	iP = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = iP
	zA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = zB
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iO
	py = Fn2625(m, b+2064, b+2048)
	a = m.M
	if py != 0 {
		goto cr
	}
	goto b
dh:
	hX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = hX
	hY = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = hY
	xA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = xB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = hX
	ob = Fn2625(m, b+4272, b+4256)
	a = m.M
	if ob == 0 {
		goto de
	}
	hZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = hZ
	h0 = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = hZ
	xC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = xD
	Fn289(m, b+9120, l1, b+4240, b+4224)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ba
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = aN
	xE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = xE
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = h1
	ea = 0
	h2 = h1 & 4294967295
	if h2 != aN {
		bF = ea
		goto as
	}
	LR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bc = base.I32_trunc_sat_f64_u(LR)
	eb = c + bc
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+6)))
	if bE == 0 {
		bF = bc
		goto as
	}
	xF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = xG
	od = Fn1189(m, b+4208)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	if od != 0 {
		bF = bc
		goto as
	}
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[56]))
	oh = *(*int32)(unsafe.Add(a, _consts[150]))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(og+oh+bE*24)+22)))
	if oi == 0 {
		goto di
	}
	bF = bc
as:
	xH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = xI
	Fn1036(m, b+9120, b+4192)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = xK
	LS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	ec = base.I32_trunc_sat_f64_u(LS)
	ok = *(*int32)(unsafe.Add(a, uint32(c+ec)))
	ed = ea
	ee = ec
	cq = bF
	bG = 65536
	cr = ok
dj:
	oq = *(*int32)(unsafe.Add(a, _consts[153]))
	if cr == 0 {
		goto dk
	}
	cs = c + ee
	ef = c + cq
	or = 0
	os = *(*int32)(unsafe.Add(a, _consts[60]))
	aj = ed + c + 9
	ak = or
	ct = c
	f = 0
dl:
	if bG != 65536 {
		goto dm
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cs)))
	if uint32(ot) <= uint32(ak) {
		goto at
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if uint32(ou) <= uint32(ak) {
		goto at
	}
	ov = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(ct+ov)))
	if aO == 0 {
		goto at
	}
	if 18444492273895866367 < uint64(aO) {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aO
au:
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = xM
do:
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+6)))
	if bG == oy {
		goto E
	}
	if h2 != 7 {
		goto dp
	}
	oz = *(*int32)(unsafe.Add(a, _consts[153]))
	if oz == oq {
		goto E
	}
dp:
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = xQ
	Fn1554(m, b+8656, b+4176, b+4160)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	if 1 < uint64(h5+-1) {
		goto dq
	}
	mv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	mw = float64(0)
	if base.F64_gt(mv, mw)|base.F64_lt(mv, mw) == 1 {
		goto E
	}
	h = f
d:
	eI = ak + 1
	if cr != eI {
		aj = aj + 12
		ak = eI
		ct = ct + 8
		f = h
		goto dl
	}
dk:
	iM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = iM
	iN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = iN
	zm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = zz
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = iN
	Fn752(m, b+9120, l1, b+3344, b+3328, b+3312, b+3296, b+3280, b+3264, b+3248, b+3232)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto c
bX:
	if Y != 195 {
		goto dr
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d9 = n7
ds:
	if d9 != 100 {
		goto b
	}
	hT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = hT
	hU = 4681446182919077888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = hU
	xw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = xx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = hT
	n9 = Fn2625(m, b+7216, b+7200)
	a = m.M
	if n9 == 0 {
		goto b
	}
	hV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = hV
	hW = 4680879934430773248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = hV
	xy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = xz
	Fn289(m, b+9120, l1, b+7184, b+7168)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	D = c
	goto g
bY:
	if Y != 195 {
		goto dt
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d8 = n4
du:
	switch d8&65535 + -109 {
	case 0:
		goto dv
	default:
		goto b
	case 7:
		goto cN
	}
bW:
	if Y != 195 {
		goto dw
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d7 = n1
dx:
	switch d7&65535 + -100 {
	case 0:
		goto c6
	default:
		goto b
	case 5:
		goto c7
	case 7:
		goto dy
	case 11:
		goto cX
	case 15:
		goto cz
	}
bV:
	if Y != 195 {
		goto dz
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d6 = nV
dA:
	switch d6&65535 + -97 {
	case 0:
		goto dB
	default:
		goto b
	case 4:
		goto dC
	case 8:
		goto dh
	case 15:
		goto dD
	case 19:
		goto dE
	case 21:
		goto dd
	}
bS:
	if Y != 195 {
		goto dF
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d5 = nQ
dG:
	switch d5&65535 + -98 {
	case 0:
		goto dH
	default:
		goto b
	case 6:
		goto dI
	case 10:
		goto dJ
	}
bR:
	if Y != 195 {
		goto dK
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d3 = nO
dL:
	d4 = d3&65535 + -97
	if 15 < uint32(d4) {
		goto b
	}
	if int32(1)<<(uint(d4)%32)&32833 != 0 {
		D = c
		goto g
	}
	goto b
bU:
	if Y != 195 {
		goto dM
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d2 = nH
dN:
	switch d2&65535 + -97 {
	case 0:
		goto dO
	case 1:
		goto dP
	default:
		goto b
	case 11:
		goto df
	case 12:
		goto dQ
	case 15:
		goto dR
	case 18:
		goto dS
	}
bT:
	if Y != 195 {
		goto dT
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d1 = nB
dU:
	switch d1&65535 + -99 {
	case 0:
		goto dV
	case 1:
		goto dW
	default:
		goto b
	case 6:
		goto dg
	case 16:
		goto dX
	case 20:
		goto dY
	}
dT:
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d1 = nC
	goto dU
dY:
	hp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = hp
	hq = 4681430240000475136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = hq
	w2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hp
	nG = Fn2625(m, b+2768, b+2752)
	a = m.M
	if nG != 0 {
		goto h
	}
	goto b
dV:
	hn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = hn
	ho = 4681429690244661248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = ho
	w0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = w1
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hn
	nF = Fn2625(m, b+2736, b+2720)
	a = m.M
	if nF != 0 {
		goto h
	}
	goto b
dX:
	hl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = hl
	hm = 4681428590733033472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = hm
	wY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = wZ
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	nE = Fn2625(m, b+896, b+880)
	a = m.M
	if nE != 0 {
		D = c
		goto g
	}
	goto b
dW:
	hj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = hj
	hk = 4680659482349404160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = hk
	wW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = wX
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hj
	nD = Fn2625(m, b+864, b+848)
	a = m.M
	if nD != 0 {
		D = c
		goto g
	}
	goto b
dM:
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d2 = nI
	goto dN
dQ:
	hz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = hz
	hA = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = hA
	xc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = xd
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hz
	nN = Fn2625(m, b+3024, b+3008)
	a = m.M
	if nN != 0 {
		goto h
	}
	goto b
dP:
	hx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = hx
	hy = 4681431889267916800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = hy
	xa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = xb
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hx
	nM = Fn2625(m, b+2992, b+2976)
	a = m.M
	if nM != 0 {
		goto h
	}
	goto b
dO:
	hv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = hv
	hw = 4681431339512102912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = hw
	w8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hv
	nL = Fn2625(m, b+2960, b+2944)
	a = m.M
	if nL != 0 {
		goto h
	}
	goto b
dR:
	ht = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ht
	hu = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = hu
	w6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = w7
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ht
	nK = Fn2625(m, b+2832, b+2816)
	a = m.M
	if nK != 0 {
		D = c
		goto g
	}
	goto b
dS:
	hr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = hr
	hs = 4681097087977259008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = hs
	w4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = w5
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hr
	nJ = Fn2625(m, b+2800, b+2784)
	a = m.M
	if nJ != 0 {
		D = c
		goto g
	}
	goto b
dK:
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d3 = nP
	goto dL
dF:
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d5 = nR
	goto dG
dI:
	hF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = hF
	hG = 4681433538535358464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = hG
	xi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = xj
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hF
	nU = Fn2625(m, b+3120, b+3104)
	a = m.M
	if nU != 0 {
		goto h
	}
	goto b
dH:
	hD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = hD
	hE = 4681432988779544576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = hE
	xg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = xh
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hD
	nT = Fn2625(m, b+3088, b+3072)
	a = m.M
	if nT != 0 {
		goto h
	}
	goto b
dJ:
	hB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = hB
	hC = 4681432439023730688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = hC
	xe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = xf
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hB
	nS = Fn2625(m, b+3056, b+3040)
	a = m.M
	if nS != 0 {
		D = c
		goto g
	}
	goto b
dz:
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d6 = nW
	goto dA
dE:
	hN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = hN
	hO = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = hO
	xq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hN
	n0 = Fn2625(m, b+4624, b+4608)
	a = m.M
	if n0 != 0 {
		goto h
	}
	goto b
dD:
	hL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = hL
	hM = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = hM
	xo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hL
	nZ = Fn2625(m, b+4592, b+4576)
	a = m.M
	if nZ != 0 {
		goto h
	}
	goto b
dC:
	hJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = hJ
	hK = 4681437386826055680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = hK
	xm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = xn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = hJ
	nY = Fn2625(m, b+4560, b+4544)
	a = m.M
	if nY != 0 {
		goto ah
	}
	goto b
dB:
	hH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = hH
	hI = 4681435187802800128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = hI
	xk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = xl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hH
	nX = Fn2625(m, b+4528, b+4512)
	a = m.M
	if nX != 0 {
		goto aW
	}
	goto b
dw:
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d7 = n2
	goto dx
dy:
	hP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = hP
	hQ = 4681443983895822336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = hQ
	xs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = hP
	n3 = Fn2625(m, b+6272, b+6256)
	a = m.M
	if n3 != 0 {
		goto h
	}
	goto b
dt:
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d8 = n5
	goto du
dv:
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = hR
	hS = 4681445083407450112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = hS
	xu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = xv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = hR
	n6 = Fn2625(m, b+7152, b+7136)
	a = m.M
	if n6 != 0 {
		goto h
	}
	goto b
dr:
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d9 = n8
	goto ds
di:
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	om = 0
	on = *(*int32)(unsafe.Add(a, _consts[56]))
	oo = *(*int32)(unsafe.Add(a, _consts[150]))
	op = *(*int32)(unsafe.Add(a, uint32(on+oo+bE*24)+8))
	ed = op + 8
	ee = 0
	cq = bc
	bG = bE
	cr = ol
	goto dj
at:
	h4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = h4
	goto au
dm:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(aj+-1))))
	if ow&4 == 0 {
		h = f
		goto d
	}
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if h3 == 5 {
		h = f
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = h3
	ox = *(*int32)(unsafe.Add(a, uint32(aj+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(ox)
	goto do
dn:
	if aO&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto au
E:
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = xW
	Fn2643(m, b+9120, b+4128, 67016, 1471544)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = dB
	xX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = x0
	Fn1713(m, b+9120, b+4112, b+4096, b+4080)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dD
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = x1
	if 1 < uint64(dD+-1) {
		goto dZ
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	my = float64(0)
	if base.F64_gt(mx, my)|base.F64_lt(mx, my) == 1 {
		goto aY
	}
	h = f
	goto d
dq:
	if h5 == 0 {
		h = f
		goto d
	}
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = xS
	oB = Fn2518(m, b+4144)
	a = m.M
	if oB == 0 {
		h = f
		goto d
	}
	goto E
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cu == 72 {
		goto d0
	}
	if cu != 7 {
		goto d1
	}
	LT = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cq != base.I32_trunc_sat_f64_u(LT) {
		goto q
	}
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+6)))
	if bG != oF {
		goto q
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aj+-5)))
	LU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if oG != base.I32_trunc_sat_f64_u(LU) {
		goto q
	}
	oH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if oH != oI {
		goto q
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+-1))))
	if oJ&1 != 0 {
		goto q
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = x5
	oK = m.G0
	r = oK - 48
	m.G0 = r
	eg = *(*int32)(unsafe.Add(a, _consts[56]))
	LV = *(*float64)(unsafe.Add(a, uint32(b+4000)))
	eh = eg + base.I32_trunc_sat_f64_u(LV)
	oL = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cv = eg + oL
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+6)))
	if oM != 0 {
		goto d2
	}
	ei = cv + ak*20
	mz = *(*float64)(unsafe.Add(a, uint32(ei)+8))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(ei)+17)))
	if bn != 58 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bn
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = mz
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = bn
	h6 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = h6
	*(*int64)(unsafe.Add(a, uint32(r))) = h6
	Fn2622(m, r+32, r)
	a = m.M
	x6 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = x7
aZ:
	m.G0 = r + 48
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ya
d4:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if ia == 0 {
		h = f
		goto d
	}
	if ia != 7 {
		goto d5
	}
	LY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if base.I32_trunc_sat_f64_u(LY) == 0 {
		h = f
		goto d
	}
d5:
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if al|128 != 195 {
		goto e
	}
	LZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	j = c + base.I32_trunc_sat_f64_u(LZ)
	oU = *(*int32)(unsafe.Add(a, uint32(j)))
	switch oU + -4 {
	case 0:
		goto d6
	case 1:
		goto d7
	default:
	case 3:
		goto d8
	case 4:
		goto d9
	case 8:
		goto ea
	case 10:
		goto eb
	case 19:
		goto ec
	}
e:
	if f == 6 {
		goto ed
	}
	pu = 0
	eG = Fn2512(m, pu, 6)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, _consts[56]))
	eH = eG + pv
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(eH))) = os + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(eG)
ed:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = P
	iL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = P
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = P
	za = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = zj
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = P
	Fn869(m, b+9120, b+3488, l1, b+3472, b+3456, b+3440, b+3424, b+3408, b+3392, b+3376, b+3360)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	h = 6
	goto d
dZ:
	if dD == 0 {
		h = f
		goto d
	}
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = x3
	oE = Fn2518(m, b+4064)
	a = m.M
	if oE == 0 {
		h = f
		goto d
	}
	goto aY
F:
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = yC
	goto d4
G:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = h8
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = yv
	if base.I32_wrap_i64(h8) != 0 {
		goto ee
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = base.F64_convert_i32_u(el)
	h9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = h9
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = yw
	Fn1614(m, b+9120, b+4016, aE)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = yy
ee:
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = yA
	goto F
av:
	h7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = h7
	goto G
q:
	yp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ys
	Fn1714(m, b+9120, b+3984, b+3968)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = yu
	goto F
d1:
	if cu&-129 != 67 {
		goto q
	}
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if yi != 1 {
		goto q
	}
	yj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ym
	Fn1117(m, b+9120, b+3952, b+3936)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = yo
	goto F
d0:
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if yb != 1 {
		goto q
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.F64_gt(bx, float64(-1)) == 0 {
		goto a0
	}
	if base.F64_lt(bx, float64(4.294967296e+09)) == 0 {
		goto a0
	}
	aE = base.I32_trunc_sat_f64_u(bx)
ef:
	if 2147483646 < uint32(aE) {
		goto a1
	}
	if base.F64_ne(bx, base.F64_convert_i32_u(aE)) != 0 {
		goto a1
	}
	LX = *(*float64)(unsafe.Add(a, uint32(l4)))
	el = base.I32_trunc_sat_f64_u(LX)
	cw = c + el
	oN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if uint32(oN) <= uint32(aE) {
		goto av
	}
	oO = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if uint32(oO) <= uint32(aE) {
		goto av
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(c+oP+aE<<3)))
	if aP == 0 {
		goto av
	}
	if 18444492273895866367 < uint64(aP) {
		goto eg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aP
	goto G
d2:
	ej = ak << 3
	x8 = int64(*(*uint8)(unsafe.Add(a, uint32(cv+ak+ej&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = x8
	LW = *(*float64)(unsafe.Add(a, uint32(cv+ej+ak&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = LW
	goto aZ
d3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mz
	goto aZ
a0:
	if base.F64_gt(bx, float64(0)) != 0 {
		goto eh
	}
	ek = 0
ei:
	aE = ek
	goto ef
eh:
	ek = -1
	goto ei
a1:
	yc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = yf
	Fn1714(m, b+9120, b+4048, b+4032)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = yh
	goto F
eg:
	if aP&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto G
ej:
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = zl
	h = f
	goto d
ek:
	iJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = iJ
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = y7
	iK = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iJ
	pt = Fn2625(m, b+3520, b+3504)
	a = m.M
	if pt != 0 {
		goto ej
	}
	goto e
el:
	iH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = iH
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = y3
	iI = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = iH
	ps = Fn2625(m, b+3552, b+3536)
	a = m.M
	if ps == 0 {
		goto e
	}
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = y5
	h = f
	goto d
a2:
	et = 72
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[393])))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<1)+uint32(_consts[52]))))
	cx = eu * 12
	bH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[53])))
	pf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
	if uint32(pf) <= uint32(bH) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[53]))) = bH + ev
	pg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(pg+int32(uint32(bH)>>4)))) = uint8(et)
	a7 = bH
en:
	bI = c + a7
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	io = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = io
	ip = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = io
	ew = b + 3856
	ac = *(*float64)(unsafe.Add(a, uint32(ew)))
	iq = *(*int64)(unsafe.Add(a, uint32(ew)+8))
	ir = iq + -1
	if 3 < uint64(ir) {
		goto aw
	}
	switch base.I32_wrap_i64(ir) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto eo
	}
	is = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(is) {
		goto ep
	}
	it = is
eq:
	cb = it
a3:
	pk = 0
	pl = *(*int32)(unsafe.Add(a, _consts[56]))
	eA = pl + a7
	*(*int32)(unsafe.Add(a, uint32(eA))) = 1
	if cb == 0 {
		goto er
	}
	iv = cb
es:
	*(*int64)(unsafe.Add(a, uint32(eA+pk)+16)) = iv
	yX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = yY
	eB = b + 3840
	ad = *(*float64)(unsafe.Add(a, uint32(eB)))
	iw = *(*int64)(unsafe.Add(a, uint32(eB)+8))
	ix = iw + -1
	if 3 < uint64(ix) {
		goto ax
	}
	switch base.I32_wrap_i64(ix) {
	default:
	case 1, 2:
		goto ax
	case 3:
		goto et
	}
	iy = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(iy) {
		goto eu
	}
	iz = iy
ev:
	cc = iz
a4:
	po = *(*int32)(unsafe.Add(a, _consts[56]))
	eF = po + a7
	*(*int32)(unsafe.Add(a, uint32(eF))) = 2
	if cc == 0 {
		goto ew
	}
	iB = cc
ex:
	*(*int64)(unsafe.Add(a, uint32(eF+8)+16)) = iB
	*(*int32)(unsafe.Add(a, uint32(bI))) = 2
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = aA
	iC = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = iC
	iD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = iD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = base.F64_convert_i32_u(a7)
	iE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iE
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = yZ
	Fn798(m, b+9120, b+3824, b+3808, b+3792, b+3776)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = iG
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = E
	Fn1015(m, b+8416, b+3760, b+3744, b+3728, b+3712)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = y1
	Fn2530(m, b+3696)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	if al != 195 {
		goto ey
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	es = pc
ez:
	if es != 100 {
		goto e
	}
	im = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = im
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = yW
	in = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = im
	pe = Fn2625(m, b+3920, b+3904)
	a = m.M
	if pe == 0 {
		goto e
	}
	goto a2
d9:
	if al != 195 {
		goto eA
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	er = o9
eB:
	if er != 99 {
		goto e
	}
	ik = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = ik
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = yU
	il = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ik
	pb = Fn2625(m, b+3888, b+3872)
	a = m.M
	if pb != 0 {
		goto a2
	}
	goto e
ea:
	if al != 195 {
		goto eC
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	eq = o6
eD:
	if eq != 100 {
		goto e
	}
	ii = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = ii
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = yQ
	ij = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ii
	o8 = Fn2625(m, b+3680, b+3664)
	a = m.M
	if o8 == 0 {
		goto e
	}
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = yS
	h = f
	goto d
d7:
	if al != 195 {
		goto eE
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ep = o3
eF:
	if ep != 118 {
		goto e
	}
	ig = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ig
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = yM
	ih = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ig
	o5 = Fn2625(m, b+3648, b+3632)
	a = m.M
	if o5 == 0 {
		goto e
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = yO
	h = f
	goto d
eb:
	if al != 195 {
		goto eG
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	eo = o0
eH:
	if eo != 100 {
		goto e
	}
	id = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = id
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = yI
	ie = 4681132272349347840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = id
	o2 = Fn2625(m, b+3616, b+3600)
	a = m.M
	if o2 == 0 {
		goto e
	}
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = yK
	h = f
	goto d
d8:
	if al != 195 {
		goto eI
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	en = oX
eJ:
	if en != 99 {
		goto e
	}
	ib = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = ib
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = yE
	ic = 4681205389872594944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ib
	oZ = Fn2625(m, b+3584, b+3568)
	a = m.M
	if oZ == 0 {
		goto e
	}
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = yG
	h = f
	goto d
d6:
	if al != 195 {
		goto eK
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	em = oV
eL:
	switch em&65535 + -110 {
	case 0:
		goto ek
	default:
		goto e
	case 6:
		goto el
	}
eK:
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	em = oW
	goto eL
eI:
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	en = oY
	goto eJ
eG:
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	eo = o1
	goto eH
eE:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ep = o4
	goto eF
eC:
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	eq = o7
	goto eD
eA:
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	er = pa
	goto eB
ey:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	es = pd
	goto ez
em:
	ph = Fn2534(m, ev, et)
	a = m.M
	a7 = ph
	goto en
aw:
	cb = iq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto a3
eo:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto eM
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto aw
	}
eM:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto a5
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto a5
	}
	ez = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
eN:
	cb = base.I64_extend_i32_u(ez) | -2212217395085312
	goto a3
ep:
	it = 9221120237041090560
	goto eq
a5:
	pi = 0
	ex = Fn2512(m, pi, 4)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, _consts[56]))
	cy = ex + pj
	iu = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = iu
	*(*int32)(unsafe.Add(a, uint32(cy))) = base.F64_lt(ac, float64(0))
	if uint64(iu) < 4294967296 {
		goto eO
	}
	ey = 2
eP:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ey
	ez = ex
	goto eN
eO:
	ey = 1
	goto eP
er:
	iv = -2243003720663040
	goto es
ax:
	cc = iw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto a4
et:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto eQ
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto ax
	}
eQ:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto a6
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto a6
	}
	eE = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
eR:
	cc = base.I64_extend_i32_u(eE) | -2212217395085312
	goto a4
eu:
	iz = 9221120237041090560
	goto ev
a6:
	pm = 0
	eC = Fn2512(m, pm, 4)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, _consts[56]))
	cz = eC + pn
	iA = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(cz))) = base.F64_lt(ad, float64(0))
	if uint64(iA) < 4294967296 {
		goto eS
	}
	eD = 2
eT:
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eD
	eE = eC
	goto eR
eS:
	eD = 1
	goto eT
ew:
	iB = -2243003720663040
	goto ex
c9:
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = zO
	Fn1721(m, b+9120, b+4464)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = zQ
	goto da
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = dY
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1968)))
	mB = *(*float64)(unsafe.Add(a, uint32(bJ)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.I64_extend_i32_u(cA)
	if cA != 72 {
		goto eU
	}
	if base.F64_gt(a6, float64(-1)) == 0 {
		goto a7
	}
	if base.F64_lt(a6, float64(4.294967296e+09)) == 0 {
		goto a7
	}
	aF = base.I32_trunc_sat_f64_u(a6)
eV:
	if 2147483646 < uint32(aF) {
		goto a8
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(aF)) != 0 {
		goto a8
	}
	eK = base.I32_trunc_sat_f64_u(mB)
	cB = c + eK
	pI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(pI) <= uint32(aF) {
		goto ay
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if uint32(pJ) <= uint32(aF) {
		goto ay
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(c+pK+aF<<3)))
	if aQ == 0 {
		goto ay
	}
	if 18444492273895866367 < uint64(aQ) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aQ
az:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = i3
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Ae
	if base.I32_wrap_i64(i3) != 0 {
		goto eX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = base.F64_convert_i32_u(eK)
	i4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i4
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = Af
	Fn1614(m, b+9120, b+4320, aF)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Ah
eX:
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Aj
aA:
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = An
	Fn289(m, b+9120, l1, b+4304, b+4288)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Ap
	L2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	mC = base.F64_add(L2, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = mC
	a6 = mC
	goto c8
db:
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = zV
	pG = Fn2637(m, b+4448, b+4432)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	if pG != -1 {
		goto dc
	}
	goto aX
ay:
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = i2
	goto az
eU:
	if cA&127 != 67 {
		goto eY
	}
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = z5
	Fn1117(m, b+9120, b+4384, b+4368)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = z7
	goto aA
a7:
	if base.F64_gt(a6, float64(0)) != 0 {
		goto eZ
	}
	eJ = 0
e0:
	aF = eJ
	goto eV
eZ:
	eJ = -1
	goto e0
a8:
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = zZ
	Fn1714(m, b+9120, b+4352, b+4336)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = z1
	goto aA
eW:
	if aQ&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aQ)), float64(2.251799813685248e+15))
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto az
eY:
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Ab
	Fn1714(m, b+9120, b+4416, b+4400)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Ad
	goto aA
cY:
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(eM))))
	p6 = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[56]))
	p8 = *(*int32)(unsafe.Add(a, _consts[150]))
	p9 = *(*int32)(unsafe.Add(a, uint32(p7+p8+bK*24)+8))
	eO = p9 + 8
	eP = 0
	cC = bd
	bM = bK
	cD = p5
	goto cZ
e1:
	Fn2532(m, 42, 67560)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = jm
	goto ar
c1:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(am+-1))))
	if qg&4 == 0 {
		F = z
		goto k
	}
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	if jl == 5 {
		F = z
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = jl
	qh = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(qh)
	goto c3
c2:
	if aR&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto ar
D:
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = AW
	Fn2643(m, b+9120, b+5936, 67016, 1471976)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = dE
	AX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = A0
	Fn1713(m, b+9120, b+5920, b+5904, b+5888)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dG
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = A1
	if 1 < uint64(dG+-1) {
		goto e2
	}
	mF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	mG = float64(0)
	if base.F64_gt(mF, mG)|base.F64_lt(mF, mG) == 1 {
		goto a9
	}
	F = z
	goto k
c5:
	if jn == 0 {
		F = z
		goto k
	}
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = AS
	ql = Fn2518(m, b+5952)
	a = m.M
	if ql == 0 {
		F = z
		goto k
	}
	goto D
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cG == 72 {
		goto e3
	}
	if cG != 7 {
		goto e4
	}
	Ma = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cC != base.I32_trunc_sat_f64_u(Ma) {
		goto r
	}
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if bM != qp {
		goto r
	}
	qq = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	Mb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if qq != base.I32_trunc_sat_f64_u(Mb) {
		goto r
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if qr != qs {
		goto r
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(am+-1))))
	if qt&1 != 0 {
		goto r
	}
	A4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = A5
	qu = m.G0
	s = qu - 48
	m.G0 = s
	eR = *(*int32)(unsafe.Add(a, _consts[56]))
	Mc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	eS = eR + base.I32_trunc_sat_f64_u(Mc)
	qv = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cH = eR + qv
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(eS)+6)))
	if qw != 0 {
		goto e5
	}
	eT = cH + an*20
	mH = *(*float64)(unsafe.Add(a, uint32(eT)+8))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(eT)+17)))
	if bo != 58 {
		goto e6
	}
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bo
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = mH
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = bo
	jo = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = jo
	*(*int64)(unsafe.Add(a, uint32(s))) = jo
	Fn2622(m, s+32, s)
	a = m.M
	A6 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = A7
ba:
	m.G0 = s + 48
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Ba
e7:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bp
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = BD
	if bp == 0 {
		F = z
		goto k
	}
	if bp != 7 {
		goto e8
	}
	Mf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.I32_trunc_sat_f64_u(Mf) == 0 {
		F = z
		goto k
	}
e8:
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = BF
	qE = Fn2624(m, b+5728, 94352, 8)
	a = m.M
	if qE == 0 {
		goto e9
	}
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = BG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dH
	BH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = BI
	if 1 < uint64(dH+-1) {
		goto fa
	}
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mJ = float64(0)
	if base.F64_gt(mI, mJ)|base.F64_lt(mI, mJ) == 1 {
		goto bb
	}
aB:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dI
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = BT
	if 1 < uint64(dI+-1) {
		goto fb
	}
	mK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	mL = float64(0)
	if base.F64_gt(mK, mL)|base.F64_lt(mK, mL) == 1 {
		goto bc
	}
aC:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if qN == 0 {
		goto e1
	}
	BW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = BZ
	Fn1562(m, b+9664, b+5648, 94352, b+5632, 1202696, 1)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	F = z
	goto k
e2:
	if dG == 0 {
		F = z
		goto k
	}
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = A3
	qo = Fn2518(m, b+5872)
	a = m.M
	if qo == 0 {
		F = z
		goto k
	}
	goto a9
H:
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = BC
	goto e7
I:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = jq
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Bv
	if base.I32_wrap_i64(jq) != 0 {
		goto fc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = base.F64_convert_i32_u(eW)
	jr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = jr
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = Bw
	Fn1614(m, b+9120, b+5824, aG)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = By
fc:
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = BA
	goto H
aD:
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = jp
	goto I
r:
	Bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = Bs
	Fn1714(m, b+9120, b+5792, b+5776)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Bu
	goto H
e4:
	if cG&-129 != 67 {
		goto r
	}
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if Bi != 1 {
		goto r
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = Bm
	Fn1117(m, b+9120, b+5760, b+5744)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Bo
	goto H
e3:
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if Bb != 1 {
		goto r
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if base.F64_gt(by, float64(-1)) == 0 {
		goto bd
	}
	if base.F64_lt(by, float64(4.294967296e+09)) == 0 {
		goto bd
	}
	aG = base.I32_trunc_sat_f64_u(by)
fd:
	if 2147483646 < uint32(aG) {
		goto be
	}
	if base.F64_ne(by, base.F64_convert_i32_u(aG)) != 0 {
		goto be
	}
	Me = *(*float64)(unsafe.Add(a, uint32(l4)))
	eW = base.I32_trunc_sat_f64_u(Me)
	cI = c + eW
	qx = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(qx) <= uint32(aG) {
		goto aD
	}
	qy = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(qy) <= uint32(aG) {
		goto aD
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(c+qz+aG<<3)))
	if aS == 0 {
		goto aD
	}
	if 18444492273895866367 < uint64(aS) {
		goto fe
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aS
	goto I
e5:
	eU = an << 3
	A8 = int64(*(*uint8)(unsafe.Add(a, uint32(cH+an+eU&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = A8
	Md = *(*float64)(unsafe.Add(a, uint32(cH+eU+an&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Md
	goto ba
e6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mH
	goto ba
bd:
	if base.F64_gt(by, float64(0)) != 0 {
		goto ff
	}
	eV = 0
fg:
	aG = eV
	goto fd
ff:
	eV = -1
	goto fg
be:
	Bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = Bf
	Fn1714(m, b+9120, b+5856, b+5840)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Bh
	goto H
fe:
	if aS&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aS)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto I
e9:
	if z == 6 {
		goto fh
	}
	qP = 0
	e1 = Fn2512(m, qP, 6)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, _consts[56]))
	e2 = e1 + qQ
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e2))) = qc + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(e1)
fh:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Q
	jw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Q
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = B1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = Q
	B2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = Q
	Fn869(m, b+9120, b+5616, l1, b+5600, b+5584, b+5568, b+5552, b+5536, b+5520, b+5504, b+5488)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	F = 6
	goto k
bb:
	eX = base.I32_wrap_i64(bp)
	if eX != 33 {
		goto fi
	}
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = BM
	qG = 0
	qH = m.G0
	e = qH - 48
	m.G0 = e
	eY = *(*int32)(unsafe.Add(a, _consts[56]))
	Mg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	cJ = eY + base.I32_trunc_sat_f64_u(Mg)
	qI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if qI == qG {
		goto fj
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if qJ != 0 {
		goto fk
	}
fj:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = js
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = js
J:
	ju = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ju
	BN = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = BN
	eZ = base.I32_wrap_i64(ju)
	if eZ == 33 {
		goto fl
	}
	if eZ != 6 {
		goto fm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = 4665034322607079424
bf:
	m.G0 = e + 48
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = BR
	qL = Fn2624(m, b+5680, 7560, 8)
	a = m.M
	e0 = base.B2i32(qL == 0)
fn:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(e0)
	jv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = jv
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = BS
	goto aB
fa:
	if dH == 0 {
		goto aB
	}
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = BK
	qF = Fn2518(m, b+5712)
	a = m.M
	if qF == 0 {
		goto aB
	}
	goto bb
fi:
	e0 = base.B2i32(eX != 6)
	goto fn
fk:
	qK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aT = *(*int64)(unsafe.Add(a, uint32(eY+qK)))
	if aT == 0 {
		jt = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = jt
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = jt
		goto J
	}
	if !(18444492273895866367 < uint64(aT)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aT
		goto J
	}
	if aT&4398046511104 != 0 {
		Fn2513(m, e+32, aT)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(aT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aT))
	goto J
fm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = 4665051914793123840
	goto bf
fl:
	BO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = BP
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = 195
	Mh = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Mh))
	goto bf
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 2
	if base.I32_wrap_i64(bp) != 5 {
		goto fo
	}
	mM = float64(0)
fp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = mM
	goto aC
fb:
	if dI == 0 {
		goto aC
	}
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = BV
	qM = Fn2518(m, b+5664)
	a = m.M
	if qM == 0 {
		goto aC
	}
	goto bc
fo:
	mM = float64(1)
	goto fp
cO:
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	q4 = 0
	q5 = *(*int32)(unsafe.Add(a, _consts[56]))
	q6 = *(*int32)(unsafe.Add(a, _consts[150]))
	q7 = *(*int32)(unsafe.Add(a, uint32(q5+q6+bN*24)+8))
	e7 = q7 + 8
	e8 = 0
	cK = be
	bP = bN
	cL = q3
	goto cP
an:
	jE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = jE
	goto ao
cS:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
	if re&4 == 0 {
		k = i
		goto f
	}
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if jD == 5 {
		k = i
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = jD
	rf = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(rf)
	goto cU
cT:
	if aU&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aU)), float64(2.251799813685248e+15))
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aU))
	goto ao
C:
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = Cy
	Fn2643(m, b+9120, b+6976, 67016, 1471904)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = dK
	Cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = CC
	Fn1713(m, b+9120, b+6960, b+6944, b+6928)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dM
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = CD
	if 1 < uint64(dM+-1) {
		goto fq
	}
	mP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	mQ = float64(0)
	if base.F64_gt(mP, mQ)|base.F64_lt(mP, mQ) == 1 {
		goto bg
	}
	k = i
	goto f
cW:
	if jF == 0 {
		k = i
		goto f
	}
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = Cu
	rj = Fn2518(m, b+6992)
	a = m.M
	if rj == 0 {
		k = i
		goto f
	}
	goto C
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cO == 72 {
		goto fr
	}
	if cO != 7 {
		goto fs
	}
	Mk = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cK != base.I32_trunc_sat_f64_u(Mk) {
		goto s
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+6)))
	if bP != rn {
		goto s
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	Ml = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if ro != base.I32_trunc_sat_f64_u(Ml) {
		goto s
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if rp != rq {
		goto s
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
	if rr&1 != 0 {
		goto s
	}
	CG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = CH
	rs = m.G0
	t = rs - 48
	m.G0 = t
	fa = *(*int32)(unsafe.Add(a, _consts[56]))
	Mm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	fb = fa + base.I32_trunc_sat_f64_u(Mm)
	rt = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cP = fa + rt
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(fb)+6)))
	if ru != 0 {
		goto ft
	}
	fc = cP + ap*20
	mR = *(*float64)(unsafe.Add(a, uint32(fc)+8))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(fc)+17)))
	if bq != 58 {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bq
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = mR
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = bq
	jG = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = jG
	*(*int64)(unsafe.Add(a, uint32(t))) = jG
	Fn2622(m, t+32, t)
	a = m.M
	CI = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = CJ
bh:
	m.G0 = t + 48
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = CM
fv:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = br
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = Df
	if br == 0 {
		k = i
		goto f
	}
	Mp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	fg = base.I32_trunc_sat_f64_u(Mp)
	rC = base.B2i32(br != 7)
	if br != 7 {
		goto fw
	}
	if fg == 0 {
		k = i
		goto f
	}
fw:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if bf|128 != 195 {
		goto o
	}
	Mq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	Z = c + base.I32_trunc_sat_f64_u(Mq)
	rD = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch rD + -5 {
	case 0:
		goto fx
	default:
	case 3:
		goto fy
	case 7:
		goto fz
	case 18:
		goto fA
	}
o:
	if i == 6 {
		goto fB
	}
	r0 = 0
	fs = Fn2512(m, r0, 6)
	a = m.M
	r1 = *(*int32)(unsafe.Add(a, _consts[56]))
	ft = fs + r1
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ft))) = ra + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(fs)
fB:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = R
	j5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = R
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = Dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = R
	Dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = DF
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = DI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = R
	Fn869(m, b+9120, b+6480, l1, b+6464, b+6448, b+6432, b+6416, b+6400, b+6384, b+6368, b+6352)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	k = 6
	goto f
fq:
	if dM == 0 {
		k = i
		goto f
	}
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = CF
	rm = Fn2518(m, b+6912)
	a = m.M
	if rm == 0 {
		k = i
		goto f
	}
	goto bg
K:
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = De
	goto fv
L:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = jI
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = C7
	if base.I32_wrap_i64(jI) != 0 {
		goto fC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = base.F64_convert_i32_u(ff)
	jJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jJ
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C8
	Fn1614(m, b+9120, b+6864, aH)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Da
fC:
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Dc
	goto K
aE:
	jH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = jH
	goto L
s:
	C1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = C4
	Fn1714(m, b+9120, b+6832, b+6816)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = C6
	goto K
fs:
	if cO&-129 != 67 {
		goto s
	}
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if CU != 1 {
		goto s
	}
	CV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = CY
	Fn1117(m, b+9120, b+6800, b+6784)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = C0
	goto K
fr:
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if CN != 1 {
		goto s
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if base.F64_gt(bz, float64(-1)) == 0 {
		goto bi
	}
	if base.F64_lt(bz, float64(4.294967296e+09)) == 0 {
		goto bi
	}
	aH = base.I32_trunc_sat_f64_u(bz)
fD:
	if 2147483646 < uint32(aH) {
		goto bj
	}
	if base.F64_ne(bz, base.F64_convert_i32_u(aH)) != 0 {
		goto bj
	}
	Mo = *(*float64)(unsafe.Add(a, uint32(l4)))
	ff = base.I32_trunc_sat_f64_u(Mo)
	cQ = c + ff
	rv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(rv) <= uint32(aH) {
		goto aE
	}
	rw = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if uint32(rw) <= uint32(aH) {
		goto aE
	}
	rx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aV = *(*int64)(unsafe.Add(a, uint32(c+rx+aH<<3)))
	if aV == 0 {
		goto aE
	}
	if 18444492273895866367 < uint64(aV) {
		goto fE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aV
	goto L
ft:
	fd = ap << 3
	CK = int64(*(*uint8)(unsafe.Add(a, uint32(cP+ap+fd&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = CK
	Mn = *(*float64)(unsafe.Add(a, uint32(cP+fd+ap&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Mn
	goto bh
fu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mR
	goto bh
bi:
	if base.F64_gt(bz, float64(0)) != 0 {
		goto fF
	}
	fe = 0
fG:
	aH = fe
	goto fD
fF:
	fe = -1
	goto fG
bj:
	CO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = CR
	Fn1714(m, b+9120, b+6896, b+6880)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = CT
	goto K
fE:
	if aV&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aV)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aV))
	goto L
fA:
	if bf != 195 {
		goto fH
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	fk = rN
fI:
	if fk != 100 {
		goto o
	}
	jQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = jQ
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Dt
	jR = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = jQ
	rP = Fn2625(m, b+6768, b+6752)
	a = m.M
	if rP == 0 {
		goto o
	}
	if br != 7 {
		goto fJ
	}
	if fg == 0 {
		k = i
		goto f
	}
fJ:
	fl = 72
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[393])))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(fm<<1)+uint32(_consts[52]))))
	cR = fm * 12
	bQ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	rQ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[54])))
	if uint32(rQ) <= uint32(bQ) {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53]))) = bQ + fn
	rR = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(rR+int32(uint32(bQ)>>4)))) = uint8(fl)
	bg = bQ
fL:
	bR = c + bg
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bg + 16
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	jS = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = jS
	jT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = jS
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	jV = jU + -1
	if 3 < uint64(jV) {
		goto aF
	}
	switch base.I32_wrap_i64(jV) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto fM
	}
	jW = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(jW) {
		goto fN
	}
	jX = jW
fO:
	ce = jX
bk:
	rV = 0
	rW = *(*int32)(unsafe.Add(a, _consts[56]))
	fr = rW + bg
	*(*int32)(unsafe.Add(a, uint32(fr))) = 1
	if ce == 0 {
		goto fP
	}
	jZ = ce
fQ:
	*(*int64)(unsafe.Add(a, uint32(fr+rV)+16)) = jZ
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = aB
	j0 = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = j0
	j1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = j1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = base.F64_convert_i32_u(bg)
	j2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = j2
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Du
	Fn798(m, b+9120, b+6720, b+6704, b+6688, b+6672)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = j4
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = G
	Fn1015(m, b+7968, b+6656, b+6640, b+6624, b+6608)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = Dw
	Fn2530(m, b+6592)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	if bf != 195 {
		goto fR
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	fj = rK
fS:
	if fj != 99 {
		goto o
	}
	jO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = jO
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = Dp
	jP = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = jO
	rM = Fn2625(m, b+6576, b+6560)
	a = m.M
	if rM == 0 {
		goto o
	}
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Dr
	k = i
	goto f
fz:
	if bf != 195 {
		goto fT
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	fi = rH
fU:
	if fi != 100 {
		goto o
	}
	jM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = jM
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = Dl
	jN = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = jM
	rJ = Fn2625(m, b+6544, b+6528)
	a = m.M
	if rJ == 0 {
		goto o
	}
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Dn
	k = i
	goto f
fx:
	if bf != 195 {
		goto fV
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	fh = rE
fW:
	if fh != 118 {
		goto o
	}
	jK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = jK
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = Dh
	jL = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = jK
	rG = Fn2625(m, b+6512, b+6496)
	a = m.M
	if rG == 0 {
		goto o
	}
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Dj
	k = i
	goto f
fV:
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	fh = rF
	goto fW
fT:
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	fi = rI
	goto fU
fR:
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	fj = rL
	goto fS
fH:
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	fk = rO
	goto fI
fK:
	rS = Fn2534(m, fn, fl)
	a = m.M
	bg = rS
	goto fL
aF:
	ce = jU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto bk
fM:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto fX
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto aF
	}
fX:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto bl
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto bl
	}
	fq = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
fY:
	ce = base.I64_extend_i32_u(fq) | -2212217395085312
	goto bk
fN:
	jX = 9221120237041090560
	goto fO
bl:
	rT = 0
	fo = Fn2512(m, rT, 4)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, _consts[56]))
	cS = fo + rU
	jY = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(cS))) = base.F64_lt(ae, float64(0))
	if uint64(jY) < 4294967296 {
		goto fZ
	}
	fp = 2
f0:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = fp
	fq = fo
	goto fY
fZ:
	fp = 1
	goto f0
fP:
	jZ = -2243003720663040
	goto fQ
cA:
	se = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	sf = 0
	sg = *(*int32)(unsafe.Add(a, _consts[56]))
	sh = *(*int32)(unsafe.Add(a, _consts[150]))
	si = *(*int32)(unsafe.Add(a, uint32(sg+sh+bS*24)+8))
	fy = si + 8
	fz = 0
	cT = bh
	bU = bS
	cU = se
	goto cB
ak:
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = kd
	goto al
cE:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	if sp&4 == 0 {
		A = l
		goto i
	}
	kc = int64(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if kc == 5 {
		A = l
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = kc
	sq = *(*int32)(unsafe.Add(a, uint32(aq+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(sq)
	goto cG
cF:
	if aW&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aW)), float64(2.251799813685248e+15))
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aW))
	goto al
B:
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Ef
	Fn2643(m, b+9120, b+5264, 67016, 1471832)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = dO
	Eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = Ej
	Fn1713(m, b+9120, b+5248, b+5232, b+5216)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dQ
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Ek
	if 1 < uint64(dQ+-1) {
		goto f1
	}
	mU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	mV = float64(0)
	if base.F64_gt(mU, mV)|base.F64_lt(mU, mV) == 1 {
		goto bm
	}
	A = l
	goto i
cI:
	if ke == 0 {
		A = l
		goto i
	}
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = D9
	su = Fn2518(m, b+5280)
	a = m.M
	if su == 0 {
		A = l
		goto i
	}
	goto B
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cX == 72 {
		goto f2
	}
	if cX != 7 {
		goto f3
	}
	Mt = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cT != base.I32_trunc_sat_f64_u(Mt) {
		goto t
	}
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if bU != sy {
		goto t
	}
	sz = *(*int32)(unsafe.Add(a, uint32(aq+-5)))
	Mu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if sz != base.I32_trunc_sat_f64_u(Mu) {
		goto t
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if sA != sB {
		goto t
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	if sC&1 != 0 {
		goto t
	}
	En = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = Eo
	sD = m.G0
	u = sD - 48
	m.G0 = u
	fB = *(*int32)(unsafe.Add(a, _consts[56]))
	Mv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	fC = fB + base.I32_trunc_sat_f64_u(Mv)
	sE = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	cY = fB + sE
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+6)))
	if sF != 0 {
		goto f4
	}
	fD = cY + ar*20
	mW = *(*float64)(unsafe.Add(a, uint32(fD)+8))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(fD)+17)))
	if bs != 58 {
		goto f5
	}
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bs
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = mW
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = bs
	kf = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kf
	*(*int64)(unsafe.Add(a, uint32(u))) = kf
	Fn2622(m, u+32, u)
	a = m.M
	Ep = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Eq
bn:
	m.G0 = u + 48
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Et
f6:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = dR
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = EW
	if dR == 0 {
		A = l
		goto i
	}
	if dR != 7 {
		goto f7
	}
	My = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if base.I32_trunc_sat_f64_u(My) == 0 {
		A = l
		goto i
	}
f7:
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = EY
	sN = Fn2624(m, b+5056, 4392, 5)
	a = m.M
	if sN != 0 {
		goto f8
	}
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = E0
	sO = Fn2624(m, b+5040, 93024, 12)
	a = m.M
	if sO != 0 {
		goto f9
	}
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = E2
	sP = Fn2624(m, b+5024, 92168, 8)
	a = m.M
	if sP == 0 {
		goto ga
	}
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = E4
ga:
	if l == 6 {
		goto gb
	}
	sQ = 0
	fH = Fn2512(m, sQ, 6)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, _consts[56]))
	fI = fH + sR
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(fI))) = sl + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(fH)
gb:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = S
	kj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = S
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = E6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = S
	E7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = Fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = S
	Fn869(m, b+9120, b+5008, l1, b+4992, b+4976, b+4960, b+4944, b+4928, b+4912, b+4896, b+4880)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	A = 6
	goto i
f1:
	if dQ == 0 {
		A = l
		goto i
	}
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = Em
	sx = Fn2518(m, b+5200)
	a = m.M
	if sx == 0 {
		A = l
		goto i
	}
	goto bm
M:
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = EV
	goto f6
N:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = kh
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = EO
	if base.I32_wrap_i64(kh) != 0 {
		goto gc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = base.F64_convert_i32_u(fG)
	ki = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = ki
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = EP
	Fn1614(m, b+9120, b+5152, aI)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = ER
gc:
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ET
	goto M
aG:
	kg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = kg
	goto N
t:
	EI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = EL
	Fn1714(m, b+9120, b+5120, b+5104)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = EN
	goto M
f3:
	if cX&-129 != 67 {
		goto t
	}
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if EB != 1 {
		goto t
	}
	EC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = EF
	Fn1117(m, b+9120, b+5088, b+5072)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = EH
	goto M
f2:
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if Eu != 1 {
		goto t
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if base.F64_gt(bA, float64(-1)) == 0 {
		goto bo
	}
	if base.F64_lt(bA, float64(4.294967296e+09)) == 0 {
		goto bo
	}
	aI = base.I32_trunc_sat_f64_u(bA)
gd:
	if 2147483646 < uint32(aI) {
		goto bp
	}
	if base.F64_ne(bA, base.F64_convert_i32_u(aI)) != 0 {
		goto bp
	}
	Mx = *(*float64)(unsafe.Add(a, uint32(l4)))
	fG = base.I32_trunc_sat_f64_u(Mx)
	cZ = c + fG
	sG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if uint32(sG) <= uint32(aI) {
		goto aG
	}
	sH = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if uint32(sH) <= uint32(aI) {
		goto aG
	}
	sI = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aX = *(*int64)(unsafe.Add(a, uint32(c+sI+aI<<3)))
	if aX == 0 {
		goto aG
	}
	if 18444492273895866367 < uint64(aX) {
		goto ge
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aX
	goto N
f4:
	fE = ar << 3
	Er = int64(*(*uint8)(unsafe.Add(a, uint32(cY+ar+fE&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Er
	Mw = *(*float64)(unsafe.Add(a, uint32(cY+fE+ar&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Mw
	goto bn
f5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mW
	goto bn
bo:
	if base.F64_gt(bA, float64(0)) != 0 {
		goto gf
	}
	fF = 0
gg:
	aI = fF
	goto gd
gf:
	fF = -1
	goto gg
bp:
	Ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = Ey
	Fn1714(m, b+9120, b+5184, b+5168)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = EA
	goto M
ge:
	if aX&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aX)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aX))
	goto N
f9:
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Fk
	A = l
	goto i
f8:
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Fi
	A = l
	goto i
cJ:
	if base.B2i32(kk == 0) != 0 {
		c0 = 0
		goto aT
	}
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = Fs
	sT = Fn2518(m, b+4864)
	a = m.M
	c0 = sT
	goto aT
cK:
	Fn2532(m, 42, 67560)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ko = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ko != 0 {
		goto gh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 0
	goto c
cM:
	if base.B2i32(km == 0) != 0 {
		c1 = 0
		goto aV
	}
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = Fy
	sW = Fn2518(m, b+4816)
	a = m.M
	c1 = sW
	goto aV
gh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	MA = *(*float64)(unsafe.Add(a, uint32(l4)))
	fK = base.B2i32(ko != 7) | base.B2i32(base.I32_trunc_sat_f64_u(MA) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(fK)
	if fK != 1 {
		goto c
	}
	FE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = FF
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if 1 < uint64(kp+-1) {
		goto gi
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	m2 = float64(0)
	c2 = base.F64_gt(m1, m2) | base.F64_lt(m1, m2)
bq:
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_s(c2)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = ch
	kq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = kq
	FI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	FJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = FK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = ch
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = FL
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = FM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = FJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = FI
	Fn167(m, b+9120, l1, b+4720, b+4704, b+4688, b+4672)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = FO
	goto c
gi:
	if base.B2i32(kp == 0) != 0 {
		c2 = 0
		goto bq
	}
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = FH
	sY = Fn2518(m, b+4736)
	a = m.M
	c2 = sY
	goto bq
cs:
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(fM))))
	tc = 0
	td = *(*int32)(unsafe.Add(a, _consts[56]))
	te = *(*int32)(unsafe.Add(a, _consts[150]))
	tf = *(*int32)(unsafe.Add(a, uint32(td+te+bV*24)+8))
	fO = tf + 8
	fP = 0
	c3 = bi
	bX = bV
	c4 = tb
	goto ct
br:
	f9 = 72
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[393])))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(ga<<1)+uint32(_consts[52]))))
	da = ga * 12
	bY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[53])))
	uc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[54])))
	if uint32(uc) <= uint32(bY) {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[53]))) = bY + gb
	ud = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(ud+int32(uint32(bY)>>4)))) = uint8(f9)
	a8 = bY
gk:
	bZ = c + a8
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = a8 + 16
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	k2 = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = k2
	k3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k2
	gc = b + 1616
	af = *(*float64)(unsafe.Add(a, uint32(gc)))
	k4 = *(*int64)(unsafe.Add(a, uint32(gc)+8))
	k5 = k4 + -1
	if 3 < uint64(k5) {
		goto aH
	}
	switch base.I32_wrap_i64(k5) {
	default:
	case 1, 2:
		goto aH
	case 3:
		goto gl
	}
	k6 = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(k6) {
		goto gm
	}
	k7 = k6
gn:
	ci = k7
bs:
	uh = 0
	ui = *(*int32)(unsafe.Add(a, _consts[56]))
	gg = ui + a8
	*(*int32)(unsafe.Add(a, uint32(gg))) = 1
	if ci == 0 {
		goto gp
	}
	k9 = ci
gq:
	*(*int64)(unsafe.Add(a, uint32(gg+uh)+16)) = k9
	HM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = HM
	HN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = HN
	gh = b + 1600
	ag = *(*float64)(unsafe.Add(a, uint32(gh)))
	la = *(*int64)(unsafe.Add(a, uint32(gh)+8))
	lb = la + -1
	if 3 < uint64(lb) {
		goto aI
	}
	switch base.I32_wrap_i64(lb) {
	default:
	case 1, 2:
		goto aI
	case 3:
		goto gr
	}
	lc = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(lc) {
		goto gs
	}
	ld = lc
gt:
	cj = ld
bt:
	ul = *(*int32)(unsafe.Add(a, _consts[56]))
	gl = ul + a8
	*(*int32)(unsafe.Add(a, uint32(gl))) = 2
	if cj == 0 {
		goto gu
	}
	lf = cj
gv:
	*(*int64)(unsafe.Add(a, uint32(gl+8)+16)) = lf
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 2
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = aC
	lg = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = lg
	lh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = lh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = base.F64_convert_i32_u(a8)
	li = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = li
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = li
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = HO
	Fn798(m, b+9120, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = lk
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = H
	Fn1015(m, b+8912, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = HQ
	Fn2530(m, b+1456)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	c5 = c + fP
	fQ = c + c3
	th = 0
	ti = *(*int32)(unsafe.Add(a, _consts[60]))
	m4 = float64(0)
	as = fO + c + 9
	at = th
	c6 = c
	n = 0
	B = m4
	C = m4
gw:
	if bX != 65536 {
		goto gx
	}
	tj = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(tj) <= uint32(at) {
		goto aJ
	}
	tk = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if uint32(tk) <= uint32(at) {
		goto aJ
	}
	tl = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aY = *(*int64)(unsafe.Add(a, uint32(c6+tl)))
	if aY == 0 {
		goto aJ
	}
	if 18444492273895866367 < uint64(aY) {
		goto gy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aY
aK:
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = FZ
gz:
	to = int32(*(*uint16)(unsafe.Add(a, uint32(fQ)+6)))
	if bX == to {
		goto O
	}
	if ky != 7 {
		goto gA
	}
	tp = *(*int32)(unsafe.Add(a, _consts[153]))
	if tp == tg {
		goto O
	}
gA:
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = F3
	Fn1554(m, b+9088, b+1936, b+1920)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	if 1 < uint64(kB+-1) {
		goto gB
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[689])))
	m6 = float64(0)
	if base.F64_gt(m5, m6)|base.F64_lt(m5, m6) == 1 {
		goto O
	}
	o = n
	p = B
	q = C
j:
	f4 = at + 1
	if c4 != f4 {
		as = as + 12
		at = f4
		c6 = c6 + 8
		n = o
		B = p
		C = q
		goto gw
	}
	dT = o
	cp = p
	na = q
	goto cv
aJ:
	kA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = kA
	goto aK
gx:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(as+-1))))
	if tm&4 == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	kz = int64(*(*uint8)(unsafe.Add(a, uint32(as))))
	if kz == 5 {
		o = n
		p = B
		q = C
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = kz
	tn = *(*int32)(unsafe.Add(a, uint32(as+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(tn)
	goto gz
gy:
	if aY&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aY)), float64(2.251799813685248e+15))
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(aY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aY))
	goto aK
O:
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = F6
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Gb
	Fn2643(m, b+9760, b+1888, 67016, 1471472)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kD
	Gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Gf
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Gd
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Gc
	Fn1713(m, b+9808, b+1872, b+1856, b+1840)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if 1 < uint64(kE+-1) {
		goto gC
	}
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	m8 = float64(0)
	if base.F64_gt(m7, m8)|base.F64_lt(m7, m8) == 1 {
		goto bu
	}
	o = n
	p = B
	q = C
	goto j
gB:
	if kB == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = F5
	tr = Fn2518(m, b+1904)
	a = m.M
	if tr == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	goto O
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c7 == 72 {
		goto gD
	}
	if c7 != 7 {
		goto gE
	}
	MD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if c3 != base.I32_trunc_sat_f64_u(MD) {
		goto u
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(fQ)+6)))
	if bX != tv {
		goto u
	}
	tw = *(*int32)(unsafe.Add(a, uint32(as+-5)))
	ME = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if tw != base.I32_trunc_sat_f64_u(ME) {
		goto u
	}
	tx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if tx != ty {
		goto u
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(as+-1))))
	if tz&1 != 0 {
		goto u
	}
	Gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Gj
	tA = m.G0
	v = tA - 48
	m.G0 = v
	fR = *(*int32)(unsafe.Add(a, _consts[56]))
	MF = *(*float64)(unsafe.Add(a, uint32(b+1760)))
	fS = fR + base.I32_trunc_sat_f64_u(MF)
	tB = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	c8 = fR + tB
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(fS)+6)))
	if tC != 0 {
		goto gF
	}
	fT = c8 + at*20
	m9 = *(*float64)(unsafe.Add(a, uint32(fT)+8))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(fT)+17)))
	if bt != 58 {
		goto gG
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bt
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = m9
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = bt
	kF = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = kF
	*(*int64)(unsafe.Add(a, uint32(v))) = kF
	Fn2622(m, v+32, v)
	a = m.M
	Gk = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Gl
bv:
	m.G0 = v + 48
gH:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dS
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = GO
	if dS == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	if dS != 7 {
		goto gI
	}
	MI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if base.I32_trunc_sat_f64_u(MI) == 0 {
		o = n
		p = B
		q = C
		goto j
	}
gI:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if bj|128 != 195 {
		goto p
	}
	MJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	aa = c + base.I32_trunc_sat_f64_u(MJ)
	tL = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch tL + -3 {
	case 0:
		goto gJ
	default:
	case 3:
		goto gK
	case 5:
		goto gL
	case 20:
		goto gM
	}
p:
	if n == 6 {
		goto gN
	}
	tY = 0
	f2 = Fn2512(m, tY, 6)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, _consts[56]))
	f3 = f2 + tZ
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f3))) = ti + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(f2)
gN:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = T
	kR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = T
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = GY
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = T
	GZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = G6
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = G9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = T
	Fn869(m, b+9120, b+1376, l1, b+1360, b+1344, b+1328, b+1312, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	o = 6
	p = B
	q = C
	goto j
gC:
	if kE == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Gh
	tu = Fn2518(m, b+1824)
	a = m.M
	if tu == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	goto bu
P:
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = GM
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = GN
	goto gH
u:
	GG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = GH
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = GJ
	Fn1714(m, b+9120, b+1744, b+1728)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = GL
	goto P
gE:
	if c7&-129 != 67 {
		goto u
	}
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if Gz != 1 {
		goto u
	}
	GA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = GD
	Fn1117(m, b+9120, b+1712, b+1696)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = GF
	goto P
gD:
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if Gn != 1 {
		goto u
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.F64_gt(bB, float64(-1)) == 0 {
		goto bw
	}
	if base.F64_lt(bB, float64(4.294967296e+09)) == 0 {
		goto bw
	}
	aJ = base.I32_trunc_sat_f64_u(bB)
gO:
	if 2147483646 < uint32(aJ) {
		goto bx
	}
	if base.F64_ne(bB, base.F64_convert_i32_u(aJ)) != 0 {
		goto bx
	}
	MH = *(*float64)(unsafe.Add(a, uint32(l4)))
	fW = base.I32_trunc_sat_f64_u(MH)
	fX = *(*int32)(unsafe.Add(a, _consts[56]))
	c9 = fX + fW
	tD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(tD) <= uint32(aJ) {
		goto gP
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(aJ) < uint32(tE) {
		goto gQ
	}
gP:
	kG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = kG
Q:
	tG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if tG != 0 {
		goto gR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = base.F64_convert_i32_u(fW)
	kI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kI
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Go
	Fn1614(m, b+9120, b+1776, aJ)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Gq
gR:
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Gr
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Gs
	goto P
gF:
	fU = at << 3
	Gm = int64(*(*uint8)(unsafe.Add(a, uint32(c8+at+fU&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Gm
	MG = *(*float64)(unsafe.Add(a, uint32(c8+fU+at&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = MG
	goto bv
gG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = m9
	goto bv
bw:
	if base.F64_gt(bB, float64(0)) != 0 {
		goto gS
	}
	fV = 0
gT:
	aJ = fV
	goto gO
gS:
	fV = -1
	goto gT
bx:
	Gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Gv
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Gw
	Fn1714(m, b+9120, b+1808, b+1792)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Gx
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Gy
	goto P
gQ:
	tF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aZ = *(*int64)(unsafe.Add(a, uint32(fX+tF+aJ<<3)))
	if aZ == 0 {
		kH = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = kH
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = kH
		goto Q
	}
	if !(18444492273895866367 < uint64(aZ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = aZ
		goto Q
	}
	if aZ&4398046511104 != 0 {
		Fn2513(m, b+9744, aZ)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = int64(uint64(aZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aZ))
	goto Q
gM:
	if bj != 195 {
		goto gU
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	f1 = tV
gV:
	if f1 != 100 {
		goto p
	}
	kP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = kP
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = GW
	kQ = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kP
	tX = Fn2625(m, b+1680, b+1664)
	a = m.M
	if tX != 0 {
		goto br
	}
	goto p
gL:
	if bj != 195 {
		goto gW
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	f0 = tS
gX:
	if f0 != 99 {
		goto p
	}
	kN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = kN
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = GT
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = GU
	kO = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kN
	tU = Fn2625(m, b+1648, b+1632)
	a = m.M
	if tU == 0 {
		goto p
	}
	goto br
gK:
	if bj != 195 {
		goto gY
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	fZ = tP
gZ:
	if fZ != 115 {
		goto p
	}
	kL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = kL
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = GR
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = GS
	kM = 4681447832186519552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kL
	tR = Fn2625(m, b+1440, b+1424)
	a = m.M
	if tR == 0 {
		goto p
	}
	o = n
	p = float64(1)
	q = C
	goto j
gJ:
	if bj != 195 {
		goto g0
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	fY = tM
g1:
	if fY != 115 {
		goto p
	}
	kJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = kJ
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = GQ
	kK = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kJ
	tO = Fn2625(m, b+1408, b+1392)
	a = m.M
	if tO == 0 {
		goto p
	}
	o = n
	p = B
	q = float64(1)
	goto j
g0:
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	fY = tN
	goto g1
gY:
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	fZ = tQ
	goto gZ
gW:
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	f0 = tT
	goto gX
gU:
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	f1 = tW
	goto gV
cw:
	Ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Hd
	He = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Hf
	Fn2643(m, b+9120, b+1232, 97664, 1200824)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Hh
	kT = 6
	if dT == kT {
		goto g2
	}
	t2 = 0
	t3 = *(*int32)(unsafe.Add(a, _consts[60]))
	f5 = Fn2512(m, t2, 6)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, _consts[56]))
	f6 = f5 + t4
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f6))) = t3 + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(f5)
g2:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = U
	kU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = kU
	kV = 4681447832186519552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = kV
	kW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = U
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Hj
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = U
	Hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Hk
	Hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Hl
	Hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Hm
	Hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Hn
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kV
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Ho
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Hq
	Hr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Hr
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = U
	Fn869(m, b+9120, b+1216, l1, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	kX = kT
	goto cx
aS:
	Hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Hz
	Fn2643(m, b+9120, b+1056, 88248, 1200896)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = HB
	if kX == 6 {
		goto g3
	}
	t8 = 0
	t9 = *(*int32)(unsafe.Add(a, _consts[60]))
	f7 = Fn2512(m, t8, 6)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, _consts[56]))
	f8 = f7 + ua
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f8))) = t9 + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(f7)
g3:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = V
	kZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = kZ
	k0 = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = k0
	k1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = V
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = HD
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	HE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = HH
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k0
	HI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = HI
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = HL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = V
	Fn869(m, b+9120, b+1040, l1, b+1024, b+1008, b+992, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	goto c
cy:
	if kY == 0 {
		goto c
	}
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Hs
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Ht
	t6 = Fn2518(m, b+1072)
	a = m.M
	if t6 == 0 {
		goto c
	}
	goto aS
gj:
	ue = Fn2534(m, gb, f9)
	a = m.M
	a8 = ue
	goto gk
aH:
	ci = k4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto bs
gl:
	if base.F64_ge(af, float64(0)) == 0 {
		goto g4
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto aH
	}
g4:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto by
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto by
	}
	gf = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
g5:
	ci = base.I64_extend_i32_u(gf) | -2212217395085312
	goto bs
gm:
	k7 = 9221120237041090560
	goto gn
by:
	uf = 0
	gd = Fn2512(m, uf, 4)
	a = m.M
	ug = *(*int32)(unsafe.Add(a, _consts[56]))
	db = gd + ug
	k8 = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(db))) = base.F64_lt(af, float64(0))
	if uint64(k8) < 4294967296 {
		goto g6
	}
	ge = 2
g7:
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = ge
	gf = gd
	goto g5
g6:
	ge = 1
	goto g7
gp:
	k9 = -2243003720663040
	goto gq
aI:
	cj = la<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto bt
gr:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto g8
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto aI
	}
g8:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto bz
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto bz
	}
	gk = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
g9:
	cj = base.I64_extend_i32_u(gk) | -2212217395085312
	goto bt
gs:
	ld = 9221120237041090560
	goto gt
bz:
	uj = 0
	gi = Fn2512(m, uj, 4)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, _consts[56]))
	dc = gi + uk
	le = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = le
	*(*int32)(unsafe.Add(a, uint32(dc))) = base.F64_lt(ag, float64(0))
	if uint64(le) < 4294967296 {
		goto ha
	}
	gj = 2
hb:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = gj
	gk = gi
	goto g9
ha:
	gj = 1
	goto hb
gu:
	lf = -2243003720663040
	goto gv
ci:
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(gn))))
	uB = 0
	uC = *(*int32)(unsafe.Add(a, _consts[56]))
	uD = *(*int32)(unsafe.Add(a, _consts[150]))
	uE = *(*int32)(unsafe.Add(a, uint32(uC+uD+b0*24)+8))
	gq = uE + 8
	gr = 0
	dd = bk
	b2 = b0
	de = uA
	goto cj
bA:
	gC = 72
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[393])))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(gD<<1)+uint32(_consts[52]))))
	dk = gD * 12
	b3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[53])))
	ve = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[54])))
	if uint32(ve) <= uint32(b3) {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[53]))) = b3 + gE
	vf = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(vf+int32(uint32(b3)>>4)))) = uint8(gC)
	a9 = b3
hd:
	b4 = c + a9
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a9 + 16
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	lB = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = lB
	lC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lB
	gF = b + 2384
	ah = *(*float64)(unsafe.Add(a, uint32(gF)))
	lD = *(*int64)(unsafe.Add(a, uint32(gF)+8))
	lE = lD + -1
	if 3 < uint64(lE) {
		goto aL
	}
	switch base.I32_wrap_i64(lE) {
	default:
	case 1, 2:
		goto aL
	case 3:
		goto he
	}
	lF = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(lF) {
		goto hf
	}
	lG = lF
hg:
	ck = lG
bB:
	vj = 0
	vk = *(*int32)(unsafe.Add(a, _consts[56]))
	gJ = vk + a9
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 1
	if ck == 0 {
		goto hh
	}
	lI = ck
hi:
	*(*int64)(unsafe.Add(a, uint32(gJ+vj)+16)) = lI
	Jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Jg
	gK = b + 2368
	ai = *(*float64)(unsafe.Add(a, uint32(gK)))
	lJ = *(*int64)(unsafe.Add(a, uint32(gK)+8))
	lK = lJ + -1
	if 3 < uint64(lK) {
		goto aM
	}
	switch base.I32_wrap_i64(lK) {
	default:
	case 1, 2:
		goto aM
	case 3:
		goto hj
	}
	lL = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(lL) {
		goto hk
	}
	lM = lL
hl:
	cl = lM
bC:
	vn = *(*int32)(unsafe.Add(a, _consts[56]))
	gO = vn + a9
	*(*int32)(unsafe.Add(a, uint32(gO))) = 2
	if cl == 0 {
		goto hm
	}
	lO = cl
hn:
	*(*int64)(unsafe.Add(a, uint32(gO+8)+16)) = lO
	*(*int32)(unsafe.Add(a, uint32(b4))) = 2
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aD
	lP = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = lP
	lQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = lQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = base.F64_convert_i32_u(a9)
	lR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lR
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Jh
	Fn798(m, b+9120, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = lT
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = J
	Fn1015(m, b+7472, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Ji
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Jj
	Fn2530(m, b+2224)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	lu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = lu
	goto ag
cl:
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(au+-1))))
	if uL&4 == 0 {
		L = I
		goto m
	}
	lt = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if lt == 5 {
		L = I
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = lt
	uM = *(*int32)(unsafe.Add(a, uint32(au+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(uM)
	goto cn
cm:
	if a0&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(a0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a0))
	goto ag
A:
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = If
	Fn2643(m, b+9648, b+2624, 67016, 1472048)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Ig
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Ij = *(*int64)(unsafe.Add(a, uint32(l4)))
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = Ik
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Il
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = Ij
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Ii
	Fn1713(m, b+9120, b+2608, b+2592, b+2576)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dU
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Im
	if 1 < uint64(dU+-1) {
		goto ho
	}
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	nh = float64(0)
	if base.F64_gt(ng, nh)|base.F64_lt(ng, nh) == 1 {
		goto bD
	}
	L = I
	goto m
cp:
	if lv == 0 {
		L = I
		goto m
	}
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Ia
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = Ib
	uQ = Fn2518(m, b+2640)
	a = m.M
	if uQ == 0 {
		L = I
		goto m
	}
	goto A
bD:
	dh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dh == 72 {
		goto hp
	}
	if dh != 7 {
		goto hq
	}
	MM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if dd != base.I32_trunc_sat_f64_u(MM) {
		goto v
	}
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+6)))
	if b2 != uU {
		goto v
	}
	uV = *(*int32)(unsafe.Add(a, uint32(au+-5)))
	MN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if uV != base.I32_trunc_sat_f64_u(MN) {
		goto v
	}
	uW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if uW != uX {
		goto v
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(au+-1))))
	if uY&1 != 0 {
		goto v
	}
	Ip = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Iq
	uZ = m.G0
	w = uZ - 48
	m.G0 = w
	gt = *(*int32)(unsafe.Add(a, _consts[56]))
	MO = *(*float64)(unsafe.Add(a, uint32(b+2496)))
	gu = gt + base.I32_trunc_sat_f64_u(MO)
	u0 = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	di = gt + u0
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(gu)+6)))
	if u1 != 0 {
		goto hr
	}
	gv = di + av*20
	ni = *(*float64)(unsafe.Add(a, uint32(gv)+8))
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(gv)+17)))
	if bu != 58 {
		goto hs
	}
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bu
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = ni
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = bu
	lw = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lw
	*(*int64)(unsafe.Add(a, uint32(w))) = lw
	Fn2622(m, w+32, w)
	a = m.M
	Ir = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Is
bE:
	m.G0 = w + 48
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Iv
ht:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = dV
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = IY
	if dV == 0 {
		L = I
		goto m
	}
	if dV != 7 {
		goto hu
	}
	MR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.I32_trunc_sat_f64_u(MR) == 0 {
		L = I
		goto m
	}
hu:
	IZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = I0
	u9 = Fn2624(m, b+2416, 69488, 8)
	a = m.M
	if u9 != 0 {
		goto bA
	}
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = I2
	va = Fn2624(m, b+2400, 92888, 23)
	a = m.M
	if va != 0 {
		goto bA
	}
	if I == 6 {
		goto hv
	}
	vb = 0
	gz = Fn2512(m, vb, 6)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, _consts[56]))
	gA = gz + vc
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(gA))) = uH + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(gz)
hv:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = W
	lA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = W
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = I4
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = W
	I5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = I6
	I7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I8
	I9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = Ja
	Jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Je
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = W
	Fn869(m, b+9120, b+2208, l1, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	L = 6
	goto m
ho:
	if dU == 0 {
		L = I
		goto m
	}
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = In
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Io
	uT = Fn2518(m, b+2560)
	a = m.M
	if uT == 0 {
		L = I
		goto m
	}
	goto bD
R:
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = IX
	goto ht
S:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ly
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = IQ
	if base.I32_wrap_i64(ly) != 0 {
		goto hw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = base.F64_convert_i32_u(gy)
	lz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lz
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = IR
	Fn1614(m, b+9120, b+2512, aK)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = IT
hw:
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = IV
	goto R
aN:
	lx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = lx
	goto S
v:
	IK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = IM
	IN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = IN
	Fn1714(m, b+9120, b+2480, b+2464)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	IO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = IP
	goto R
hq:
	if dh&-129 != 67 {
		goto v
	}
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if ID != 1 {
		goto v
	}
	IE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = IG
	IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = IH
	Fn1117(m, b+9120, b+2448, b+2432)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = IJ
	goto R
hp:
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if Iw != 1 {
		goto v
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if base.F64_gt(bC, float64(-1)) == 0 {
		goto bF
	}
	if base.F64_lt(bC, float64(4.294967296e+09)) == 0 {
		goto bF
	}
	aK = base.I32_trunc_sat_f64_u(bC)
hx:
	if 2147483646 < uint32(aK) {
		goto bG
	}
	if base.F64_ne(bC, base.F64_convert_i32_u(aK)) != 0 {
		goto bG
	}
	MQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	gy = base.I32_trunc_sat_f64_u(MQ)
	dj = c + gy
	u2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(u2) <= uint32(aK) {
		goto aN
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	if uint32(u3) <= uint32(aK) {
		goto aN
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	a1 = *(*int64)(unsafe.Add(a, uint32(c+u4+aK<<3)))
	if a1 == 0 {
		goto aN
	}
	if 18444492273895866367 < uint64(a1) {
		goto hy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = a1
	goto S
hr:
	gw = av << 3
	It = int64(*(*uint8)(unsafe.Add(a, uint32(di+av+gw&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = It
	MP = *(*float64)(unsafe.Add(a, uint32(di+gw+av&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = MP
	goto bE
hs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = ni
	goto bE
bF:
	if base.F64_gt(bC, float64(0)) != 0 {
		goto hz
	}
	gx = 0
hA:
	aK = gx
	goto hx
hz:
	gx = -1
	goto hA
bG:
	Ix = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = IA
	Fn1714(m, b+9120, b+2544, b+2528)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = IC
	goto R
hy:
	if a1&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(a1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a1))
	goto S
hc:
	vg = Fn2534(m, gE, gC)
	a = m.M
	a9 = vg
	goto hd
aL:
	ck = lD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto bB
he:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto hB
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto aL
	}
hB:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto bH
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto bH
	}
	gI = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
hC:
	ck = base.I64_extend_i32_u(gI) | -2212217395085312
	goto bB
hf:
	lG = 9221120237041090560
	goto hg
bH:
	vh = 0
	gG = Fn2512(m, vh, 4)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, _consts[56]))
	dl = gG + vi
	lH = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = lH
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.F64_lt(ah, float64(0))
	if uint64(lH) < 4294967296 {
		goto hD
	}
	gH = 2
hE:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = gH
	gI = gG
	goto hC
hD:
	gH = 1
	goto hE
hh:
	lI = -2243003720663040
	goto hi
aM:
	cl = lJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto bC
hj:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto hF
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto aM
	}
hF:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	gN = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
hG:
	cl = base.I64_extend_i32_u(gN) | -2212217395085312
	goto bC
hk:
	lM = 9221120237041090560
	goto hl
bI:
	vl = 0
	gL = Fn2512(m, vl, 4)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, _consts[56]))
	dm = gL + vm
	lN = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(dm))) = base.F64_lt(ai, float64(0))
	if uint64(lN) < 4294967296 {
		goto hH
	}
	gM = 2
hI:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = gM
	gN = gL
	goto hG
hH:
	gM = 1
	goto hI
hm:
	lO = -2243003720663040
	goto hn
bZ:
	if lY == 0 {
		vu = *(*int32)(unsafe.Add(a, _consts[56]))
		D = vu
		goto g
	}
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Jr
	vv = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[56]))
	vw = Fn2518(m, b+816)
	a = m.M
	if vw == vv {
		D = gQ
		goto g
	}
	ab = gQ
	goto b0
b1:
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(gS))))
	vG = 0
	vH = *(*int32)(unsafe.Add(a, _consts[56]))
	vI = *(*int32)(unsafe.Add(a, _consts[150]))
	vJ = *(*int32)(unsafe.Add(a, uint32(vH+vI+b5*24)+8))
	gU = vJ + 8
	gV = 0
	dn = bl
	b7 = b5
	do = vF
	goto b2
Z:
	l7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = l7
	goto aa
b4:
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(aw+-1))))
	if vO&4 == 0 {
		goto n
	}
	l6 = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if l6 == 5 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = l6
	vP = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(vP)
	goto b6
b5:
	if a2&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a2)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(a2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a2))
	goto aa
y:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	JH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = JI
	Fn2643(m, b+9120, b+720, 67016, 1472120)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l9
	JJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	JK = *(*int64)(unsafe.Add(a, uint32(l4)))
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = JM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = JK
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = JJ
	Fn1713(m, b+9120, b+704, b+688, b+672)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cm
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cm
	if 1 < uint64(cm+-1) {
		goto hJ
	}
	nm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	nn = float64(0)
	if base.F64_gt(nm, nn)|base.F64_lt(nm, nn) == 1 {
		goto bJ
	}
	goto n
b8:
	if l8 == 0 {
		goto n
	}
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = JG
	vT = Fn2518(m, b+736)
	a = m.M
	if vT == 0 {
		goto n
	}
	goto y
bJ:
	dr = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dr == 72 {
		goto hK
	}
	if dr != 7 {
		goto hL
	}
	MU = *(*float64)(unsafe.Add(a, uint32(l4)))
	if dn != base.I32_trunc_sat_f64_u(MU) {
		goto w
	}
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(gW)+6)))
	if b7 != vX {
		goto w
	}
	vY = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if vY != base.I32_trunc_sat_f64_u(bb) {
		goto w
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.I32_wrap_i64(dW) != vZ {
		goto w
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+-1))))
	if v0&1 != 0 {
		goto w
	}
	JP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = JQ
	v1 = m.G0
	x = v1 - 48
	m.G0 = x
	gX = *(*int32)(unsafe.Add(a, _consts[56]))
	MV = *(*float64)(unsafe.Add(a, uint32(b+592)))
	gY = gX + base.I32_trunc_sat_f64_u(MV)
	v2 = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	ds = gX + v2
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(gY)+6)))
	if v3 != 0 {
		goto hM
	}
	gZ = ds + ax*20
	no = *(*float64)(unsafe.Add(a, uint32(gZ)+8))
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(gZ)+17)))
	if bv != 58 {
		goto hN
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bv
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = no
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bv
	mc = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = mc
	*(*int64)(unsafe.Add(a, uint32(x))) = mc
	Fn2622(m, x+32, x)
	a = m.M
	JR = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = JS
bK:
	m.G0 = x + 48
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = JV
hO:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = mg
	Km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Km
	if base.I32_wrap_i64(mg) != 0 {
		goto hP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 2
	MY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	g3 = base.I32_trunc_sat_f64_u(MY)
	if g3 != 0 {
		goto hQ
	}
	np = float64(0)
hR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = np
	if g3 == 0 {
		goto n
	}
hP:
	Kn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Kq
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = cn
	Kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Ks
	Kt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Kw
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = KA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	Fn870(m, b+9120, l1, b+512, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = KC
	goto n
hJ:
	if cm == 0 {
		goto n
	}
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = JO
	vW = Fn2518(m, b+656)
	a = m.M
	if vW == 0 {
		goto n
	}
	goto bJ
T:
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Kk
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Kl
	goto hO
U:
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = me
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Ke
	if base.I32_wrap_i64(me) != 0 {
		goto hS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = base.F64_convert_i32_u(g2)
	mf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mf
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Kf
	Fn1614(m, b+9120, b+608, aL)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Kh
hS:
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Kj
	goto T
aO:
	md = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = md
	goto U
w:
	J8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Ka
	Kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Kb
	Fn1714(m, b+9120, b+576, b+560)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	Kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Kd
	goto T
hL:
	if dr&-129 != 67 {
		goto w
	}
	if dW != 1 {
		goto w
	}
	J2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J5
	Fn1117(m, b+9120, b+544, b+528)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = J7
	goto T
hK:
	if dW != 1 {
		goto w
	}
	if base.F64_gt(bb, float64(-1)) == 0 {
		goto bL
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) == 0 {
		goto bL
	}
	aL = base.I32_trunc_sat_f64_u(bb)
hT:
	if 2147483646 < uint32(aL) {
		goto bM
	}
	if base.F64_ne(bb, base.F64_convert_i32_u(aL)) != 0 {
		goto bM
	}
	MX = *(*float64)(unsafe.Add(a, uint32(l4)))
	g2 = base.I32_trunc_sat_f64_u(MX)
	dt = ab + g2
	v4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(v4) <= uint32(aL) {
		goto aO
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if uint32(v5) <= uint32(aL) {
		goto aO
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(ab+v6+aL<<3)))
	if a3 == 0 {
		goto aO
	}
	if 18444492273895866367 < uint64(a3) {
		goto hU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = a3
	goto U
hM:
	g0 = ax << 3
	JT = int64(*(*uint8)(unsafe.Add(a, uint32(ds+ax+g0&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = JT
	MW = *(*float64)(unsafe.Add(a, uint32(ds+g0+ax&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = MW
	goto bK
hN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = no
	goto bK
bL:
	if base.F64_gt(bb, float64(0)) != 0 {
		goto hV
	}
	g1 = 0
hW:
	aL = g1
	goto hT
hV:
	g1 = -1
	goto hW
bM:
	JW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = JX
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = JZ
	Fn1714(m, b+9120, b+640, b+624)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = J0
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = J1
	goto T
hU:
	if a3&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a3)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(a3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a3))
	goto U
hQ:
	np = float64(1)
	goto hR
b9:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(g6))))
	wl = 0
	wm = *(*int32)(unsafe.Add(a, _consts[56]))
	wn = *(*int32)(unsafe.Add(a, _consts[150]))
	wo = *(*int32)(unsafe.Add(a, uint32(wm+wn+b8*24)+8))
	g7 = wo + 8
	du = bm
	ca = b8
	dv = wk
	nr = d0
	goto ca
ac:
	mk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mk
	goto ad
cc:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(ay+-1))))
	if wv&4 == 0 {
		N = K
		goto l
	}
	mj = int64(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if mj == 5 {
		N = K
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = mj
	ww = *(*int32)(unsafe.Add(a, uint32(ay+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(ww)
	goto ce
cd:
	if a4&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a4)), float64(2.251799813685248e+15))
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(a4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a4))
	goto ad
z:
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = KS
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = KU
	KV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = KV
	Fn2643(m, b+9120, b+336, 67016, 1472264)
	a = m.M
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mm
	KW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	KX = *(*int64)(unsafe.Add(a, uint32(l4)))
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = KZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = KX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = KW
	Fn1713(m, b+9120, b+320, b+304, b+288)
	a = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = co
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = co
	if 1 < uint64(co+-1) {
		goto hX
	}
	nu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	nv = float64(0)
	if base.F64_gt(nu, nv)|base.F64_lt(nu, nv) == 1 {
		goto bN
	}
	N = K
	goto l
cg:
	if ml == 0 {
		N = K
		goto l
	}
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = KQ
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = KR
	wA = Fn2518(m, b+352)
	a = m.M
	if wA == 0 {
		N = K
		goto l
	}
	goto z
bN:
	dy = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dy == 72 {
		goto hY
	}
	if dy != 7 {
		goto hZ
	}
	M0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if du != base.I32_trunc_sat_f64_u(M0) {
		goto x
	}
	wE = int32(*(*uint16)(unsafe.Add(a, uint32(g8)+6)))
	if ca != wE {
		goto x
	}
	wF = *(*int32)(unsafe.Add(a, uint32(ay+-5)))
	M1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if wF != base.I32_trunc_sat_f64_u(M1) {
		goto x
	}
	wG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if wG != wH {
		goto x
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(ay+-1))))
	if wI&1 != 0 {
		goto x
	}
	K2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K2
	K3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K3
	wJ = m.G0
	y = wJ - 48
	m.G0 = y
	g9 = *(*int32)(unsafe.Add(a, _consts[56]))
	M2 = *(*float64)(unsafe.Add(a, uint32(b+208)))
	ha = g9 + base.I32_trunc_sat_f64_u(M2)
	wK = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	dz = g9 + wK
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(ha)+6)))
	if wL != 0 {
		goto h0
	}
	hb = dz + az*20
	nw = *(*float64)(unsafe.Add(a, uint32(hb)+8))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(hb)+17)))
	if bw != 58 {
		goto h1
	}
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bw
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = nw
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bw
	mp = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = mp
	*(*int64)(unsafe.Add(a, uint32(y))) = mp
	Fn2622(m, y+32, y)
	a = m.M
	K4 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = K4
	K5 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = K5
bO:
	m.G0 = y + 48
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = K7
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = K8
h2:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = dX
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = LB
	if dX != 0 {
		goto h3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 0
	N = K
	goto l
hX:
	if co == 0 {
		N = K
		goto l
	}
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K0
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K1
	wD = Fn2518(m, b+272)
	a = m.M
	if wD == 0 {
		N = K
		goto l
	}
	goto bN
V:
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Lz
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = LA
	goto h2
W:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = mr
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Lt
	if base.I32_wrap_i64(mr) != 0 {
		goto h4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = base.F64_convert_i32_u(he)
	ms = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ms
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Lu
	Fn1614(m, b+9120, b+224, aM)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Lv
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Lw
h4:
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Ly
	goto V
aP:
	mq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mq
	goto W
x:
	Ln = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Lq
	Fn1714(m, b+9120, b+192, b+176)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Ls
	goto V
hZ:
	if dy&-129 != 67 {
		goto x
	}
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if Lg != 1 {
		goto x
	}
	Lh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Lk
	Fn1117(m, b+9120, b+160, b+144)
	a = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Lm
	goto V
hY:
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if K9 != 1 {
		goto x
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if base.F64_gt(bD, float64(-1)) == 0 {
		goto bP
	}
	if base.F64_lt(bD, float64(4.294967296e+09)) == 0 {
		goto bP
	}
	aM = base.I32_trunc_sat_f64_u(bD)
h5:
	if 2147483646 < uint32(aM) {
		goto bQ
	}
	if base.F64_ne(bD, base.F64_convert_i32_u(aM)) != 0 {
		goto bQ
	}
	M4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	he = base.I32_trunc_sat_f64_u(M4)
	dA = O + he
	wM = *(*int32)(unsafe.Add(a, uint32(dA)))
	if uint32(wM) <= uint32(aM) {
		goto aP
	}
	wN = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if uint32(wN) <= uint32(aM) {
		goto aP
	}
	wO = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	a5 = *(*int64)(unsafe.Add(a, uint32(O+wO+aM<<3)))
	if a5 == 0 {
		goto aP
	}
	if 18444492273895866367 < uint64(a5) {
		goto h6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = a5
	goto W
h0:
	hc = az << 3
	K6 = int64(*(*uint8)(unsafe.Add(a, uint32(dz+az+hc&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = K6
	M3 = *(*float64)(unsafe.Add(a, uint32(dz+hc+az&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = M3
	goto bO
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = nw
	goto bO
bP:
	if base.F64_gt(bD, float64(0)) != 0 {
		goto h7
	}
	hd = 0
h8:
	aM = hd
	goto h5
h7:
	hd = -1
	goto h8
bQ:
	La = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Lb
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ld
	Fn1714(m, b+9120, b+256, b+240)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Lf
	goto V
h6:
	if a5&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a5)), float64(2.251799813685248e+15))
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(a5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a5))
	goto W
h3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 2
	M5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	hf = base.B2i32(dX != 7) | base.B2i32(base.I32_trunc_sat_f64_u(M5) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(hf)
	if hf != 1 {
		N = K
		goto l
	}
	if K == 6 {
		goto h9
	}
	wT = 0
	hg = Fn2512(m, wT, 6)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, _consts[56]))
	hh = hg + wU
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(hh))) = wr + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(hg)
h9:
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = LD
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = X
	mt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	LE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = LH
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = LN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mt
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn869(m, b+9120, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = LP
	N = 6
	goto l
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, bC, w, x, Z, b, y, aa, bD, ab, g, ac, ad, ae, af, ag int32
	var ah, ai, bE, aj, ak, z, al, am, an, ao, ap, A, bF, i, j, aq int32
	var k, c, ar, B, C, as, at, au, bG, av, aw, ax, ay, az, aA, aB int32
	var aC, l, aD, D, n, bH, aE, bI, d, bJ, aF, aG, bK, E, F, aH int32
	var e, G, aI, bL, aJ, h, aK, aL, aM, aN, aO, aP, aQ, bM, aR, aS int32
	var H, aT, aU, aV, aW, aX, I, bN, o, p, aY, q, f, aZ, J, K int32
	var a0, a1, a2, bO, a3, a4, a5, a6, a7, a8, a9, ba, r, bb, L, N int32
	var O, bP, bQ, s, P, bR, bc, t, Q, R, bd, be, bf, bS, bT, bg int32
	var bh, bi, bj, bk, bU, bV, bl, u, bm, bn, S, v, T, bW, bX, bY int32
	var bo, bp, bq, br, bZ, b0, bs, bt, U, bu, bv, bw, V, W, bx, b1 int32
	var b2, b3, b4, b5, by, bz int32
	var b6, b7, b8, b9, ca, cb, X, bA, bB, cc, cd, ce, cf float64
	_, _, _, _, _, _, _, _ = bC, bF, bK, bN, bS, bU, bW, bZ
	Y = l1 + l0
	if l1 < 2 {
		goto j
	}
	bC = 0
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	b6 = *(*float64)(unsafe.Add(a, _consts[760]))
	x = base.I32_trunc_sat_f64_u(b6)
	Z = w + x
	b = l0 + 1
k:
	y = b << 3
	aa = Z + y
	bD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b <= l0 {
		z = y
		goto b
	}
	g = y
	ac = b + -1
l:
	ad = Z + g
	ae = *(*int32)(unsafe.Add(a, uint32(ad+-8)))
	if ae <= ab {
		z = g
		goto b
	}
	af = x + g
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto m
	}
	ah = ag
n:
	ai = w + ah
	bE = *(*int32)(unsafe.Add(a, uint32(ad+-4)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	aj = g + -8
	ak = ac + -1
	if l0 <= ak {
		g = aj
		ac = ak
		goto l
	}
	z = aj
b:
	al = z + x
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto o
	}
	an = am
p:
	ao = w + an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	ap = b + 1
	if ap < b {
		goto q
	}
	A = ap
r:
	if A < Y {
		b = A
		goto k
	}
j:
	if l1 < 1 {
		D = l0
		goto s
	}
	bF = 0
	i = *(*int32)(unsafe.Add(a, _consts[56]))
	b7 = *(*float64)(unsafe.Add(a, _consts[760]))
	j = base.I32_trunc_sat_f64_u(b7)
	aq = i + j
	k = i + (j + l0<<3)
	c = l0
	ar = l0
t:
	B = c << 3
	C = *(*int32)(unsafe.Add(a, uint32(k+4)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if c <= l0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(aq+B+-4)))
	if at+1 < as {
		goto c
	}
	if C <= at {
		l = c
		goto d
	}
	au = B + -8
	bG = *(*int32)(unsafe.Add(a, uint32(aq+au)))
	av = au + j
	aw = 2147483647
	if uint32(av) < uint32(aw) {
		goto u
	}
	ax = aw
v:
	ay = i + ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	l = c
d:
	aD = ar + 1
	if aD < Y {
		k = k + 8
		c = l
		ar = aD
		goto t
	}
	D = l
s:
	*(*int32)(unsafe.Add(a, _consts[761])) = D
	n = D - l0
	bH = 0
	aE = *(*int32)(unsafe.Add(a, _consts[762]))
	if aE&2 == bH {
		d = n
		goto e
	}
	if n < 1 {
		d = n
		goto e
	}
	bI = Fn1209(m, l0, n, base.B2i32(aE&144 == 0))
	a = m.M
	d = bI
e:
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(b8, float64(0)) != 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[56]))
	V = d
	W = bJ
x:
	if V != 1 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, _consts[760]))
	bx = W + base.I32_trunc_sat_f64_u(ce) + l0<<3
	b1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if b2 < 1114111 {
		goto a
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[761])) = l0
	b4 = Fn1049(m, 3, b3)
	a = m.M
	return b4
m:
	ah = af
	goto n
o:
	an = al
	goto p
q:
	A = 2147483647
	goto r
c:
	az = B + j
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto y
	}
	aB = aA
z:
	aC = i + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	l = c + 1
	goto d
u:
	ax = av
	goto v
y:
	aB = az
	goto z
w:
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	aG = d + l0
	if d < 2 {
		goto A
	}
	bK = 0
	E = *(*int32)(unsafe.Add(a, _consts[56]))
	b9 = *(*float64)(unsafe.Add(a, _consts[760]))
	F = base.I32_trunc_sat_f64_u(b9)
	aH = E + F
	e = l0 + 1
B:
	G = e << 3
	aI = aH + G
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e <= l0 {
		H = G
		goto f
	}
	h = G
	aK = e + -1
C:
	aL = aH + h
	aM = *(*int32)(unsafe.Add(a, uint32(aL+-8)))
	if aM <= aJ {
		H = h
		goto f
	}
	aN = F + h
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto D
	}
	aP = aO
E:
	aQ = E + aP
	bM = *(*int32)(unsafe.Add(a, uint32(aL+-4)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	aR = h + -8
	aS = aK + -1
	if l0 <= aS {
		h = aR
		aK = aS
		goto C
	}
	H = aR
f:
	aT = H + F
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto F
	}
	aV = aU
G:
	aW = E + aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aW))) = aJ
	aX = e + 1
	if aX < e {
		goto H
	}
	I = aX
I:
	if I < aG {
		e = I
		goto B
	}
A:
	if d < 1 {
		L = l0
		goto J
	}
	bN = 0
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	ca = *(*float64)(unsafe.Add(a, _consts[760]))
	p = base.I32_trunc_sat_f64_u(ca)
	aY = o + p
	q = o + (p + l0<<3)
	f = l0
	aZ = l0
K:
	J = f << 3
	K = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY+J+-4)))
	if a1+1 < a0 {
		goto g
	}
	if K <= a1 {
		r = f
		goto h
	}
	a2 = J + -8
	bO = *(*int32)(unsafe.Add(a, uint32(aY+a2)))
	a3 = a2 + p
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto L
	}
	a5 = a4
M:
	a6 = o + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO
	r = f
h:
	bb = aZ + 1
	if bb < aG {
		q = q + 8
		f = r
		aZ = bb
		goto K
	}
	L = r
J:
	*(*int32)(unsafe.Add(a, _consts[761])) = L
	N = L - l0
	O = 1114111
	bP = 0
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	P = *(*int32)(unsafe.Add(a, _consts[761]))
	if N < 1 {
		v = bP
		T = P
		goto i
	}
	bR = 0
	bc = *(*int32)(unsafe.Add(a, _consts[56]))
	cb = *(*float64)(unsafe.Add(a, _consts[760]))
	t = bc + l0<<3
	Q = l0 + 1
	R = bR
	bd = P
	X = cb
N:
	be = base.I32_trunc_sat_f64_u(X)
	bf = *(*int32)(unsafe.Add(a, uint32(t+be)))
	if bf <= R {
		u = bd
		bB = X
		bm = be
		goto O
	}
	Fn1051(m, s, 1)
	a = m.M
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[761]))
	bA = *(*float64)(unsafe.Add(a, _consts[760]))
	bg = base.I32_trunc_sat_f64_u(bA)
	bh = bT<<3 + bg
	bi = 2147483647
	if uint32(bh) < uint32(bi) {
		goto P
	}
	bj = bi
Q:
	bk = bc + bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = R
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[761]))
	bl = bV + 1
	*(*int32)(unsafe.Add(a, _consts[761])) = bl
	u = bl
	bB = bA
	bm = bg
O:
	bn = *(*int32)(unsafe.Add(a, uint32(t+bm+4)))
	S = bn + 1
	if O <= bn {
		v = S
		T = u
		goto i
	}
	if Q < N+l0 {
		t = t + 8
		Q = Q + 1
		R = S
		bd = u
		X = bB
		goto N
	}
	v = S
	T = u
i:
	if O < v {
		bt = T
		goto R
	}
	Fn1051(m, s, 1)
	a = m.M
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[56]))
	bY = *(*int32)(unsafe.Add(a, _consts[761]))
	cc = *(*float64)(unsafe.Add(a, _consts[760]))
	bo = bY<<3 + base.I32_trunc_sat_f64_u(cc)
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto S
	}
	bq = bp
T:
	br = bX + bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(br))) = v
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[761]))
	bs = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[761])) = bs
	bt = bs
R:
	m.G0 = s + 16
	U = bt - P
	bu = U << 3
	if bu == 0 {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, _consts[760]))
	bv = aF + base.I32_trunc_sat_f64_u(cd)
	bw = 3
	base.MemoryCopy(m, bv+l0<<(uint(bw)%32), bv+(N+l0)<<(uint(bw)%32), bu)
U:
	*(*int32)(unsafe.Add(a, _consts[761])) = U + l0
	V = U
	W = aF
	goto x
D:
	aP = aN
	goto E
F:
	aV = aT
	goto G
H:
	I = 2147483647
	goto I
g:
	a7 = J + p
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto V
	}
	a9 = a8
W:
	ba = o + a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ba))) = a0
	r = f + 1
	goto h
L:
	a5 = a3
	goto M
V:
	a9 = a7
	goto W
P:
	bj = bh
	goto Q
S:
	bq = bo
	goto T
a:
	b5 = 0
	by = Fn1049(m, 2, b5)
	a = m.M
	cf = *(*float64)(unsafe.Add(a, _consts[763]))
	bz = W + by*24 + base.I32_trunc_sat_f64_u(cf)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = l0
	return by
}
